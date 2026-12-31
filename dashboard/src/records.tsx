import { ChevronDown, ChevronRight } from 'lucide-react'
import type { App, Grant, RecordEvent } from './model'
import type { Navigate } from './Navigation'
import type { Row } from './Table'
import { access, audience, Device, Mark, open, version, when } from './format'

export function matches(q: string, ...fields: unknown[]) {
  return fields.join(' ').toLowerCase().includes(q.trim().toLowerCase())
}

export function devices(events: RecordEvent[]) {
  const seen = new Map<string, RecordEvent>()
  for (const e of events) if (e.deviceId && !seen.has(e.deviceId)) seen.set(e.deviceId, e)
  return [...seen.values()]
}

export function AppList({ apps, events, go }: { apps: App[]; events?: RecordEvent[]; go: Navigate }) {
  const traffic = new Map<string, RecordEvent[]>()
  for (const e of events ?? []) {
    if (!traffic.has(e.slug)) traffic.set(e.slug, [])
    traffic.get(e.slug)!.push(e)
  }
  return (
    <>
      <div className="app-row labels">
        <span>App</span>
        <span className="aud">Audience</span>
        <span className="release">Release</span>
        <span className="traffic">Last request</span>
      </div>
      {apps.map((a) => {
        const visits = traffic.get(a.slug)
        return (
          <div className="app-row" key={a.slug}>
            <button
              className="choose"
              onClick={() => go('Overview', a.slug)}
              aria-label={'View ' + a.slug + ' overview'}
            >
              <Mark slug={a.slug} />
              <span>
                <strong>{a.slug}</strong>
                <small className="kind">{a.function ? 'Static + API' : 'Static site'}</small>
                <span className="mobile">{access(a)}</span>
              </span>
            </button>
            <span className="aud">{access(a)}</span>
            <span className="release">
              {version(a.version)}
              <small>{when(a.updatedAt, 'day')}</small>
            </span>
            <button
              className="traffic"
              onClick={() => go('Activity', a.slug)}
              aria-label={'View activity for ' + a.slug}
            >
              {visits ? (
                <>
                  {when(visits[0].at, 'time')}
                  <small>
                    {visits.length} recent {visits.length === 1 ? 'request' : 'requests'}
                  </small>
                </>
              ) : events ? (
                'None in sample'
              ) : (
                'Unavailable'
              )}
            </button>
            {open(a)}
          </div>
        )
      })}
    </>
  )
}

export function Visits({ events, scoped, go }: { events: RecordEvent[]; scoped: boolean; go: Navigate }) {
  const cls = 'event' + (scoped ? ' scoped' : '')
  return (
    <>
      <div className={cls + ' labels'}>
        <span>Time</span>
        {!scoped && <span className="app-cell">App</span>}
        <span>Visitor</span>
        <span>Device and browser</span>
      </div>
      {events.map((e) => (
        <details key={e.id} name="request" className="visit">
          <summary className={cls}>
            <span>
              {when(e.at, 'time')}
              <small className={scoped ? '' : 'wide'}>{when(e.at, 'day')}</small>
              {!scoped && (
                <small className="mobile">
                  <Mark slug={e.slug} />
                  {e.slug}
                </small>
              )}
            </span>
            {!scoped && (
              <span className="app-cell pair">
                <Mark slug={e.slug} />
                {e.slug}
              </span>
            )}
            <span>{e.actor || (e.shareId ? 'Invitee' : 'Anonymous')}</span>
            <Device event={e} />
            <ChevronDown className="chev" size={17} aria-label="More details" />
          </summary>
          <dl className="details">
            <div>
              <dt>HTTP status</dt>
              <dd className={e.status >= 400 ? 'warning' : ''}>{e.status || 'Unavailable'}</dd>
            </div>
            <div>
              <dt>Response time</dt>
              <dd>{e.durationMs > 0 ? e.durationMs + ' ms' : 'Unavailable'}</dd>
            </div>
            <div>
              <dt>Request</dt>
              <dd>
                {e.method} {e.route || e.kind}
              </dd>
            </div>
            <div>
              <dt>Time</dt>
              <dd>{when(e.at)}</dd>
            </div>
            <div>
              <dt>System</dt>
              <dd>{e.os || 'Unknown'}</dd>
            </div>
            <div>
              <dt>Version</dt>
              <dd>{version(e.version)}</dd>
            </div>
            {e.shareId && (
              <div>
                <dt>Invitation ID</dt>
                <dd>{e.shareId}</dd>
              </div>
            )}
            {e.deviceId && (
              <div>
                <dt>Device ID</dt>
                <dd>{e.deviceId}</dd>
              </div>
            )}
          </dl>
          {!scoped && (
            <button className="text" onClick={() => go('Activity', e.slug)}>
              Activity for {e.slug}
              <ChevronRight size={15} />
            </button>
          )}
        </details>
      ))}
    </>
  )
}

