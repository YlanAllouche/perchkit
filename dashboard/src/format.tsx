import { Archive, ExternalLink, Globe2, Link2, LockKeyhole, Zap } from 'lucide-react'
import type { App } from './model'

export const date = new Intl.DateTimeFormat(undefined, {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
  hour: 'numeric',
  minute: '2-digit',
})
export function when(seconds: number) {
  return seconds ? (
    <time dateTime={new Date(seconds * 1000).toISOString()}>{date.format(seconds * 1000)}</time>
  ) : (
    '—'
  )
}
export function access(app: App) {
  const expired = app.expiresAt > 0 && app.expiresAt <= Date.now() / 1000
  const Icon = app.access === 'public' ? Globe2 : app.access.includes('link') ? Link2 : LockKeyhole
  return (
    <span className={'badge ' + (expired ? 'bad' : app.access === 'public' ? 'sun' : 'good')}>
      <Icon size={13} />
      {expired ? 'Expired' : app.access}
    </span>
  )
}
export function open(app: App) {
  if (!app.url?.startsWith('https://') || app.access.includes('link')) return null
  return (
    <a href={app.url} rel="noreferrer" target="_blank" title={app.url} aria-label={'Open ' + app.slug}>
      <ExternalLink size={16} />
    </a>
  )
}
export function appName(app: App) {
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

export function version(v: string) {
  return v ? <code title={v}>{v}</code> : '—'
}
