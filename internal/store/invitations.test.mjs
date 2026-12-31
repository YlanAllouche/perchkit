import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import test from 'node:test'
import { invitations } from './invitations.mjs'

test('invitations are scoped, stored as digests, and individually revocable', async () => {
  let put, update
  const invites = invitations('https://example.com/s/party/', {
    table: 'apps', slug: 'party',
    db: { put: input => { put = input }, update: input => { update = input } }
  })
  const link = await invites.create({recipient: 'guest-1', displayName: 'Jo', maxUses: 2})
  const url = new URL(link.url)
  assert.equal(url.pathname, '/s/party/i')
  assert.equal(url.search, '')
  const token = url.hash.slice(1)
  assert.match(token, /^[A-Za-z0-9_-]{22}$/)
  assert.equal(Buffer.from(token, 'base64url').length, 16)
  assert.equal(link.id, 'g_' + createHash('sha256').update(token).digest('base64url'))
  assert.equal(put.Item.pk.S, 'SHARES#party')
  assert.equal(put.Item.sk.S, 'SHARE#' + link.id)
  assert.equal(put.Item.maxUses.N, '2')
  assert.equal(put.Item.recipient.S, 'guest-1')
  assert.equal(put.Item.displayName.S, 'Jo')
  for (const displayName of ['x'.repeat(81), 'bad\nname', 12]) {
    await assert.rejects(invites.create({ displayName }))
  }
  assert.equal(put.Item.digest.S, createHash('sha256').update(token).digest('base64url'))
  assert.ok(!JSON.stringify(put).includes(token))
  await invites.revoke(link.id)
  assert.deepEqual(update.Key, { pk: put.Item.pk, sk: put.Item.sk })
  await assert.rejects(invites.create({ maxUses: -1 }))
  await assert.rejects(invites.create({ expiresInSeconds: 0 }))
})
