import { ChevronRight } from 'lucide-react'
import type { ReactNode } from 'react'
import type { App, RecordEvent } from './model'
import type { Navigate, View } from './Navigation'
import { audience, version, when } from './format'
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
      <div className="facts">
        {fact('Releases', 'Current release', version(app.version, app.releaseNumber))}
        {fact('Shares', 'Audience', audience(app.access))}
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
