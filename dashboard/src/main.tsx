import { useState, useEffect, type ReactNode } from 'react'
import { createRoot } from 'react-dom/client'
import {
  Activity,
  Archive,
  ArrowUpRight,
  ChevronRight,
  CircleAlert,
  Clock3,
  ExternalLink,
  Globe2,
  History,
  LayoutGrid,
  Link2,
  LockKeyhole,
  Monitor,
  Package,
  RefreshCw,
  Search,
  ShieldCheck,
  Terminal,
  Zap,
} from 'lucide-react'
import './style.css'

interface App {
  slug: string
  version: string
  access: string
  url: string
  function: string
  updatedAt: number
  expiresAt: number
}
interface Event {
  id: string
  slug: string
  version: string
  kind: string
  actor: string
  device: string
  deviceId: string
  os: string
  browser: string
  shareId: string
  method: string
  route: string
  status: number
  at: number
  durationMs: number
  bytes: number
}
interface Grant {
  id: string
  label: string
  recipient: string
  maxUses: number
  uses: number
  expiresAt: number
  createdAt: number
  revoked: boolean
}

const views = {
  Applications: LayoutGrid,
  Releases: Package,
  Activity,
  Shares: Link2,
  Devices: Monitor,
  Audit: History,
}
type View = keyof typeof views

// A separate browser tab has to be opened with the URL from the local CLI.
// Never send the fragment in a request path or a referrer.
const token = location.hash.slice(1) || sessionStorage.getItem('perchkit') || ''
history.replaceState(null, '', '/')
if (token) sessionStorage.setItem('perchkit', token)

