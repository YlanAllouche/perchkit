import { Activity, CircleAlert, LayoutGrid, Monitor } from 'lucide-react'
import type { Navigate } from './Navigation'
import type { App, RecordEvent } from './model'

type Snapshot<T> = { rows: T[]; loading: boolean; error?: string }
export function Metrics({
  apps,
  traffic,
  go,
}: {
  apps: Snapshot<App>
  traffic: Snapshot<RecordEvent>
  go: Navigate
}) {
  const count = apps.rows.length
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
  )
}
