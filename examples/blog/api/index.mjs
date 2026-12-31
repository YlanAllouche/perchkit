import { randomUUID } from 'node:crypto'
import { identity, records, json, readObject } from '../../../sdk/server.mjs'

const validID = /^\d{13}-[0-9a-f-]{36}$/
const sample = {
  title: 'A morning on the water',
  body: 'At first light the lake looked perfectly still. Then a loon surfaced beside the canoe and drew a *silver line* all the way to the far shore.',
  publishedAt: '2026-09-12T12:00:00Z',
}
const sampleID = Date.parse(sample.publishedAt) + '-00000000-0000-0000-0000-000000000000'

// Use the last publication or edit time as the revision for conditional saves.
function revisionOf(article) {
  return article === sample ? 0 : Date.parse(article.editedAt ?? article.publishedAt)
}

function present(id, article, organizer) {
  const { title, body, publishedAt, editedAt } = article
  return { title, body, publishedAt, editedAt, ...(organizer && { id, revision: revisionOf(article) }) }
}

export async function posts(event, db) {
  const visitor = identity(event)
  if (!visitor) return json(403, {})
  if (event.rawPath !== '/api/posts') return json(404, {})
  const data = records('posts', db)
  const { method } = event.requestContext.http
  if (method === 'GET') {
    const after = event.queryStringParameters?.after
    if (after && !validID.test(after)) return json(400, {})
    const page = await data.list({ limit: 6, after })
    const articles = page.items.map(({ id, value }) => present(id, value, visitor.organizer))
    if (!after && !articles.length) articles.push(present(sampleID, sample, visitor.organizer))
    return json(200, { canPublish: visitor.organizer, articles, next: page.next })
  }
  if (method !== 'POST') return json(405, {})
  if (!visitor.organizer) return json(403, {})
  const input = readObject(event)
  const title = typeof input?.title === 'string' && input.title.trim()
  const body = typeof input?.body === 'string' && input.body.trim()
  if (!title || !body || title.length > 120 || body.length > 8000) return json(400, {})

  const now = new Date()
  if (input.id === undefined && input.revision === undefined) {
    const id = now.getTime() + '-' + randomUUID()
    const article = { title, body, publishedAt: now.toISOString() }
    if (!await data.put(id, article, { createOnly: true })) return json(409, {})
    return json(201, present(id, article, true))
  }

  const { id, revision } = input
  if (typeof id !== 'string' || !validID.test(id) || !Number.isSafeInteger(revision) || revision < 0) {
    return json(400, {})
  }
  const saved = await data.get(id)
  const current = saved ?? (id === sampleID ? sample : null)
  if (!current) return json(404, {})
  if (revision !== revisionOf(current)) return json(409, {})
  const editedAt = new Date(Math.max(now.getTime(), revision + 1)).toISOString()
  const article = { title, body, publishedAt: current.publishedAt, editedAt }
  // Check again atomically in case another organizer saved since our read.
  const condition = saved ? { ifUnchanged: saved } : { createOnly: true }
  if (!await data.put(id, article, condition)) return json(409, {})
  return json(200, present(id, article, true))
}

export const handler = event => posts(event)
