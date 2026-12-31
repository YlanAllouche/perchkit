import { useRef, useState } from 'react'
import type { App, User } from './model'
import { Profile } from './format'
import { changeAccess, local, type Action } from './useRows'

type Changed = (message: string) => void

const actions: Record<Action, [string, string]> = {
  grant: ['Grant creator access', 'This user will be able to create and publish new apps.'],
  'revoke-creator': [
    'Revoke creator access',
    'This stops new app creation. The user can still manage apps they already own.',
  ],
  'disable-user': [
    'Disable user',
    'This blocks management access to existing apps as well as new app creation. Published apps stay online.',
  ],
  'enable-user': [
    'Enable user',
    'This restores management access, including any creator permission still assigned.',
  ],
  pause: ['Pause app', 'Visitors will lose access. Existing invitations are kept.'],
  resume: ['Resume app', 'The app will use its configured audience and expiry again.'],
}

function Confirm({
  action,
  target,
  name,
  changed,
  adminPause = false,
}: {
  action: Action
  target: string
  name: string
  changed: Changed
  adminPause?: boolean
}) {
  const modal = useRef<HTMLDialogElement>(null)
  const [trusted, trust] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [label, detail] = actions[action]
  async function submit() {
    if (busy || local) return
    setBusy(true)
    setError('')
    try {
      await changeAccess(action, target, trusted)
      modal.current?.close()
      changed('Saved changes for ' + name + '.')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unable to save changes. Refresh and try again.')
    } finally {
      setBusy(false)
    }
  }
  return (
    <>
      <button
        className="outline"
        onClick={() => {
          trust(false)
          setError('')
          modal.current?.showModal()
        }}
      >
        {label}
      </button>
      <dialog
        ref={modal}
        aria-label={label + ' for ' + name}
        onCancel={(e) => {
          if (busy) e.preventDefault()
        }}
      >
        <form
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          <h2>{label}?</h2>
          <strong>{name}</strong>
          <p>
            {detail}
            {adminPause && ' Only an admin can lift this suspension.'}
          </p>
          {action === 'grant' && (
            <label className="ack">
              <input
                type="checkbox"
                checked={trusted}
                disabled={busy}
                required
                onChange={(e) => trust(e.target.checked)}
              />
              I confirm that all publishers sharing a hostname, including this user, trust each other. Their
              apps share a browser origin.
            </label>
          )}
          {error && (
            <p className="warning" role="alert">
              {error}
            </p>
          )}
          <div className="actions">
            <button type="button" disabled={busy} onClick={() => modal.current?.close()}>
              Cancel
            </button>
            <button className="primary" type="submit" disabled={busy || (action === 'grant' && !trusted)}>
              {busy ? 'Saving…' : label}
            </button>
          </div>
        </form>
      </dialog>
    </>
  )
}

export function AppControls({ app, user, changed }: { app: App; user?: User; changed: Changed }) {
  if (local || !user || user.disabled || (!user.admin && user.id !== app.ownerId)) return null
  if (app.suspended && !user.admin)
    return <p className="warning">An admin paused this app. Only an admin can resume it.</p>
  return (
    <Confirm
      action={app.paused ? 'resume' : 'pause'}
      target={app.slug}
      name={app.slug}
      changed={changed}
      adminPause={!app.paused && user.admin}
    />
  )
}

export function Permissions({ users, viewer, changed }: { users: User[]; viewer: User; changed: Changed }) {
  if (local || !viewer.admin || viewer.disabled) return null
  return (
    <>
      {users.map((user) => {
        const name = user.login || user.displayName || user.id
        const props = { name: name + ' (ID ' + user.id + ')', target: user.id, changed }
        return (
          <div key={user.id} className="person">
            <div>
              <Profile user={user} />
              <small>
                ID {user.id} · {user.admin ? 'Admin' : user.canCreate ? 'Creator' : 'Member'}
                {user.disabled ? ' · Disabled' : ''}
              </small>
            </div>
            {!user.admin && user.id !== viewer.id && (
              <div className="actions">
                {(!user.disabled || user.canCreate) && (
                  <Confirm action={user.canCreate ? 'revoke-creator' : 'grant'} {...props} />
                )}
                <Confirm action={user.disabled ? 'enable-user' : 'disable-user'} {...props} />
              </div>
            )}
          </div>
        )
      })}
    </>
  )
}
