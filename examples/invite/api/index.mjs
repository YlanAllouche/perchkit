import { identity, json } from '../../../sdk/server.mjs'

export async function handler(event) {
  const guest = identity(event)
  if (!guest?.shareId) return json(403, {})
  if (event.rawPath !== '/api/guest') return json(404, {})
  if (event.requestContext.http.method !== 'GET') return json(405, {})
  // Keep the grant ID, recipient reference and management label private.
  return json(200, { displayName: guest.displayName })
}
