import { Activity, History, LayoutGrid, Link2, Monitor, Package, ShieldCheck } from 'lucide-react'

const views = {
  Applications: LayoutGrid,
  Releases: Package,
  Activity,
  Shares: Link2,
  Devices: Monitor,
  Audit: History,
}
export type View = keyof typeof views

export type Navigate = (view: View, slug?: string, errorsOnly?: boolean) => void

export function Navigation({ view, go }: { view: View; go: Navigate }) {
  return (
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
            <button key={label} aria-current={view === label ? 'page' : undefined} onClick={() => go(label)}>
              <Icon size={16} />
              {label}
            </button>
          )
        })}
      </nav>
    </header>
  )
}
