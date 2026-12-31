import { ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import type { App, RecordEvent } from './model'
import type { Navigate, View } from './Navigation'
import { audience, identitySource, version, when } from './format'
import { devices, Visits } from './records'

export function Overview({
  app,
  events,
  changes,
  go,
}: {
  app: App
  events: RecordEvent[]
  changes: RecordEvent[]
  go: Navigate
}) {
  function fact(view: View, label: string, value: ReactNode) {
    return (
      <button className="fact" onClick={() => go(view)}>
        <span>{label}</span>
        <strong>{value}</strong>
        <ChevronRight size={17} />
      </button>
    )
  }
  const last = changes[0]
  return (
    <>
      {app.paused && <p className="warning">This app is paused.</p>}
      {app.warning && <p className="warning">{app.warning}</p>}
      <div className="facts">
        <div className="fact">
          <span>Address</span>
          <strong>{app.url || 'Unavailable'}</strong>
        </div>
        <div className="fact">
          <span>Audience</span>
          <strong>{app.access === 'mixed' ? 'Everyone' : audience(app.access)}</strong>
        </div>
        <div className="fact">
          <span>Identity source</span>
          <strong>{identitySource(app.access)}</strong>
        </div>
        {['link', 'mixed', 'tailnet-link'].includes(app.access) &&
          fact('Shares', 'Invitations', 'View shares')}
        {fact('Releases', 'Current release', version(app.version, app.releaseNumber))}
        {fact('Devices', 'Known devices', devices(events).length + ' in recent activity')}
        {fact(
          'Audit',
          'Last change',
          last ? (
            <>
              {last.kind.replace(/^audit\./, '')} · {when(last.at, 'day')}
            </>
          ) : (
            'None in sample'
          ),
        )}
      </div>
      <div className="between">
        <h2>Latest activity</h2>
        <button className="text" onClick={() => go('Activity')}>
          View activity
          <ChevronRight size={15} />
        </button>
      </div>
      {events.length ? (
        <Visits events={events.slice(0, 3)} scoped go={go} />
      ) : (
        <p className="empty">No requests for this app in the current sample.</p>
      )}
    </>
  )
}
