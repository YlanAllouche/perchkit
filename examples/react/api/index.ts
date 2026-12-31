// Remove this directory for a purely static site.
export const handler = async (event: { rawPath: string }) => ({
  statusCode: event.rawPath === '/api/time' ? 200 : 404,
  headers: { 'content-type': 'application/json', 'cache-control': 'no-store' },
  body: JSON.stringify({ now: new Date().toISOString() })
})
