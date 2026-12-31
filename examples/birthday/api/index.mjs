import { identity, form, json, readObject } from '../../../sdk/server.mjs'

export async function attendance(event, db) {
  const visitor = identity(event)
  if (!visitor) return json(403, {})
  if (event.rawPath !== '/api/attendance') return json(404, {})
  const { method } = event.requestContext.http
  const replies = form('attendance', { by: 'invitation' }, db)

  if (visitor.organizer) {
    if (method !== 'GET') return json(403, {})
    const after = event.queryStringParameters?.after
    if (after && !/^[A-Za-z0-9_-]{43}$/.test(after)) return json(400, {})
    const page = await replies.list({ after })
    return json(200, {
      view: 'organizer',
      replies: page.items.map(({ value }) => ({
        recipient: value.recipient,
        displayName: value.fields.displayName,
        attending: value.fields.attending,
      })),
      next: page.next,
    })
  }
  if (!visitor.shareId) return method === 'GET' ? json(200, { view: 'public' }) : json(403, {})

  // One invitation is one slot, even on a different device. A forwarded link
  // can also occupy it, so never reveal the saved answer to a link holder.
  const slot = replies.slot(visitor)
  if (method === 'GET') {
    const page = { view: 'guest', slot, answered: !!await replies.read(visitor) }
    // Only the optional greeting is intended for anyone holding the link.
    if (visitor.displayName) page.displayName = visitor.displayName
    return json(200, page)
  }
  if (method !== 'POST') return json(405, {})
  const input = readObject(event, 512)
  if (typeof input?.attending !== 'boolean') return json(400, {})
  if (input.slot !== slot) return json(412, {})
  // Save the name on the verified invitation with this reply, never a name from the browser.
  await replies.submit(visitor, { attending: input.attending, displayName: visitor.displayName || undefined })
  // Identical response for a retry or a conflicting second answer.
  return json(200, { answered: true })
}

export const handler = event => attendance(event)
