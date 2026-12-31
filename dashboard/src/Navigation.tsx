import { useEffect, useRef, useState } from 'react'
import {
  Activity,
  ArrowLeft,
  ChevronDown,
  History,
  LayoutGrid,
  LayoutDashboard,
  Mail,
  Menu,
  Monitor,
  ScrollText,
  ShieldCheck,
  Users,
  X,
} from 'lucide-react'
import logo from '../../favicon.svg'
import { access, Mark, Profile } from './format'
import type { App, User } from './model'
import { local } from './useRows'

const globalTabs = ['Apps', 'Activity', 'Devices', 'Audit'] as const
const appTabs = ['Overview', 'Activity', 'Releases', 'Shares', 'Devices', 'Audit'] as const
export type View = (typeof globalTabs)[number] | (typeof appTabs)[number] | 'People'
export type Navigate = (view: View, slug?: string) => void

const icons = {
  Apps: LayoutGrid,
  Activity,
  Devices: Monitor,
  Audit: ScrollText,
  Overview: LayoutDashboard,
  Releases: History,
  Shares: Mail,
  People: Users,
}

function readRoute() {
  const params = new URLSearchParams(location.search)
  const rawView = params.get('view')
  const view = rawView === 'permissions' ? 'people' : rawView
  const slug = params.get('app') || ''
  const choices: readonly View[] = slug ? appTabs : [...globalTabs, 'People']
  return { view: choices.find((t) => t.toLowerCase() === view) ?? choices[0], slug }
}

export function useNavigation() {
  const [route, setRoute] = useState(readRoute)
  useEffect(() => {
    const back = () => setRoute(readRoute())
    window.addEventListener('popstate', back)
    return () => window.removeEventListener('popstate', back)
  }, [])
  const go: Navigate = (view, slug = route.slug) => {
    if (view === 'Apps' || view === 'People') slug = ''
    if (view === route.view && slug === route.slug) return
    const url = new URL(location.href)
    url.search = ''
    if (slug) url.searchParams.set('app', slug)
    if (view !== 'Apps') url.searchParams.set('view', view.toLowerCase())
    history.pushState(null, '', url)
    setRoute({ view, slug })
    window.scrollTo(0, 0)
  }
  return { ...route, go }
}

function Switcher({ apps, slug, pick }: { apps: App[]; slug: string; pick: (k: string) => void }) {
  const [shown, show] = useState(false)
  const trigger = useRef<HTMLButtonElement>(null)
  const wrapper = useRef<HTMLDivElement>(null)
  const options = useRef<HTMLDivElement>(null)
  useEffect(() => {
    if (!shown) return
    options.current?.querySelector<HTMLButtonElement>('[aria-current]')?.focus({ preventScroll: true })
    const outside = (e: PointerEvent) => {
      if (!wrapper.current?.contains(e.target as Node)) show(false)
    }
    document.addEventListener('pointerdown', outside)
    return () => document.removeEventListener('pointerdown', outside)
  }, [shown])
  function close() {
    show(false)
    trigger.current?.focus()
  }
  return (
    <div
      ref={wrapper}
      className="switcher"
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) show(false)
      }}
      onKeyDown={(e) => {
        if (e.key === 'Escape') close()
        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
          e.preventDefault()
          if (!shown) {
            show(true)
            return
          }
          const items = Array.from(options.current!.querySelectorAll('button'))
          const i = items.indexOf(document.activeElement as HTMLButtonElement)
          items[(i + items.length + (e.key === 'ArrowDown' ? 1 : -1)) % items.length]?.focus()
        }
      }}
    >
      <button
        className="name"
        ref={trigger}
        aria-expanded={shown}
        aria-controls="app-picker"
        aria-label={'Switch app, current app ' + slug}
        onClick={() => show(!shown)}
      >
        {slug}
        <ChevronDown size={19} />
      </button>
      <div ref={options} id="app-picker" className="menu" hidden={!shown}>
        {apps.map((app) => (
          <button
            key={app.slug}
            aria-current={app.slug === slug ? 'true' : undefined}
            onClick={() => {
              close()
              pick(app.slug)
            }}
          >
            <Mark slug={app.slug} />
            {app.slug}
            {access(app)}
          </button>
        ))}
      </div>
    </div>
  )
}

export function Navigation({
  view,
  go,
  apps,
  active,
  user,
}: {
  view: View
  go: Navigate
  apps: App[]
  active?: App
  user?: User
}) {
  const tabs: readonly View[] = active
    ? appTabs
    : user?.admin && !user.disabled
      ? [...globalTabs, 'People']
      : globalTabs
  const drawer = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const desktop = window.matchMedia('(width > 645px)')
    const close = () => drawer.current?.close()
    desktop.addEventListener('change', close)
    window.addEventListener('popstate', close)
    return () => {
      desktop.removeEventListener('change', close)
      window.removeEventListener('popstate', close)
    }
  }, [])

  const account = local ? (
    <span className="meta">
      <ShieldCheck size={16} />
      Local · read only
    </span>
  ) : user ? (
    <div className="account">
      <Profile user={user} />
      <span className="role">
        {user.disabled ? 'Disabled' : user.admin ? 'Admin' : user.canCreate ? 'Creator' : 'Member'}
      </span>
    </div>
  ) : (
    <span className="meta">Private dashboard</span>
  )
  const navigation = (
    <nav className="wrap" aria-label={active ? 'App' : 'Perch'}>
      {tabs.map((t) => {
        const Icon = icons[t]
        return (
          <button
            key={t}
            aria-current={view === t ? 'page' : undefined}
            onClick={() => {
              drawer.current?.close()
              go(t)
            }}
          >
            <Icon size={19} aria-hidden="true" />
            {t}
          </button>
        )
      })}
    </nav>
  )
  return (
    <header>
      <div className="wrap bar">
        <div className="brand">
          <img width="42" height="42" src={logo} alt="" />
          Perchkit
        </div>
        {account}
        <button
          className="menu-toggle"
          aria-label="Open navigation"
          aria-haspopup="dialog"
          aria-controls="mobile-navigation"
          onClick={() => drawer.current?.showModal()}
        >
          <Menu size={24} />
        </button>
      </div>
      {active && (
        <div className="wrap scope">
          <div className="identity">
            <Mark slug={active.slug} />
            <div>
              <Switcher apps={apps} slug={active.slug} pick={(k) => go(view, k)} />
              {access(active)}
            </div>
          </div>
          <button className="back" onClick={() => go('Apps')}>
            <ArrowLeft size={17} />
            All apps
          </button>
        </div>
      )}
      {navigation}
      <dialog
        ref={drawer}
        id="mobile-navigation"
        className="drawer"
        aria-label="Navigation"
        onClick={(e) => {
          if (e.target === e.currentTarget) e.currentTarget.close()
        }}
      >
        <div className="drawer-content">
          <div className="wrap bar">
            <strong className="pair">
              {active && <Mark slug={active.slug} />}
              {active?.slug ?? 'Navigation'}
            </strong>
            <button
              className="menu-toggle"
              aria-label="Close navigation"
              onClick={() => drawer.current?.close()}
            >
              <X size={23} />
            </button>
          </div>
          {active && (
            <button
              className="back"
              onClick={() => {
                drawer.current?.close()
                go('Apps')
              }}
            >
              <ArrowLeft size={17} />
              All apps
            </button>
          )}
          {navigation}
          <div className="wrap drawer-account">{account}</div>
        </div>
      </dialog>
    </header>
  )
}
