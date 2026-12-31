import { useEffect, useState, type ReactNode } from 'react'
import { ArrowUpRight, RefreshCw, Search } from 'lucide-react'
import { Navigation, useNavigation, type View } from './Navigation'
import { AppControls, Permissions } from './Admin'
import { Invitations } from './Invitations'
import { Overview } from './Metrics'
import { Table } from './Table'
import { AppList, Visits, matches, releases, auditRows, deviceRows } from './records'
import { audience, date, deviceType, open, status } from './format'
import { local, useIdentity, useRows } from './useRows'
import type { App, Grant, RecordEvent, User } from './model'

const captions: Partial<Record<View, string>> = {
  Releases: 'The audience shown is the one each release had when published.',
  Activity: 'Up to 200 recent requests across apps. Public page visits may be delayed or missing.',

  Devices: 'Latest observation for each identified Tailscale device in the recent request sample.',
  Audit: 'Up to 200 recent changes recorded by Perchkit.',
  People: 'Add people from Tailscale, grant publishing access and transfer app ownership.',
}
const empty: Partial<Record<View, string>> = {
  Activity: 'No requests in the current sample.',
  Devices: 'No identified Tailscale devices in the current sample.',
  Shares: 'No invitations for this app.',
  Releases: 'No releases for this app.',
  Audit: 'No changes in the current sample.',
  People: 'No users to show.',
}

