import { useState, useEffect } from 'react'

// A separate browser tab has to be opened with the URL from the local CLI.
// Never send the fragment in a request path or a referrer.
const token = location.hash.slice(1) || sessionStorage.getItem('perchkit') || ''
history.replaceState(null, '', '/')
if (token) sessionStorage.setItem('perchkit', token)

export function useRows<T>(path: string, refresh: number) {
  const [state, set] = useState<{ path: string; rows: T[]; error?: string }>({ path: '', rows: [] })
  useEffect(() => {
    if (!path) return
    const controller = new AbortController()
    set({ path: '', rows: [] })
    fetch('/api/' + path, {
      signal: controller.signal,
      headers: { Authorization: 'Bearer ' + token },
    })
      .then(async (response) => {
        if (response.status === 403) throw new Error('Open the full URL printed by perchkit dashboard.')
        if (!response.ok)
          throw new Error('Unable to read ' + path + '. Check the active profile with perchkit doctor.')
        const rows = (await response.json()) ?? []
        if (!Array.isArray(rows)) throw new Error('Unexpected CLI output for ' + path + '.')
        if (!controller.signal.aborted) set({ path, rows })
      })
      .catch((error) => {
        if (!controller.signal.aborted) set({ path, rows: [], error: error.message })
      })
    return () => controller.abort()
  }, [path, refresh])
  return state.path === path
    ? { ...state, loading: false }
    : { path, rows: [] as T[], loading: !!path, error: undefined }
}
