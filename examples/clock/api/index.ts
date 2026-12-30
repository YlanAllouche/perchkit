// A public API has no human identity by default. Return only public data.
export const handler = async (event: { rawPath: string }) =>
  event.rawPath === '/api/time'
    ? {
        statusCode: 200,
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ utc: new Date().toISOString() }),
      }
    : { statusCode: 404, body: 'Not found' }