interface Filters {
  query: string
  filter: string
}
export function Dashboard() {
  const { view, slug, go } = useNavigation()
  const [updated, refresh] = useState(Date.now)
  const [notice, notify] = useState('')
  const [filters, setFilters] = useState<Record<string, Filters>>({})
  const screen = slug + '/' + view
  const { query, filter } = filters[screen] ?? { query: '', filter: '' }
  function apply(query: string, filter: string) {
    setFilters((prev) => ({ ...prev, [screen]: { query, filter } }))
  }
  function reload(message = '') {
    notify(message)
    refresh(Date.now())
  }

  const identity = useIdentity(updated)
  const user = identity.data
  const enabled = local || Boolean(user && !user.disabled)
  const admin = enabled && user?.admin === true
  const people = view === 'People'
  const apps = useRows<App>(enabled ? 'list' : '', updated)
  const active = apps.rows.find((a) => a.slug === slug)
  const traffic = useRows<RecordEvent>(
    enabled && ['Apps', 'Overview', 'Activity', 'Devices', 'Shares'].includes(view)
      ? slug && !local
        ? 'activity/' + encodeURIComponent(slug)
        : 'activity'
      : '',
    updated,
  )
  const audit = useRows<RecordEvent>(
    enabled && (view === 'Overview' || view === 'Audit') ? 'audit' : '',
    updated,
  )
  const versions = useRows<App>(
    view === 'Releases' && active ? 'releases/' + encodeURIComponent(active.slug) : '',
    updated,
  )
  const grants = useRows<Grant>(
    (view === 'Shares' || view === 'Activity') && active ? 'shares/' + encodeURIComponent(active.slug) : '',
    updated,
  )
  const users = useRows<User>(people && admin ? 'users' : '', updated)
  const loading = [identity, apps, traffic, audit, versions, grants, users].some((r) => r.loading)
  const error =
    identity.error ||
    apps.error ||
    audit.error ||
    versions.error ||
    grants.error ||
    users.error ||
    (view !== 'Apps' && traffic.error)
  const title = view === 'Apps' ? (user && !admin ? 'My apps' : 'All apps') : view
  useEffect(() => {
    document.title = [title, slug, local ? 'Perchkit · Local dashboard' : 'Perchkit']
      .filter(Boolean)
      .join(' · ')
    notify('')
  }, [screen, title, slug])

  const events = traffic.rows.filter((e) => !slug || e.slug === slug).sort((a, b) => b.at - a.at)
  const changes = audit.rows.filter((e) => !slug || e.slug === slug).sort((a, b) => b.at - a.at)
  const options =
    view === 'Apps'
      ? ['All audiences', ...new Set(apps.rows.map((a) => audience(a.access)))]
      : view === 'Activity'
        ? ['All results', 'Errors only']
        : view === 'Shares'
          ? ['All statuses', 'Active', 'Revoked', 'At limit', 'Expired']
          : null
  const selected = options?.includes(filter) ? filter : ''
  function page(): { body: ReactNode; count?: number } {
    switch (view) {
      case 'Apps': {
        const list = apps.rows.filter(
          (a) =>
            (!selected || selected === audience(a.access)) &&
            matches(
              query,
              a.slug,
              a.version,
              a.releaseNumber && '#' + a.releaseNumber,
              a.access,
              audience(a.access),
              status(a),
              a.function ? 'Static + API' : 'Static site',
            ),
        )
        return {
          count: list.length,
          body: <AppList apps={list} events={traffic.error ? undefined : events} go={go} />,
        }
      }
      case 'Overview':
        return { body: active && <Overview app={active} events={events} changes={changes} go={go} /> }
      case 'People': {
        const list = users.rows.filter((u) =>
          matches(
            query,
            u.displayName,
            u.login,
            u.id,
            u.admin ? 'admin' : u.canCreate ? 'creator' : 'member',
            u.disabled ? 'disabled' : '',
          ),
        )
        return {
          count: list.length,
          body: admin && user && (
            <Permissions
              users={list}
              allUsers={users.rows}
              apps={apps.rows}
              viewer={user}
              changed={reload}
              updated={updated}
            />
          ),
        }
      }
      case 'Shares':
        return {
          body: active && (
            <Invitations
              key={active.slug}
              app={active}
              grants={grants.rows}
              events={events}
              query={query}
              filter={selected}
              admin={admin}
              changed={reload}
            />
          ),
        }
      case 'Activity': {
        const byId = new Map(grants.rows.map((g) => [g.id, g]))
        const list = events.filter(
          (e) =>
            (!selected || e.status >= 400) &&
            matches(
              query,
              e.slug,
              e.method,
              e.route,
              e.kind,
              e.actor,
              e.device,
              deviceType(e),
              e.browser,
              e.os,
              e.shareId,
              e.shareLabel,
              byId.get(e.shareId)?.label,
              byId.get(e.shareId)?.displayName,
              e.status,
            ),
        )
        return {
          count: list.length,
          body: <Visits events={list} scoped={!!active} grants={grants.rows} go={go} />,
        }
      }
      default: {
        const table =
          view === 'Devices'
            ? deviceRows(events, query)
            : view === 'Audit'
              ? auditRows(changes, query, !!active, go, apps.rows)
              : releases(versions.rows, active!, query)
        return { count: table.rows.length, body: <Table {...table} /> }
      }
    }
  }
  function content() {
    if (error)
      return (
        <p className="empty warning" role="alert">
          {error}
        </p>
      )
    if (loading)
      return (
        <p className="empty" role="status">
          Reading records…
        </p>
      )
    if (user?.disabled) return <p role="alert">Dashboard access is disabled. Contact your administrator.</p>
    if ((slug && !active) || (people && !admin))
      return (
        <div className="empty">
          <p>This page is unavailable to your account.</p>
          <button className="text" onClick={() => go('Apps')}>
            All apps
          </button>
        </div>
      )
    const { body, count } = page()
    return (
      <>
        <div className="controls">
          <h1>
            {title}
            {count !== undefined && (
              <span className="total" aria-live="polite">
                {count}
              </span>
            )}
          </h1>
          {view === 'Overview' && active ? (
            <div className="actions">
              {open(active, true)}
              <AppControls app={active} user={user} changed={reload} />
            </div>
          ) : (
            <div className="filters">
              <label className="search">
                <Search size={17} />
                <input
                  type="search"
                  value={query}
                  aria-label={'Filter ' + view}
                  placeholder={view === 'Apps' ? 'Find an app' : 'Search ' + view.toLowerCase()}
                  onChange={(e) => apply(e.target.value, selected)}
                />
              </label>
              {options && (
                <select
                  aria-label={options[0]}
                  value={selected}
                  onChange={(e) => apply(query, e.target.value)}
                >
                  {options.map((label, i) => (
                    <option key={label} value={i ? label : ''}>
                      {label}
                    </option>
                  ))}
                </select>
              )}
            </div>
          )}
        </div>
        {captions[view] && <p className="intro">{captions[view]}</p>}
        {view === 'Apps' && traffic.error && (
          <p className="warning" role="alert">
            Recent activity is unavailable. Refresh to try again.
          </p>
        )}
        {count === 0 ? (
          <div className="empty">
            {query || selected ? (
              <>
                <p>No matching records.</p>
                <button className="text" onClick={() => apply('', '')}>
                  Clear filters
                </button>
              </>
            ) : view === 'Apps' ? (
              <>
                <h2>No apps yet</h2>
                {local ? (
                  <code>perchkit deploy ./dist</code>
                ) : (
                  <p>
                    {user?.canCreate
                      ? 'Your apps will appear here after deployment.'
                      : 'Contact your administrator to request creator access.'}
                  </p>
                )}
              </>
            ) : (
              empty[view]
            )}
          </div>
        ) : (
          body
        )}
      </>
    )
  }
  return (
    <>
      <Navigation view={view} go={go} apps={apps.rows} active={active} user={user} />
      <main className="wrap" key={screen} aria-busy={loading}>
        {notice && (
          <p role="status" className="good">
            {notice}
          </p>
        )}
        {content()}
      </main>
      <footer className="wrap">
        <span>
          Snapshot requested {new Date(updated).toLocaleTimeString()} · {date.resolvedOptions().timeZone}
        </span>
        <div className="actions">
          <button className="text" disabled={loading} onClick={() => reload()}>
            <RefreshCw size={15} />
            Refresh
          </button>
          <a href="https://github.com/YlanAllouche/perchkit" target="_blank" rel="noreferrer">
            Docs <ArrowUpRight size={14} />
          </a>
        </div>
      </footer>
    </>
  )
}
