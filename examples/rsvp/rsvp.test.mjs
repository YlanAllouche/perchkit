import test from 'node:test'
import assert from 'node:assert/strict'
import { respond } from './api/rsvp.ts'

test('one answer per grant, independent of anonymous client input', async () => {
  const saved = new Map()
  const ballots = {
    read: async (id) => saved.get(id) ?? null,
    saveOnce: async (id, answer) => {
      if (!saved.has(id)) saved.set(id, answer)
      return saved.get(id)
    },
  }
  const send = (shareId, method = 'GET', body = '', slug = 'rsvp') =>
    respond(
      {
        rawPath: '/api/rsvp',
        requestContext: { http: { method }, authorizer: { lambda: { shareId, slug } } },
        body,
      },
      'rsvp',
      ballots,
    )
  assert.equal((await send('')).statusCode, 403)
  assert.equal((await send('guest1', 'GET', '', 'wrong-app')).statusCode, 403)
  assert.equal((await send('guest1', 'POST', 'null')).statusCode, 400)
  assert.equal((await send('guest1', 'POST', '{"answer":"maybe"}')).statusCode, 400)
  assert.equal(JSON.parse((await send('guest1')).body).answer, null)
  const guest = JSON.parse((await send('guest1')).body)
  const stale = JSON.stringify({ answer: 'no', expectedGrant: guest.grant })
  assert.equal((await send('guest2', 'POST', stale)).statusCode, 412)
  assert.equal(saved.size, 0)
  const yes = '{"answer":"yes","shareId":"guest2"}'
  const no = '{"answer":"no"}'
  const result = await Promise.all([send('guest1', 'POST', yes), send('guest1', 'POST', no)])
  assert.deepEqual(
    result.map((r) => r.statusCode),
    [200, 409],
  )
  assert.equal((await send('guest1', 'POST', yes)).statusCode, 200)
  assert.equal(JSON.parse((await send('guest1')).body).answer, 'yes')
  assert.equal(JSON.parse((await send('guest2')).body).answer, null)
  assert.equal((await send('guest2', 'POST', no)).statusCode, 200)
  assert.equal(saved.size, 2)
})
