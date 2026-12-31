import {
  ExternalLink,
  Globe2,
  Mail,
  LockKeyhole,
  Pause,
  Users,
  CircleHelp,
  Monitor,
  Smartphone,
  Tablet,
} from 'lucide-react'
import type { ReactNode } from 'react'
import type { App, RecordEvent, User } from './model'

export const date = new Intl.DateTimeFormat(undefined, {
  month: 'short',
  day: 'numeric',
  year: 'numeric',
  hour: 'numeric',
  minute: '2-digit',
})
const day = new Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric', year: 'numeric' })
const clock = new Intl.DateTimeFormat(undefined, { hour: 'numeric', minute: '2-digit' })
export function when(seconds: number, style: 'full' | 'day' | 'time' = 'full') {
  if (!seconds) return '—'
  const format = style === 'time' ? clock : style === 'day' ? day : date
  return (
    <time dateTime={new Date(seconds * 1000).toISOString()} title={date.format(seconds * 1000)}>
      {format.format(seconds * 1000)}
    </time>
  )
}

const audiences: Record<string, string> = {
  public: 'Public',
  mixed: 'Public (mixed)',
  link: 'Invitation',
  me: 'Owner only',
  team: 'Team',
  tailnet: 'Tailnet',
  'tailnet-link': 'Tailnet + invite',
}
export const audience = (mode: string) => audiences[mode] ?? mode
const identities: Record<string, string> = {
  public: 'Anonymous',
  mixed: 'Tailscale, invitation, both or anonymous',
  link: 'Invitation',
  me: 'Tailscale account or device',
  team: 'Tailscale account or device',
  tailnet: 'Tailscale account or device',
  'tailnet-link': 'Tailscale and invitation',
}
export const identitySource = (mode: string) => identities[mode] ?? 'Unknown'

export function status(app: App) {
  if (app.paused) return 'Paused'
  if (app.expiresAt > 0 && app.expiresAt <= Date.now() / 1000) return 'Expired'
  return audience(app.access)
}
export function access(app: App) {
  const label = status(app)
  const Icon = app.paused
    ? Pause
    : app.access === 'public' || app.access === 'mixed'
      ? Globe2
      : app.access.includes('link')
        ? Mail
        : app.access === 'team'
          ? Users
          : LockKeyhole
  return (
    <span className={'access' + (label !== audience(app.access) ? ' warning' : '')}>
      <Icon size={16} />
      {label}
    </span>
  )
}
export function open(app: App, full = false) {
  if (!app.url?.startsWith('https://') || app.access.includes('link') || status(app) !== audience(app.access))
    return null
  return (
    <a
      className={full ? 'open' : 'jump'}
      href={app.url}
      rel="noreferrer"
      target="_blank"
      title={app.url}
      aria-label={'Open ' + app.slug + ' in a new tab'}
    >
      {full && 'Open app'}
      <ExternalLink size={16} />
    </a>
  )
}

export function version(v: string, number?: number) {
  return v ? <code title={v}>{number ? '#' + number : v}</code> : '—'
}

