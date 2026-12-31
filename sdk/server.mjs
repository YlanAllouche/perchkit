// Server-side helpers. Perchkit bundles this file with the app Lambda.
import { createHash } from 'node:crypto'

/** Only the gateway authorizer may supply identity. A grant never grants an app role. */
export function identity(event) {
  const auth = event.requestContext?.authorizer?.lambda
  const visitor = auth?.visitor
  if (!process.env.PERCHKIT_SLUG || auth?.slug !== process.env.PERCHKIT_SLUG || visitor?.version !== 1) {
    return null
  }
  const { subject, grant, roles } = visitor
  const userId = subject?.provider === 'tailscale' && typeof subject.id === 'string' && subject.id || null
  const shareId = typeof grant?.shareId === 'string' && grant.shareId || null
  return {
    userId,
    shareId,
    recipient: shareId && typeof grant.recipient === 'string' ? grant.recipient : null,
    displayName: shareId && typeof grant.displayName === 'string' && grant.displayName || null,
    owner: !!userId && visitor.owner === true,
    creator: !!userId && visitor.creator === true,
    organizer: !!userId && Array.isArray(roles) && roles.includes('organizer'),
  }
}

export function json(statusCode, data) {
  return {
    statusCode,
    headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
    body: JSON.stringify(data),
  }
}

// A JSON content type also prevents cross-origin simple form submissions.
export function readObject(event, maxBytes = 65536) {
  if (event.headers?.['content-type']?.split(';')[0].trim().toLowerCase() !== 'application/json') return null
  if (typeof event.body !== 'string' || event.body.length > maxBytes * 2) return null
  const bytes = Buffer.from(event.body, event.isBase64Encoded ? 'base64' : 'utf8')
  if (bytes.length > maxBytes) return null
  try {
    const value = JSON.parse(bytes.toString())
    return value && typeof value === 'object' && !Array.isArray(value) ? value : null
  } catch {
    return null
  }
}

let client
async function dynamo() {
  // The Lambda Node runtime supplies this module. Local tests inject an adapter.
  const { DynamoDB } = await import('@aws-sdk/client-dynamodb')
  return client ??= new DynamoDB({})
}

/** Store small JSON records in the app's existing IAM-scoped partition. */
export function records(name, db) {
  const { PERCHKIT_TABLE: TableName, PERCHKIT_SLUG: slug } = process.env
  if (!TableName || !slug || !/^[a-z][a-z0-9_-]{0,63}$/.test(name)) throw Error('Invalid collection or app configuration')
  const pk = { S: 'APPDATA#' + slug }
  const prefix = 'DATA#' + name + '#'
  function key(id) {
    if (typeof id !== 'string' || !/^[A-Za-z0-9_:-]{1,128}$/.test(id)) throw Error('Invalid record ID')
    return { pk, sk: { S: prefix + id } }
  }

  return {
    async get(id) {
      const { Item } = await (db ?? await dynamo()).getItem({ TableName, Key: key(id), ConsistentRead: true })
      return Item ? JSON.parse(Item.data.S) : null
    },
    // Use the unmodified JSON returned by get() for a compare-and-swap edit.
    async put(id, value, { createOnly = false, ifUnchanged } = {}) {
      const compare = ifUnchanged !== undefined
      if (compare && createOnly) throw Error('Choose either createOnly or ifUnchanged')
      const data = JSON.stringify(value)
      if (!data || Buffer.byteLength(data) > 65536) throw Error('Expected JSON up to 64 KiB')
      try {
        await (db ?? await dynamo()).putItem({
          TableName,
          Item: { ...key(id), data: { S: data } },
          ...(createOnly && { ConditionExpression: 'attribute_not_exists(pk)' }),
          ...(compare && {
            ConditionExpression: '#data = :previous',
            ExpressionAttributeNames: { '#data': 'data' },
            ExpressionAttributeValues: { ':previous': { S: JSON.stringify(ifUnchanged) } },
          }),
        })
        return true
      } catch (error) {
        if ((createOnly || compare) && error.name === 'ConditionalCheckFailedException') return false
        throw error
      }
    },
    async list({ limit = 25, after } = {}) {
      if (!Number.isInteger(limit) || limit < 1 || limit > 100) throw Error('Invalid page size')
      const { Items, LastEvaluatedKey } = await (db ?? await dynamo()).query({
        TableName,
        KeyConditionExpression: 'pk = :pk AND begins_with(sk, :prefix)',
        ExpressionAttributeValues: { ':pk': pk, ':prefix': { S: prefix } },
        ConsistentRead: true,
        ScanIndexForward: false,
        Limit: limit,
        ...(after && { ExclusiveStartKey: key(after) }),
      })
      return {
        items: (Items ?? []).map(item => ({ id: item.sk.S.slice(prefix.length), value: JSON.parse(item.data.S) })),
        next: LastEvaluatedKey?.sk.S.slice(prefix.length) ?? null,
      }
    },
  }
}

/** One response per invitation or account. Callers validate fields and authorize reports. */
export function form(name, { by = 'invitation', editable = false } = {}, db) {
  if (!['invitation', 'account'].includes(by)) throw Error('Unknown form identity')
  const data = records('form-' + name, db)
  function slot(visitor) {
    const id = by === 'invitation' ? visitor?.shareId : visitor?.userId
    if (!id) throw Error('Missing form identity')
    // A short-lived page can compare this opaque value after another tab redeems a link.
    // It never authenticates the request. Always recompute it from the gateway identity.
    return createHash('sha256').update(JSON.stringify([process.env.PERCHKIT_SLUG, name, by, id])).digest('base64url')
  }
  return {
    slot,
    read: visitor => data.get(slot(visitor)),
    submit: (visitor, fields) => data.put(slot(visitor), {
      fields, submittedAt: new Date().toISOString(), recipient: visitor.recipient ?? null,
    }, { createOnly: !editable }),
    list: data.list,
  }
}