export function shareStatus(g: Grant) {
  if (g.revoked) return 'Revoked'
  if (g.expiresAt > 0 && g.expiresAt <= Date.now() / 1000) return 'Expired'
  if (g.maxUses > 0 && g.uses >= g.maxUses) return 'At limit'
  return 'Active'
}

type Records = { head: string[]; rows: Row[] }
export function releases(rows: App[], current: App, q: string): Records {
  return {
    head: ['Version', 'Runtime', 'Audience at deploy', 'Status'],
    rows: rows
      .filter((a) => matches(q, a.version, a.access, audience(a.access), a.function || 'Static'))
      .map((a) => ({
        key: a.version,
        cells: [
          <>
            {version(a.version)}
            <small>{when(a.updatedAt)}</small>
          </>,
          a.function || 'Static',
          audience(a.access),
          a.version === current.version ? <strong className="good">Current</strong> : 'Previous',
        ],
      })),
  }
}

export function shares(rows: Grant[], q: string, filter: string): Records {
  return {
    head: ['Invitation', 'Recipient', 'Uses and expiry', 'Status'],
    rows: rows
      .filter((g) => matches(q, g.label, g.id, g.recipient) && (!filter || shareStatus(g) === filter))
      .map((g) => {
        const s = shareStatus(g)
        return {
          key: g.id,
          cells: [
            <>
              <strong>{g.label || 'Untitled'}</strong>
              <small>{g.id}</small>
            </>,
            g.recipient || '—',
            <>
              {g.uses} / {g.maxUses || '∞'}
              <small>{g.expiresAt ? when(g.expiresAt) : 'No expiry'}</small>
            </>,
            <span className={s === 'Active' ? 'good' : ''}>{s}</span>,
          ],
        }
      }),
  }
}

export function deviceRows(events: RecordEvent[], q: string): Records {
  return {
    head: ['Device', 'Actor', 'OS / browser', 'Last seen'],
    rows: devices(events)
      .filter((e) => matches(q, e.device, e.deviceId, e.actor, e.os, e.browser, e.slug))
      .map((e) => ({
        key: e.deviceId,
        cells: [
          <>
            <strong>{e.device || 'Unnamed device'}</strong>
            <small>{e.deviceId}</small>
          </>,
          e.actor || '—',
          [e.os, e.browser].filter(Boolean).join(' · ') || '—',
          <>
            {when(e.at)}
            <small>{e.slug}</small>
          </>,
        ],
      })),
  }
}
export function auditRows(
  rows: RecordEvent[],
  q: string,
  scoped: boolean,
  go: Navigate,
  apps: App[],
): Records {
  const current = new Set(apps.map((app) => app.slug))
  return {
    head: ['Time', scoped ? 'Action' : 'App', scoped ? 'Actor' : 'Action and actor', 'Grant or version'],
    rows: rows
      .filter((e) => matches(q, e.kind, e.actor, e.slug, e.version, e.shareId))
      .map((e) => {
        const action = e.kind.replace(/^audit\./, '')
        return {
          key: e.id,
          cells: [
            when(e.at),
            scoped ? (
              action
            ) : !current.has(e.slug) ? (
              e.slug === '_management' ? (
                'Permissions'
              ) : (
                e.slug
              )
            ) : (
              <button className="pair" onClick={() => go('Audit', e.slug)}>
                <Mark slug={e.slug} />
                {e.slug}
              </button>
            ),
            scoped ? (
              e.actor
            ) : (
              <>
                {action}
                <small>{e.actor}</small>
              </>
            ),
            version(e.shareId || e.version),
          ],
        }
      }),
  }
}
