import { ChevronRight } from 'lucide-react'
import type { App, Grant, RecordEvent } from './model'
import type { Navigate, View } from './Navigation'
import type { Row } from './Table'
import { access, appName, open, when, version } from './format'

interface Records {
  apps: App[]
  active?: App
  releases: App[]
  shares: Grant[]
  traffic: RecordEvent[]
  audit: RecordEvent[]
  scope: string
  view: View
  go: Navigate
  query: string
  errorsOnly: boolean
}

export function records({
  apps,
  active,
  releases,
  shares,
  traffic,
  audit,
  scope,
  view,
  go,
  query,
  errorsOnly,
}: Records) {
  const events = traffic.filter((e) => !scope || e.slug === scope)
  function matches(...fields: string[]) {
    return fields.join(' ').toLowerCase().includes(query.toLowerCase().trim())
  }
  let head: string[]
  let rows: Row[]
  switch (view) {
    case 'Applications':
      head = ['Application', 'Audience', 'Current version', 'Updated', 'Details']
      rows = apps
        .filter((a) => matches(a.slug, a.access, a.version))
        .map((a) => ({
          key: a.slug,
          cells: [
            <button className="plain" onClick={() => go('Releases', a.slug)}>
              {appName(a)}
            </button>,
            access(a),
            version(a.version),
            when(a.updatedAt),
            <div className="actions">
              {open(a)}
              <button aria-label={'View activity for ' + a.slug} onClick={() => go('Activity', a.slug)}>
                <ChevronRight size={19} />
              </button>
            </div>,
          ],
        }))
      break
    case 'Releases':
      head = ['Version', 'Runtime', 'Audience at deploy', 'Published', 'Current']
      rows = releases
        .filter((a) => matches(a.version, a.access, a.function))
        .map((a) => ({
          key: a.version,
          cells: [
            version(a.version),
            a.function || 'Static',
            a.access,
            when(a.updatedAt),
            a.version === active?.version ? <span className="badge good">Current</span> : '—',
          ],
        }))
      break
    case 'Shares':
      head = ['Label / ID', 'Recipient reference', 'Uses', 'Expires', 'Status']
      rows = shares
        .filter((g) => matches(g.label, g.id, g.recipient))
        .map((g) => {
          const status = g.revoked
            ? 'Revoked'
            : g.expiresAt > 0 && g.expiresAt <= Date.now() / 1000
              ? 'Expired'
              : g.maxUses > 0 && g.uses >= g.maxUses
                ? 'At limit'
                : 'Active'
          return {
            key: g.id,
            cells: [
              <>
                <strong>{g.label || 'Untitled'}</strong>
                <small>{g.id}</small>
              </>,
              g.recipient || '—',
              g.uses + ' / ' + (g.maxUses || '∞'),
              g.expiresAt ? when(g.expiresAt) : 'No expiry',
              <span className={'badge ' + (status === 'Active' ? 'good' : '')}>{status}</span>,
            ],
          }
        })
      break
    case 'Devices': {
      head = ['Device', 'Actor', 'OS / browser', 'Last app', 'Last seen']
      const devices = new Map<string, RecordEvent>()
      for (const event of [...events].sort((a, b) => a.at - b.at)) {
        if (event.deviceId) devices.set(event.deviceId, event)
      }
      rows = [...devices.values()]
        .sort((a, b) => b.at - a.at)
        .filter((e) => matches(e.device, e.deviceId, e.actor, e.os, e.slug))
        .map((e) => ({
          key: e.deviceId,
          cells: [
            <>
              <strong>{e.device || 'Unnamed device'}</strong>
              <small>{e.deviceId}</small>
            </>,
            e.actor || '—',
            [e.os, e.browser].filter(Boolean).join(' · ') || '—',
            e.slug,
            when(e.at),
          ],
        }))
      break
    }
    case 'Activity':
      head = ['Time', 'App / request', 'Actor / device', 'Result', 'Duration']
      rows = events
        .filter((e) => !errorsOnly || e.status >= 400)
        .filter((e) =>
          matches(e.slug, e.route, e.kind, e.actor, e.device, e.browser, e.shareId, String(e.status)),
        )
        .map((e) => ({
          key: e.id,
          cells: [
            when(e.at),
            <>
              <strong>{e.slug}</strong>
              <small>
                {e.method} {e.route || e.kind}
              </small>
            </>,
            <>
              {e.actor || 'Anonymous'}
              <small>{[e.device, e.os, e.browser, e.shareId].filter(Boolean).join(' · ')}</small>
            </>,
            <span className={'badge ' + (e.status >= 400 ? 'bad' : 'good')}>{e.status || e.kind}</span>,
            e.durationMs + ' ms',
          ],
        }))
      break
    case 'Audit':
      head = ['Time', 'Action', 'Application', 'Actor', 'Grant / version']
      rows = audit
        .filter((e) => (!scope || scope === e.slug) && matches(e.kind, e.slug, e.actor, e.version, e.shareId))
        .map((e) => ({
          key: e.id,
          cells: [when(e.at), e.kind, e.slug, e.actor, version(e.shareId || e.version)],
        }))
      break
  }
  return { head, rows }
}
