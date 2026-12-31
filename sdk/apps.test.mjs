import assert from 'node:assert/strict'
import test from 'node:test'
import { posts } from '../examples/blog/api/index.mjs'
import { attendance } from '../examples/birthday/api/index.mjs'
import { form, records, identity } from './server.mjs'
import { api, viewer } from './client.mjs'

process.env.PERCHKIT_SLUG = 'test-app'
process.env.PERCHKIT_TABLE = 'test-table'

const organizer = { subject: { provider: 'tailscale', id: 'owner' }, roles: ['organizer'] }
const guest = { grant: { shareId: 'invite-1', recipient: 'guest-1' } }
function request(route, visitor = {}, body) {
  return {
    rawPath: '/api/' + route,
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify(body),
    requestContext: {
      http: { method: body === undefined ? 'GET' : 'POST' },
      authorizer: { lambda: { slug: 'test-app', visitor: { version: 1, ...visitor } } },
    },
  }
}

// Exercise real DynamoDB key generation, conditions and pagination without AWS.
function memory() {
  const items = new Map()
  function check({ TableName }, pk) {
    assert.equal(TableName, 'test-table')
    assert.equal(pk.S, 'APPDATA#test-app')
  }
  return {
    async getItem(input) {
      check(input, input.Key.pk)
      return { Item: items.get(input.Key.sk.S) }
    },
    async putItem(input) {
      const { Item, ConditionExpression } = input
      check(input, Item.pk)
      assert.equal(Item.ttl, undefined)
      if (ConditionExpression && items.has(Item.sk.S)) {
        assert.equal(ConditionExpression, 'attribute_not_exists(pk)')
        throw Object.assign(Error(), { name: 'ConditionalCheckFailedException' })
      }
      items.set(Item.sk.S, Item)
    },
    async query(input) {
      const { ExpressionAttributeValues: values, Limit, ExclusiveStartKey } = input
      check(input, values[':pk'])
      assert.equal(input.ScanIndexForward, false)
      const keys = [...items.keys()].sort().reverse().filter(k =>
        k.startsWith(values[':prefix'].S) && (!ExclusiveStartKey || k < ExclusiveStartKey.sk.S))
      return {
        Items: keys.slice(0, Limit).map(k => items.get(k)),
        LastEvaluatedKey: keys.length > Limit ? { sk: { S: keys[Limit - 1] } } : undefined,
      }
    },
  }
}

test('browser tools call app-relative paths and keep writes on the current origin', async t => {
  const calls = []
  t.mock.method(globalThis, 'fetch', async (...args) => {
    calls.push(args)
    return Response.json({ ok: true })
  })
  await viewer()
  await api('posts', { title: 'A' })
  assert.equal(calls[0][0], './_perchkit/viewer')
  assert.equal(calls[1][0], './api/posts')
  assert.equal(calls[1][1].mode, 'same-origin')
  assert.equal(calls[1][1].method, 'POST')
  assert.throws(() => api('../secret'))
})

test('only trust the current app and known gateway version', () => {
  const event = request('posts', organizer)
  assert.equal(identity(event).organizer, true)
  event.requestContext.authorizer.lambda.slug = 'another-app'
  assert.equal(identity(event), null)
  event.requestContext.authorizer.lambda = { slug: 'test-app', visitor: { ...organizer, version: 2 } }
  assert.equal(identity(event), null)
  assert.equal(identity({}), null)
})

test('only a Tailscale organizer can publish. Readers get articles without identities', async () => {
  const db = memory()
  const article = { title: 'Winter', body: 'A walk.', roles: ['organizer'], author: 'forged' }
  for (const visitor of [{}, guest, { roles: ['organizer'] }, { subject: organizer.subject }]) {
    const event = request('posts', visitor, article)
    event.headers.authorization = 'Bearer organizer'
    assert.equal((await posts(event, db)).statusCode, 403)
  }
  assert.equal((await posts(request('posts', organizer, { title: ' ' }), db)).statusCode, 400)
  const event = request('posts', organizer, article)
  event.body = Buffer.from(event.body).toString('base64')
  event.isBase64Encoded = true
  assert.equal((await posts(event, db)).statusCode, 201)
  const { canPublish, articles } = JSON.parse((await posts(request('posts'), db)).body)
  assert.equal(canPublish, false)
  assert.equal(articles.length, 1)
  assert.deepEqual(articles[0], { title: 'Winter', body: 'A walk.', publishedAt: articles[0].publishedAt })
})

test('guests have one answer per link, across devices and retries, with no answer disclosure', async () => {
  const db = memory()
  const send = (who, data) => attendance(request('attendance', who, data), db)
  assert.deepEqual(JSON.parse((await send({})).body), { view: 'public' })
  assert.equal((await send({}, { ...guest, attending: true })).statusCode, 403)
  const { slot } = JSON.parse((await send(guest)).body)
  assert.ok(slot)
  const other = { grant: { shareId: 'invite-2', recipient: 'guest-1' } }
  assert.equal((await send(other, { attending: true, slot })).statusCode, 412)
  assert.equal((await send(guest, { attending: 'yes', slot })).statusCode, 400)
  const responses = await Promise.all([true, false].map(attending => send(guest, { attending, slot })))
  for (const response of responses) assert.deepEqual(JSON.parse(response.body), { answered: true })
  assert.deepEqual(JSON.parse((await send(guest)).body), { view: 'guest', slot, answered: true })
  assert.equal(JSON.parse((await send(other)).body).answered, false)
  assert.deepEqual(JSON.parse((await send({ ...guest, ...organizer })).body), {
    view: 'organizer', replies: [{ recipient: 'guest-1', attending: true }], next: null,
  })
})

test('only a granted display name is visible in the guest greeting', async () => {
  const grant = { ...guest.grant, label: 'Private', displayName: 'Zoë' }
  const db = memory()
  const event = request('attendance', { grant })
  const { slot, ...page } = JSON.parse((await attendance(event, db)).body)
  assert.ok(slot)
  assert.deepEqual(page, { view: 'guest', displayName: 'Zoë', answered: false })
  assert.equal(identity(request('attendance', { grant: { displayName: 'Forged' } })).displayName, null)
  delete grant.displayName
  assert.equal(identity(event).displayName, null)
  assert.equal(JSON.parse((await attendance(event, db)).body).displayName, undefined)
})

test('editable account forms and paged record collections stay independent', async () => {
  const db = memory()
  const votes = form('vote', { by: 'account', editable: true }, db)
  const voter = identity(request('vote', organizer))
  assert.throws(() => votes.slot({ shareId: 'unrelated' }))
  await votes.submit(voter, { answer: 'red' })
  await votes.submit(voter, { answer: 'blue' })
  assert.equal((await votes.read(voter)).fields.answer, 'blue')
  const data = records('notes', db)
  for (const id of ['one', 'two']) await data.put(id, id)
  const page = await data.list({ limit: 1 })
  assert.equal(page.next, 'two')
  const end = await data.list({ after: page.next })
  assert.deepEqual(end, { items: [{ id: 'one', value: 'one' }], next: null })
  await assert.rejects(data.put('a#b', {}))
  await assert.rejects(data.put('large', 'x'.repeat(65536)))
})