function useRows<T>(path: string, refresh: number) {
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

const date = new Intl.DateTimeFormat(undefined, {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
  hour: 'numeric',
  minute: '2-digit',
})
function when(seconds: number) {
  return seconds ? (
    <time dateTime={new Date(seconds * 1000).toISOString()}>{date.format(seconds * 1000)}</time>
  ) : (
    '—'
  )
}
function access(app: App) {
  const expired = app.expiresAt > 0 && app.expiresAt <= Date.now() / 1000
  const Icon = app.access === 'public' ? Globe2 : app.access.includes('link') ? Link2 : LockKeyhole
  return (
    <span className={'badge ' + (expired ? 'bad' : app.access === 'public' ? 'sun' : 'good')}>
      <Icon size={13} />
      {expired ? 'Expired' : app.access}
    </span>
  )
}
function open(app: App) {
  if (!app.url?.startsWith('https://') || app.access.includes('link')) return null
  return (
    <a href={app.url} rel="noreferrer" target="_blank" title={app.url} aria-label={'Open ' + app.slug}>
      <ExternalLink size={16} />
    </a>
  )
}
function appName(app: App) {
  return (
    <span className="primary">
      <span className="glyph">{app.function ? <Zap size={18} /> : <Archive size={18} />}</span>
      <span>
        <strong>{app.slug}</strong>
        <small>{app.function ? 'Static + API' : 'Static site'}</small>
      </span>
    </span>
  )
}

type Row = { key: string; cells: ReactNode[] }
function Table({ head, rows }: { head: string[]; rows: Row[] }) {
  return (
    <div className="scroller">
      <table>
        <thead>
          <tr>
            {head.map((label) => (
              <th key={label}>{label}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.key}>
              {row.cells.map((cell, i) => (
                <td key={head[i]} data-title={head[i]}>
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Dashboard() {
  const [view, setView] = useState<View>('Applications')
  const [scope, choose] = useState('')
  const [query, search] = useState('')
  const [errorsOnly, filterErrors] = useState(false)
  const [updated, refresh] = useState(Date.now())
  const apps = useRows<App>('list', updated)
  const traffic = useRows<Event>('activity', updated)
  const audit = useRows<Event>(view === 'Audit' ? 'audit' : '', updated)
  const active = apps.rows.find((a) => a.slug === scope)
  const perApp = view === 'Releases' || view === 'Shares'
  const releases = useRows<App>(view === 'Releases' && active ? 'releases/' + scope : '', updated)
  const shares = useRows<Grant>(view === 'Shares' && active ? 'shares/' + scope : '', updated)
  const events = traffic.rows.filter((e) => !scope || e.slug === scope)
  const devices = new Map<string, Event>()
  for (const event of [...events].sort((a, b) => a.at - b.at)) {
    if (event.deviceId) devices.set(event.deviceId, event)
  }
  function go(next: View, slug = scope, onlyErrors = false) {
    filterErrors(onlyErrors)
    search('')
    choose(next === 'Applications' ? '' : slug)
    setView(next)
  }
  function matches(...fields: string[]) {
    return fields.join(' ').toLowerCase().includes(query.toLowerCase().trim())
  }
  function version(v: string) {
    return v ? <code title={v}>{v}</code> : '—'
  }
  const count = apps.rows.length
  const subheads = {
    Applications: 'Inspect deployments and their current audience.',
    Releases: 'Inspect release history for one application.',
    Activity: 'Up to 200 recent gateway requests. Direct public files served from storage are excluded.',
    Shares: 'Review invitation limits and expiry. Secret links are never displayed here.',
    Devices: 'Identified Tailscale devices in the latest 200 requests, ordered by last access.',
    Audit: 'Up to 200 recent changes recorded by Perchkit.',
  }
  const state = {
    Applications: apps,
    Releases: releases,
    Activity: traffic,
    Shares: shares,
    Devices: traffic,
    Audit: audit,
  }[view]
  const loading = apps.loading || state.loading
  const error = apps.error || state.error
  let head: string[]
  let rows: Row[]
  switch (view) {
    case 'Applications':
      head = ['Application', 'Audience', 'Current version', 'Updated', 'Details']
      rows = apps.rows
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
      rows = releases.rows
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
      rows = shares.rows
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
    case 'Devices':
      head = ['Device', 'Actor', 'OS / browser', 'Last app', 'Last seen']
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
      rows = audit.rows
        .filter((e) => (!scope || scope === e.slug) && matches(e.kind, e.slug, e.actor, e.version, e.shareId))
        .map((e) => ({
          key: e.id,
          cells: [when(e.at), e.kind, e.slug, e.actor, version(e.shareId || e.version)],
        }))
      break
  }
  const metrics = [
    { title: 'Applications', value: count, icon: LayoutGrid, tab: 'Applications' },
    { title: 'Recent requests', value: traffic.rows.length, icon: Activity, tab: 'Activity' },
    {
      title: 'Known devices',
      value: new Set(traffic.rows.map((e) => e.deviceId).filter(Boolean)).size,
      icon: Monitor,
      tab: 'Devices',
    },
    {
      title: 'Recent errors',
      value: traffic.rows.filter((e) => e.status >= 400).length,
      icon: CircleAlert,
      tab: 'Activity',
    },
  ] as const
  return (
    <>
      <header>
        <div className="wrap upper">
          <div className="brand">
            <svg width="34" height="34" viewBox="0 0 32 32" aria-hidden="true">
              <path fill="currentColor" d="M1 30 9 13H2Q10 11 15 4Q22 -3 27 6L32 10H26Q25 24 12 24L9 30Z" />
              <circle cx="22" cy="7" r="1.6" fill="white" />
            </svg>
            Perchkit
          </div>
          <span className="local">
            <ShieldCheck size={16} />
            Local · read only
          </span>
        </div>
        <nav className="wrap" aria-label="Workspace">
          {(Object.keys(views) as View[]).map((label) => {
            const Icon = views[label]
            return (
              <button
                key={label}
                aria-current={view === label ? 'page' : undefined}
                onClick={() => go(label)}
              >
                <Icon size={16} />
                {label}
              </button>
            )
          })}
        </nav>
      </header>
      <main className="wrap">
        <div className="toolbar">
          <div>
            <p className="eyebrow">Operator workspace</p>
            <h1>{view}</h1>
          </div>
          <button className="refresh" disabled={loading} onClick={() => refresh(Date.now())}>
            <RefreshCw size={15} />
            {loading ? 'Loading' : 'Refresh'}
          </button>
        </div>
        <section className="metrics" aria-label="All applications">
          {metrics.map(({ title, value, icon: Icon, tab }, i) => {
            const current = i ? traffic : apps
            return (
              <button key={title} onClick={() => go(tab, '', title === 'Recent errors')}>
                <span>
                  <Icon size={17} />
                  {title}
                </span>
                <strong>{current.loading || current.error ? '—' : value}</strong>
              </button>
            )
          })}
        </section>
        <section className="panel">
          <div className="filters">
            <label>
              <Search size={16} />
              <input
                type="search"
                aria-label={'Filter ' + view}
                value={query}
                placeholder={'Filter ' + view.toLowerCase()}
                onChange={(e) => search(e.target.value)}
              />
            </label>
            {view !== 'Applications' && (
              <select aria-label="Application" value={scope} onChange={(e) => choose(e.target.value)}>
                <option value="">{perApp ? 'Select app' : 'All applications'}</option>
                {apps.rows.map((a) => (
                  <option key={a.slug} value={a.slug}>
                    {a.slug}
                  </option>
                ))}
              </select>
            )}
            {view === 'Activity' && (
              <select
                aria-label="Result"
                value={errorsOnly ? 'error' : 'all'}
                onChange={(e) => filterErrors(e.target.value === 'error')}
              >
                <option value="all">All results</option>
                <option value="error">Errors only</option>
              </select>
            )}
            {active && (
              <div className="scope">
                {access(active)}
                {open(active)}
              </div>
            )}
          </div>
          <div className="caption">{subheads[view]}</div>
          {error ? (
            <p className="empty" role="alert">
              {error}
            </p>
          ) : loading ? (
            <p className="empty" role="status">
              Reading records…
            </p>
          ) : perApp && !active ? (
            <p className="empty">Select an application to view its {view.toLowerCase()}.</p>
          ) : rows.length ? (
            <Table head={head} rows={rows} />
          ) : (
            <div className="empty">
              <Terminal size={24} />
              <strong>
                {query || errorsOnly ? 'No matching records' : 'No ' + view.toLowerCase() + ' yet'}
              </strong>
              {view === 'Applications' && !query && <code>perchkit deploy ./dist</code>}
            </div>
          )}
        </section>
        <footer>
          <span>
            <Clock3 size={15} />
            Snapshot requested {new Date(updated).toLocaleTimeString()} · {date.resolvedOptions().timeZone}
          </span>
          <a href="https://github.com/YlanAllouche/perchkit" target="_blank" rel="noreferrer">
            Documentation <ArrowUpRight size={14} />
          </a>
        </footer>
      </main>
    </>
  )
}

createRoot(document.getElementById('root')!).render(<Dashboard />)
