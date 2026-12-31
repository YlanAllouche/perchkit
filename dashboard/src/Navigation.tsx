import { useEffect, useRef, useState } from 'react'
import { ArrowLeft, ChevronDown, ShieldCheck } from 'lucide-react'
import logo from '../../favicon.svg'
import { access, Mark, Profile } from './format'
import type { App, User } from './model'
import { local } from './useRows'

const globalTabs = ['Apps', 'Activity', 'Devices', 'Audit'] as const
const appTabs = ['Overview', 'Activity', 'Releases', 'Shares', 'Devices', 'Audit'] as const
export type View = (typeof globalTabs)[number] | (typeof appTabs)[number] | 'People'
export type Navigate = (view: View, slug?: string) => void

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
  return (
    <header>
      <div className="wrap bar">
        <div className="brand">
          <img width="42" height="42" src={logo} alt="" />
          Perchkit
        </div>
        {local ? (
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
        )}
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
      <nav
        className={'wrap ' + (active || tabs.length > 4 ? 'stack' : '')}
        aria-label={active ? 'App' : 'Perch'}
      >
        {tabs.map((t) => (
          <button key={t} aria-current={view === t ? 'page' : undefined} onClick={() => go(t)}>
            {t}
          </button>
        ))}
      </nav>
    </header>
  )
}
