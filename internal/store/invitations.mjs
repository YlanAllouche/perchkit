// Server-side helper for Perchkit apps with data permissions.
// Bundle this file into your API code. Call only after authenticating whoever
// is allowed to issue or revoke invitations. Never log returned links.
import { createHash, randomBytes } from 'node:crypto'

const random = () => randomBytes(24).toString('base64url')
const days = 86_400
const number = n => ({ N: String(n) })

async function runtime() {
  const { DynamoDBClient, PutItemCommand, UpdateItemCommand } = await import('@aws-sdk/client-dynamodb')
  const db = new DynamoDBClient({})
  return {
    put: input => db.send(new PutItemCommand(input)),
    update: input => db.send(new UpdateItemCommand(input))
  }
}

// Use a trusted deployment URL from operator configuration, never a request's
// Host header. The DB partition is fixed by the runtime and enforced by IAM.
export function invitations(baseURL, {
  table = process.env.PERCHKIT_TABLE,
  slug = process.env.PERCHKIT_SLUG,
  db
} = {}) {
  const base = new URL(baseURL)
  if (!table || !slug || base.protocol !== 'https:' || !base.pathname.endsWith('/') ||
      base.search || base.hash || base.username || base.password) {
    throw Error('Expected a protected app root HTTPS URL ending in / and Perchkit runtime configuration')
  }
  const key = id => ({ pk: { S: 'SHARES#' + slug }, sk: { S: 'SHARE#' + id } })
  return {
    async create({ recipient = '', label = '', displayName = '', maxUses = 0, expiresInSeconds = 7 * days } = {}) {
      if (!Number.isSafeInteger(maxUses) || maxUses < 0 || !Number.isSafeInteger(expiresInSeconds) ||
          expiresInSeconds < 1 || expiresInSeconds > 365 * days ||
          typeof displayName !== 'string' || [...displayName].length > 80 || /\p{Cc}/u.test(displayName) ||
          typeof recipient !== 'string' || typeof label !== 'string') throw Error('Invalid invitation options')
      const id = random()
      const token = id + '.' + random()
      const createdAt = Math.floor(Date.now() / 1000)
      const expiresAt = createdAt + expiresInSeconds
      db ??= await runtime()
      await db.put({
        TableName: table,
        Item: {
          ...key(id), id: { S: id }, slug: { S: slug }, label: { S: label }, recipient: { S: recipient },
          displayName: { S: displayName },
          digest: { S: createHash('sha256').update(token).digest('base64url') },
          maxUses: number(maxUses), uses: number(0), revoked: { BOOL: false },
          createdAt: number(createdAt), expiresAt: number(expiresAt), ttl: number(expiresAt + 30 * days)
        },
        ConditionExpression: 'attribute_not_exists(pk)'
      })
      const url = new URL('_open', base)
      url.hash = 'invite=' + token
      return { id, expiresAt, url: url.href }
    },
    async revoke(id) {
      if (typeof id !== 'string' || !/^[A-Za-z0-9_-]{1,96}$/.test(id)) throw Error('Invalid invitation id')
      db ??= await runtime()
      await db.update({
        TableName: table, Key: key(id),
        ConditionExpression: 'attribute_exists(pk)',
        UpdateExpression: 'SET #revoked = :yes, #ttl = :ttl',
        ExpressionAttributeNames: { '#revoked': 'revoked', '#ttl': 'ttl' },
        ExpressionAttributeValues: { ':yes': { BOOL: true }, ':ttl': number(Math.floor(Date.now() / 1000) + 30 * days) }
      })
    }
  }
}
