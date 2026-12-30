// The gateway supplies the verified grant ID. No ID or recipient in the
// browser's request body can change which invitation receives this answer.
export interface Request {
  rawPath: string
  requestContext: {
    http: { method: string }
    authorizer?: { lambda?: { shareId?: string; slug?: string } }
  }
  body?: string
  isBase64Encoded?: boolean
}
export type Answer = 'yes' | 'no'
export interface Ballots {
  read(id: string): Promise<Answer | null>
  saveOnce(id: string, answer: Answer): Promise<Answer>
}

function response(statusCode: number, answer?: Answer | null, grant?: string) {
  return {
    statusCode,
    headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
    body: JSON.stringify({ answer, grant }),
  }
}

export async function respond(event: Request, app: string, ballots: Ballots) {
  const context = event.requestContext.authorizer?.lambda
  if (!app || !context?.shareId || context.slug !== app) return response(403)
  if (event.rawPath !== '/api/rsvp') return response(404)
  const id = context.shareId
  const method = event.requestContext.http.method
  if (method === 'GET') return response(200, await ballots.read(id), id)
  if (method !== 'POST') return response(405)
  if (!event.body || event.body.length > 200) return response(400)
  let answer: unknown
  try {
    const raw = event.isBase64Encoded ? Buffer.from(event.body, 'base64').toString('utf8') : event.body
    const payload = JSON.parse(raw)
    // A second invitation in another tab replaces this app’s session cookie.
    // Reject an outdated form instead of saving under that new invitation.
    if (payload.expectedGrant !== undefined && payload.expectedGrant !== id) return response(412)
    answer = payload.answer
  } catch {
    return response(400)
  }
  if (answer !== 'yes' && answer !== 'no') return response(400)
  const saved = await ballots.saveOnce(id, answer)
  return response(saved === answer ? 200 : 409, saved)
}
