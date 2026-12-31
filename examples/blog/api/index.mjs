import { randomUUID } from 'node:crypto'
import { identity, records, json, readObject } from '../../../sdk/server.mjs'

export async function posts(event, db) {
  const visitor = identity(event)
  if (!visitor) return json(403, {})
  if (event.rawPath !== '/api/posts') return json(404, {})
  const data = records('posts', db)
  const { method } = event.requestContext.http
  if (method === 'GET') {
    const after = event.queryStringParameters?.after
    if (after && !/^\d{13}-[0-9a-f-]{36}$/.test(after)) return json(400, {})
    const page = await data.list({ limit: 6, after })
    return json(200, { canPublish: visitor.organizer, articles: page.items.map(item => item.value), next: page.next })
  }
  if (method !== 'POST') return json(405, {})
  if (!visitor.organizer) return json(403, {})
  const input = readObject(event)
  const title = typeof input?.title === 'string' && input.title.trim()
  const body = typeof input?.body === 'string' && input.body.trim()
  if (!title || !body || title.length > 120 || body.length > 8000) return json(400, {})

  const now = new Date()
  const article = { title, body, publishedAt: now.toISOString() }
  await data.put(now.getTime() + '-' + randomUUID(), article)
  return json(201, article)
}

export const handler = event => posts(event)