// Only use bundled art. Probing deployed sites for favicons would disclose dashboard visits.
const illustrations: Record<string, ReactNode> = {
  clock: (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
      <path d="M22 48 14 58m28-10 8 10M32 9v6" stroke="#402F51" strokeWidth="6" strokeLinecap="round" />
      <path fill="#4461A0" d="M5 25C-3 12 13-2 24 9ZM59 25C67 12 51-2 40 9Z" />
      <circle cx="32" cy="34" r="24" fill="#39487A" />
      <circle cx="32" cy="32" r="23" fill="#779EDC" />
      <circle cx="32" cy="32" r="17" fill="#FFF6ED" />
      <path
        d="M32 20v12l10 5"
        stroke="#422D51"
        strokeWidth="4.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
      />
      <circle cx="32" cy="32" r="3.5" fill="#E95A3B" />
    </svg>
  ),
  notes: (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
      <g transform="rotate(-9 32 32)">
        <rect x="11" y="7" width="39" height="52" rx="6" fill="#532941" />
        <rect x="13" y="10" width="35" height="46" rx="4" fill="#FFF6DA" />
        <rect x="10" y="5" width="40" height="48" rx="5" fill="#34776C" />
        <path d="M17 5h28q5 0 5 5v38q0 5-5 5H17Z" fill="#6DB5A2" />
        <path d="M7 14h7M7 24h7M7 34h7M7 44h7" stroke="#532941" strokeWidth="4.4" strokeLinecap="round" />
        <rect x="23" y="14" width="20" height="12" rx="2" fill="#FFF6ED" />
        <path d="M27 20h12" stroke="#34776C" strokeWidth="2.6" strokeLinecap="round" />
      </g>
      <g transform="rotate(27 46 42)">
        <rect x="41" y="19" width="10" height="32" rx="1" fill="#F5AC43" />
        <path d="M41 51h10l-5 11Z" fill="#532941" />
        <path d="M41 25v-4q0-3 3-3h4q3 0 3 3v4Z" fill="#E45847" />
        <path d="M41 26h10" stroke="#FFF6ED" strokeWidth="3" />
      </g>
    </svg>
  ),
  rsvp: (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
      <g transform="rotate(7 32 32)">
        <path d="m4 24 24-18q4-3 8 0l24 18v26q0 6-6 6H10q-6 0-6-6Z" fill="#A13E4E" />
        <rect x="11" y="13" width="42" height="35" rx="4" fill="#FFF0D6" />
        <path d="M32 36C10 24 27 15 32 24 38 15 54 24 32 36Z" fill="#D34449" />
        <path d="m4 24 28 19 28-19v27q0 5-6 5H10q-6 0-6-5Z" fill="#FA9273" />
        <path d="m5 54 23-18q4-3 8 0l23 18q-2 2-5 2H10q-3 0-5-2" fill="#E05C52" />
      </g>
    </svg>
  ),
  welcome: (
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
      <circle cx="35" cy="27" r="17" fill="#FFB43D" />
      <path
        d="m35 3 0 2M13 10l5 4M55 8l-4 5M5 24l6 1M57 22l3-1"
        fill="none"
        stroke="#D96832"
        strokeWidth="4"
        strokeLinecap="round"
      />
      <path d="M3 36Q17 18 36 39L56 51 6 51Z" fill="#76A78A" />
      <path d="M7 49Q44 24 61 33L55 55H10Q7 55 7 49Z" fill="#28675F" />
      <path d="M4 40Q35 37 58 54Q58 57 55 57H11Q7 57 6 53Z" fill="#532941" />
      <path d="M24 57Q18 50 33 48L20 44Q41 45 40 49C39 52 29 51 38 57Z" fill="#FFCF8C" />
    </svg>
  ),
}
export function Mark({ slug }: { slug: string }) {
  const image = Object.hasOwn(illustrations, slug) ? illustrations[slug] : null
  return (
    <span className={image ? 'art' : 'art initial'} aria-hidden="true">
      {image || slug.slice(0, 1).toUpperCase()}
    </span>
  )
}

export function Profile({ user }: { user: User }) {
  const name = user.displayName || user.login || String(user.id)
  // Only use images allowed by the dashboard's same-origin content policy.
  const url = user.profilePicUrl
  return (
    <span className="pair profile">
      <span className="avatar" aria-hidden="true">
        {name[0].toUpperCase()}
        {url &&
          URL.canParse(url, location.origin) &&
          new URL(url, location.origin).origin === location.origin && (
            <img
              src={url}
              alt=""
              referrerPolicy="no-referrer"
              onError={(e) => {
                e.currentTarget.hidden = true
              }}
            />
          )}
      </span>
      <span>
        <strong>{name}</strong>
        {user.login !== name && <small>{user.login}</small>}
      </span>
    </span>
  )
}

export function deviceType(e: RecordEvent) {
  if (/ipad|tablet/i.test(e.os)) return 'Tablet'
  if (/iphone|windows phone/i.test(e.os)) return 'Phone'
  if (/windows|macintosh|macos|darwin|linux|chromeos/i.test(e.os)) return 'Computer'
  return 'Unknown'
}
export function Device({ event }: { event: RecordEvent }) {
  const type = deviceType(event)
  const Icon = { Tablet, Computer: Monitor, Phone: Smartphone, Unknown: CircleHelp }[type]
  return (
    <span className="pair device">
      <Icon size={18} />
      <span>
        {type}
        <small>{[event.browser || 'Unknown browser', event.device].filter(Boolean).join(' · ')}</small>
      </span>
    </span>
  )
}
