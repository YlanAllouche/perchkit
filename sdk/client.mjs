// Browser helpers for apps mounted at a shared path or a dedicated hostname.
async function request(path, body) {
  const response = await fetch(path, {
    mode: 'same-origin',
    cache: 'no-store',
    ...(body !== undefined && {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(body),
    }),
  })
  if (!response.ok) throw Object.assign(Error('Request failed (' + response.status + ')'), { status: response.status })
  return response.json()
}

// Presentation hints for mixed apps. Check permissions separately in the Lambda.
export const viewer = () => request('./_perchkit/viewer')

export function api(route, body) {
  if (!/^[a-zA-Z0-9_-]+(\/[a-zA-Z0-9_-]+)*$/.test(route)) throw Error('Expected an app-relative API route')
  return request('./api/' + route, body)
}
