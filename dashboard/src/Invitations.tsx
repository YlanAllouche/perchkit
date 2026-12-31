import { useEffect, useRef, useState, type FormEvent } from 'react'
import { ChevronDown, Copy, Plus } from 'lucide-react'
import type { App, Grant, RecordEvent } from './model'
import { when } from './format'
import { matches, shareStatus } from './records'
import { local, request } from './useRows'
import './invitations.css'

type Editor = { operation: 'share'; grant?: Grant } | { operation: 'revoke'; grant: Grant }
type Changed = (message: string) => void

function name(grant: Grant) {
  return grant.label || grant.displayName || grant.recipient || 'Invitation ' + grant.id.slice(0, 6)
}

function InvitationDialog({
  app,
  editor,
  close,
}: {
  app: App
  editor: Editor
  close: (message?: string) => void
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [link, setLink] = useState('')
  const [copied, setCopied] = useState(false)
  const { operation, grant } = editor
  const [limits, setLimits] = useState({ expires: '', sessions: String(grant?.maxUses || '') })
  useEffect(() => {
    dialog.current?.showModal()
  }, [])

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || local || link) return
    setError('')
    const options = new URLSearchParams()
    if (operation === 'revoke') {
      options.set('id', grant.id)
    } else {
      new FormData(event.currentTarget).forEach((value, key) => {
        if (typeof value === 'string' && value.trim()) options.set(key, value.trim())
      })
      const displayName = options.get('display-name') || ''
      if ([...displayName].length > 80 || /\p{Cc}/u.test(displayName)) {
        setError('Use up to 80 characters without control characters for the guest name.')
        return
      }
    }
    setBusy(true)
    try {
      const response = await request('v1/' + operation + '/' + encodeURIComponent(app.slug) + '?' + options, {
        method: 'POST',
        headers: { 'X-Perchkit': '1' },
      })
      if (operation === 'revoke') {
        close('Invitation revoked for ' + name(grant) + '.')
        return
      }
      const result = await response.json()
      if (
        typeof result.url !== 'string' ||
        !(result.url.startsWith(app.url + 'i#') || result.url.startsWith(app.url + '_open#invite='))
      ) throw Error()
      setLink(result.url)
    } catch {
      setError('Could not confirm the change. Close and refresh Shares before trying again.')
    } finally {
      setBusy(false)
    }
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(link)
      setCopied(true)
      setError('')
    } catch {
      input.current?.select()
      setError('Copy the selected link manually.')
    }
  }

  function dismiss() {
    if (!busy) close(link ? 'Invitation created.' : undefined)
  }

  return (
    <dialog
      ref={dialog}
      className="invite-dialog"
      aria-labelledby="invite-title"
      onCancel={(e) => {
        e.preventDefault()
        dismiss()
      }}
    >
      <form onSubmit={submit} autoComplete="off">
        <h2 id="invite-title">
          {link ? 'Invitation ready' : operation === 'revoke' ? 'Revoke invitation?' : 'Create invitation'}
        </h2>
        {link ? (
          <>
            <p>Copy this private link now. It disappears when you close this window.</p>
            <input
              ref={input}
              aria-label="Invitation link"
              value={link}
              readOnly
              onFocus={(e) => e.target.select()}
            />
          </>
        ) : operation === 'revoke' ? (
          <p>
            The link for <strong>{name(grant)}</strong> and its current sessions will stop working. Saved
            answers stay in the app.
          </p>
        ) : (
          <>
            {grant && <p>This creates a new invitation ID. Apps may allow another reply.</p>}
            <label>
              Guest name (optional)
              <input name="display-name" placeholder="Sam" defaultValue={grant?.displayName} />
              <small>The app can show this name to anyone with the link.</small>
            </label>
            <details
              className="invite-options"
              open={Boolean(grant?.label || grant?.recipient || grant?.maxUses)}
              onInvalid={(event) => { event.currentTarget.open = true }}
            >
              <summary>
                More options
                <ChevronDown size={16} className="chev" />
              </summary>
              <div className="invite-fields">
                <label>
                  Private label
                  <input name="label" placeholder="Guest 1" defaultValue={grant?.label} maxLength={200} />
                  <small>Shown in management only. Leave blank to use the guest name here.</small>
                </label>
                <label>
                  Recipient ID
                  <input
                    name="recipient"
                    placeholder="guest-001"
                    defaultValue={grant?.recipient}
                    maxLength={200}
                  />
                  <small>Only needed to match a record in your app.</small>
                </label>
                <div className="invite-limits">
                  <label>
                    Link expires
                    <select
                      name="expires"
                      value={limits.expires}
                      onChange={(e) => setLimits({ ...limits, expires: e.target.value })}
                    >
                      <option value="">No expiry</option>
                      <option value="1d">In 1 day</option>
                      <option value="7d">In 7 days</option>
                      <option value="30d">In 30 days</option>
                      <option value="90d">In 90 days</option>
                    </select>
                  </label>
                  <label>
                    Session limit
                    <input
                      type="number"
                      inputMode="numeric"
                      name="max-uses"
                      min={1}
                      max={Number.MAX_SAFE_INTEGER}
                      placeholder="Unlimited"
                      value={limits.sessions}
                      onChange={(e) => setLimits({ ...limits, sessions: e.target.value })}
                    />
                  </label>
                </div>
                <small>Sessions last up to 12 hours. The app sets its own reply limit.</small>
              </div>
            </details>
            <small className="invite-defaults">
              {limits.expires ? 'Expires in ' + limits.expires : 'No expiry'} ·{' '}
              {limits.sessions
                ? limits.sessions + (limits.sessions === '1' ? ' session' : ' sessions')
                : 'Unlimited sessions'}
            </small>
          </>
        )}
        {error && (
          <p role="alert" className="warning">
            {error}
          </p>
        )}
        <div className="actions">
          <button type="button" onClick={dismiss} disabled={busy}>
            {link ? 'Done' : 'Cancel'}
          </button>
          {link ? (
            <button key="copy" type="button" className="primary" onClick={copyLink}>
              <Copy size={16} />
              {copied ? 'Copied' : 'Copy link'}
            </button>
          ) : (
            <button key="submit" className="primary" disabled={busy}>
              {busy ? 'Saving…' : operation === 'revoke' ? 'Revoke invitation' : 'Create invitation'}
            </button>
          )}
        </div>
      </form>
    </dialog>
  )
}

