import test from 'node:test'
import assert from 'node:assert/strict'
import { handler } from '../examples/invite/api/index.mjs'

process.env.PERCHKIT_SLUG = 'invite'
function request(grant, slug = 'invite') {
  return handler({
    rawPath: '/api/guest',
    requestContext: {
      authorizer: { lambda: { slug, visitor: { version: 1, grant } } },
      http: { method: 'GET' },
    },
  })
}

test('only return the guest-visible invitation name', async () => {
  const grant = { shareId: '123', label: 'private', recipient: 'guest-1' }
  const named = await request({ ...grant, displayName: 'Alex' })
  assert.equal(named.statusCode, 200)
  assert.deepEqual(JSON.parse(named.body), { displayName: 'Alex' })
  assert.deepEqual(JSON.parse((await request(grant)).body), { displayName: null })
  assert.equal((await request(grant, 'other')).statusCode, 403)
  assert.equal((await request({ displayName: 'Alex' })).statusCode, 403)
})
