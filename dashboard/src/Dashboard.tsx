import { useState } from 'react'
import { ArrowUpRight, Clock3, RefreshCw, Search, Terminal } from 'lucide-react'
import { Navigation, type View } from './Navigation'
import { Metrics } from './Metrics'
import { Table } from './Table'
import { records } from './records'
import { access, date, open } from './format'
import { useRows } from './useRows'
import type { App, Grant, RecordEvent } from './model'

export function Dashboard() {
  const [view, setView] = useState<View>('Applications')
  const [scope, choose] = useState('')
  const [query, search] = useState('')
  const [errorsOnly, filterErrors] = useState(false)
  const [updated, refresh] = useState(Date.now())
  const apps = useRows<App>('list', updated)
  const traffic = useRows<RecordEvent>('activity', updated)
  const audit = useRows<RecordEvent>(view === 'Audit' ? 'audit' : '', updated)
  const active = apps.rows.find((a) => a.slug === scope)
  const perApp = view === 'Releases' || view === 'Shares'
  const releases = useRows<App>(view === 'Releases' && active ? 'releases/' + scope : '', updated)
  const shares = useRows<Grant>(view === 'Shares' && active ? 'shares/' + scope : '', updated)
  function go(next: View, slug = scope, onlyErrors = false) {
    filterErrors(onlyErrors)
    search('')
    choose(next === 'Applications' ? '' : slug)
    setView(next)
  }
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
  const { head, rows } = records({
    view,
    scope,
    active,
    go,
    query,
    errorsOnly,
    apps: apps.rows,
    shares: shares.rows,
    releases: releases.rows,
    traffic: traffic.rows,
    audit: audit.rows,
  })
  return (
    <>
      <Navigation view={view} go={go} />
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
        <Metrics apps={apps} traffic={traffic} go={go} />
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
