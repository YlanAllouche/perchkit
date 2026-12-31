import { useState, useEffect } from 'react'
import type { User } from './model'

// Only the local CLI supplies a fragment. Remove it before navigation or API calls.
// Session storage is scoped to the CLI's loopback origin and browser tab.
const fragment = location.hash.slice(1)
if (fragment) history.replaceState(null, '', location.pathname + location.search)
const token = fragment || sessionStorage.getItem('perchkit') || ''
if (fragment) sessionStorage.setItem('perchkit', fragment)
export const local = Boolean(token)

type Result<T> = { path: string; refresh: number; data?: T; error?: string }

export async function request(path: string, init: RequestInit) {
  const response = await fetch('/api/' + path, {
    mode: 'same-origin',
    credentials: 'same-origin',
    cache: 'no-store',
    redirect: 'error',
    ...init,
  })
  if (!response.ok) {
    if (response.status === 401 || response.status === 403) {
      throw new Error(
        local
          ? 'Open the full URL printed by perchkit dashboard.'
          : 'Access denied. Check your Tailscale account and permissions.',
      )
    }
    const detail = local
      ? 'Check the active profile with perchkit doctor.'
      : 'Refresh to check the latest state.'
    throw new Error('Request failed (' + response.status + '). ' + detail)
  }
  return response
}

function useRead<T>(path: string, refresh: number, parse: (value: unknown) => T) {
  const [state, set] = useState<Result<T>>()
  useEffect(() => {
    if (!path) {
      set(undefined)
      return
    }
    const controller = new AbortController()
    const { signal } = controller
    request(path, { signal, headers: token ? { Authorization: 'Bearer ' + token } : undefined })
      .then((response) => response.json())
      .then(parse)
      .then((data) => {
        if (!signal.aborted) set({ path, refresh, data })
      })
      .catch((error) => {
        if (!signal.aborted) set({ path, refresh, error: error.message })
      })
    return () => controller.abort()
  }, [path, refresh, parse])
  // Never render another app's records while a new request is in flight.
  const current = state?.path === path && state.refresh === refresh ? state : undefined
  return { data: current?.data, loading: Boolean(path && !current), error: current?.error }
}

function list<T>(data: unknown): T[] {
  if (data === null) return []
  if (!Array.isArray(data)) throw new Error('Expected a list of records.')
  return data
}
export function useRows<T>(path: string, refresh: number) {
  const { data, ...status } = useRead(path, refresh, list<T>)
  return { ...status, rows: data ?? [] }
}

function profile(data: unknown) {
  if (!data || typeof data !== 'object' || !('id' in data) || !data.id)
    throw new Error('Unable to identify this dashboard user.')
  return data as User
}
export function useIdentity(refresh: number) {
  return useRead(local ? '' : 'whoami', refresh, profile)
}

export type Action = 'grant' | 'revoke-creator' | 'disable-user' | 'enable-user' | 'pause' | 'resume'

export async function changeAccess(action: Action, target: string, acknowledged: boolean) {
  if (local || !target || target === '.' || target === '..') throw new Error('Invalid dashboard operation.')
  if (action === 'grant' && !acknowledged) throw new Error('Confirm that the publishers trust one another.')
  const query = action === 'grant' ? '?trust-shared-origin=true' : ''
  await request('v1/' + action + '/' + encodeURIComponent(target) + query, {
    method: 'POST',
    headers: { 'X-Perchkit': '1' },
  })
}
