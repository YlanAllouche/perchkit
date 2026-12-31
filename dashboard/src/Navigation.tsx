import logo from '../../favicon.svg'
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
          <img width="48" height="48" src={logo} alt="" />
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