export function Invitations({
  app,
  grants,
  events,
  query,
  filter,
  admin,
  changed,
}: {
  app: App
  grants: Grant[]
  events: RecordEvent[]
  query: string
  filter: string
  admin: boolean
  changed: Changed
}) {
  const [editor, edit] = useState<Editor>()
  const writable = !local && (!app.suspended || admin)
  const supported = ['link', 'mixed', 'tailnet-link'].includes(app.access)
  const active = !app.paused && (!app.expiresAt || app.expiresAt > Date.now() / 1000)
  const canCreate = writable && supported && active
  const rows = grants
    .filter(
      (g) =>
        matches(query, g.label, g.displayName, g.id, g.recipient) && (!filter || shareStatus(g) === filter),
    )
    .sort((a, b) => b.createdAt - a.createdAt)
  const activity = new Map<string, RecordEvent[]>()
  for (const event of events) {
    if (!event.shareId || event.slug !== app.slug) continue
    if (!activity.has(event.shareId)) activity.set(event.shareId, [])
    activity.get(event.shareId)!.push(event)
  }

  return (
    <>
      <div className="invite-bar">
        <small>
          {local
            ? 'This local dashboard is read-only.'
            : !supported
              ? 'Set the audience to Invitation, Tailnet + invite or Mixed to issue links.'
              : !active
                ? 'Make the app available to create invitations.'
                : 'Links are visible only when created. Select an invitation to see recent activity.'}
        </small>
        {canCreate && (
          <button className="primary" onClick={() => edit({ operation: 'share' })}>
            <Plus size={16} />
            Create invitation
          </button>
        )}
      </div>
      {!rows.length ? (
        <p className="empty">{grants.length ? 'No matching invitations.' : 'No invitations for this app.'}</p>
      ) : (
        <div className="invite-row labels">
          <span>Invitation</span>
          <span>Sessions</span>
          <span>Last seen</span>
          <span>Status</span>
        </div>
      )}
      {rows.map((grant) => {
        const recent = activity.get(grant.id) ?? []
        const status = shareStatus(grant)
        return (
          <details key={grant.id} className="invite" name="invitation">
            <summary className="invite-row">
              <span>
                <strong>{name(grant)}</strong>
                {grant.recipient && (grant.label || grant.displayName) && <small>{grant.recipient}</small>}
              </span>
              <span>
                {grant.uses}
                {grant.maxUses > 0 && ' / ' + grant.maxUses}
                <small>
                  {grant.expiresAt ? 'Expires ' : 'No expiry'}
                  {grant.expiresAt > 0 && when(grant.expiresAt, 'day')}
                </small>
              </span>
              <span>{recent.length ? when(recent[0].at) : '—'}</span>
              <span className={status === 'Active' ? 'good' : ''}>{status}</span>
              <ChevronDown size={17} className="chev" />
            </summary>
            <dl className="details">
              <div>
                <dt>Created</dt>
                <dd>{when(grant.createdAt)}</dd>
              </div>
              <div>
                <dt>Guest name</dt>
                <dd>{grant.displayName || '—'}</dd>
              </div>
              <div>
                <dt>Invitation ID</dt>
                <dd>{grant.id}</dd>
              </div>
              <div>
                <dt>Expires</dt>
                <dd>{grant.expiresAt ? when(grant.expiresAt) : 'Never'}</dd>
              </div>
              <div>
                <dt>Sessions started</dt>
                <dd>
                  {grant.uses} / {grant.maxUses || 'Unlimited'}
                </dd>
              </div>
              <div>
                <dt>Recent API calls</dt>
                <dd>{recent.filter((e) => e.kind === 'api').length}</dd>
              </div>
            </dl>
            <div className="invite-log">
              <div className="between">
                <h2>Recent activity</h2>
                {writable && !grant.revoked && status !== 'Expired' && (
                  <button className="outline" onClick={() => edit({ operation: 'revoke', grant })}>
                    Revoke
                  </button>
                )}
                {canCreate && (grant.revoked || status === 'Expired') && (
                  <button className="outline" onClick={() => edit({ operation: 'share', grant })}>
                    Create replacement
                  </button>
                )}
              </div>
              <small>
                {recent.length
                  ? 'Last seen and API counts use the current activity sample.'
                  : 'No matching requests in the current activity sample.'}
              </small>
              {recent.map((e) => (
                <div key={e.id} className="invite-request">
                  {when(e.at)}
                  <span>
                    {e.kind === 'redeemed' ? 'Session started' : e.method + ' ' + (e.route || e.kind)}
                  </span>
                  <span className={e.status >= 400 ? 'warning' : ''}>{e.status}</span>
                </div>
              ))}
            </div>
          </details>
        )
      })}
      {editor && (
        <InvitationDialog
          app={app}
          editor={editor}
          close={(message) => {
            edit(undefined)
            if (message) changed(message)
          }}
        />
      )}
    </>
  )
}
