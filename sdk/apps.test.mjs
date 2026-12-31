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
      if (ConditionExpression) {
        let allowed = !items.has(Item.sk.S)
        if (ConditionExpression === '#data = :previous') {
          assert.equal(input.ExpressionAttributeNames['#data'], 'data')
          allowed = items.get(Item.sk.S)?.data.S === input.ExpressionAttributeValues[':previous'].S
        } else assert.equal(ConditionExpression, 'attribute_not_exists(pk)')
        if (!allowed) throw Object.assign(Error(), { name: 'ConditionalCheckFailedException' })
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

test('a name alone is enough for the birthday greeting and organizer list', async () => {
  const db = memory()
  const invited = { grant: { shareId: 'invite-3', displayName: 'Alex', label: 'Private' } }
  const send = (who, data) => attendance(request('attendance', who, data), db)
  const { slot, displayName } = JSON.parse((await send(invited)).body)
  assert.equal(displayName, 'Alex')
  await send(invited, { slot, attending: true, displayName: 'Forged' })
  assert.deepEqual(JSON.parse((await send(organizer)).body).replies, [
    { recipient: null, displayName: 'Alex', attending: true },
  ])
  assert.deepEqual(JSON.parse((await send(invited)).body), { view: 'guest', slot, displayName: 'Alex', answered: true })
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

test('organizers edit articles without changing their date or overwriting newer work', async () => {
  const db = memory()
  const send = (who, body) => posts(request('posts', who, body), db)
  const original = JSON.parse((await send(organizer, { title: 'Summer', body: 'Day one' })).body)
  const [post] = JSON.parse((await send(organizer)).body).articles
  assert.deepEqual(post, original)
  const draft = { ...post, title: 'Morning', body: '# Sunrise', publishedAt: 'changed' }
  for (const visitor of [{}, guest, { roles: ['organizer'] }]) {
    assert.equal((await send(visitor, draft)).statusCode, 403)
  }
  assert.equal((await send(organizer, { ...draft, revision: undefined })).statusCode, 400)
  assert.equal((await send(organizer, { ...draft, id: 'unknown' })).statusCode, 400)
  const saves = await Promise.all([send(organizer, draft), send(organizer, draft)])
  assert.deepEqual(saves.map(r => r.statusCode).sort(), [200, 409])
  assert.equal((await send(organizer, draft)).statusCode, 409)
  const changed = JSON.parse((await send(organizer)).body).articles
  assert.equal(changed.length, 1)
  assert.equal(changed[0].publishedAt, original.publishedAt)
  assert.equal(changed[0].body, draft.body)
  assert.ok(changed[0].revision > post.revision)
  assert.ok(changed[0].editedAt)
  const reader = JSON.parse((await send({})).body).articles[0]
  assert.equal(reader.title, 'Morning')
  assert.equal(reader.id, undefined)
  assert.equal(reader.revision, undefined)
})

test('sample can be edited once, and published entries can be updated by id', async () => {
  const db = memory()
  const send = body => posts(request('posts', organizer, body), db)
  const [sample] = JSON.parse((await send()).body).articles
  assert.equal(sample.revision, 0)
  assert.equal((await send({ ...sample, body: '**edited**' })).statusCode, 200)
  assert.equal((await send(sample)).statusCode, 409)
  const created = await send({ title: 'Spring', body: '*Buds*' })
  assert.equal(created.statusCode, 201)
  const draft = JSON.parse(created.body)
  const edited = await send({ ...draft, body: '**In bloom**' })
  assert.equal(edited.statusCode, 200)
  assert.ok(JSON.parse(edited.body).revision > draft.revision)
  const { articles } = JSON.parse((await send()).body)
  assert.equal(articles.length, 2)
  assert.equal(articles.find(a => a.id === draft.id).body, '**In bloom**')
  assert.equal(articles.find(a => a.id === sample.id).body, '**edited**')
})

test('backend can authorize the app owner, a creator and an organizer independently', () => {
  const { subject } = organizer
  const flags = visitor => {
    const event = request('report', visitor, { owner: true, creator: true })
    event.headers['x-perchkit-owner'] = 'true'
    const v = identity(event)
    return [v.owner, v.creator, v.organizer]
  }
  assert.deepEqual(flags({ subject, owner: true }), [true, false, false])
  assert.deepEqual(flags({ subject, creator: true }), [false, true, false])
  assert.deepEqual(flags(organizer), [false, false, true])
  assert.deepEqual(flags({ ...organizer, ...guest, owner: true, creator: true }), [true, true, true])
  assert.deepEqual(flags({ ...guest, owner: true, creator: true }), [false, false, false])
  assert.deepEqual(flags({ subject, owner: 'true', creator: 1 }), [false, false, false])
  assert.deepEqual(flags({ subject: { provider: 'other', id: 'user' }, owner: true, creator: true }), [false, false, false])
})
