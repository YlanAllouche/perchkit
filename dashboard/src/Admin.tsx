import { useRef, useState } from 'react'
import type { App, User } from './model'
import { Profile } from './format'
import { changeAccess, local, request, useRows, type Action } from './useRows'
import './people.css'

type Changed = (message: string) => void

const actions: Record<Action, [string, string]> = {
  grant: [
    'Grant creator access',
    'This user can publish new apps and act as an organizer in any app configured to include all creators.',
  ],
  'revoke-creator': [
    'Revoke creator access',
    'This stops new app creation and removes organizer access granted through the creator role. Existing ownership stays in place.',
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

interface PeopleProps {
  users: User[]
  allUsers: User[]
  apps: App[]
  viewer: User
  changed: Changed
  updated: number
}

function account(user: User) {
  return (user.login || user.displayName || 'Account') + ' · ID ' + user.id
}

// Pick a destination from verified accounts. The gateway rechecks the ID on submit.
function AccountPicker({
  app,
  allUsers,
  changed,
  updated,
}: Pick<PeopleProps, 'allUsers' | 'changed' | 'updated'> & { app?: App }) {
  const modal = useRef<HTMLDialogElement>(null)
  const [shown, show] = useState(false)
  const [id, select] = useState('')
  const [busy, sending] = useState(false)
  const [error, report] = useState('')
  const directory = useRows<User>(shown && !app ? 'v1/directory' : '', updated)
  const candidates = app
    ? allUsers.filter((u) => u.id !== app.ownerId && !u.disabled && (u.admin || u.canCreate))
    : directory.rows.filter((u) => !allUsers.some((member) => member.id === u.id))
  const target = candidates.find((u) => u.id === id)
  const action = app ? 'Transfer ownership' : 'Add member'
  const title = app ? 'Transfer ' + app.slug : 'Add from Tailscale'
  async function submit() {
    if (local || busy || !target) return
    sending(true)
    report('')
    try {
      const path = app
        ? 'transfer/' + encodeURIComponent(app.slug) + '?id=' + encodeURIComponent(id)
        : 'add-user/' + encodeURIComponent(id)
      await request('v1/' + path, { method: 'POST', headers: { 'X-Perchkit': '1' } })
      modal.current?.close()
      changed(
        app ? 'Transferred ' + app.slug + ' to ' + account(target) + '.' : 'Added ' + account(target) + '.',
      )
    } catch (err) {
      report(err instanceof Error ? err.message : 'Refresh to check the latest state.')
    } finally {
      sending(false)
    }
  }
  return (
    <>
      <button
        className={app ? 'text' : 'outline'}
        aria-label={title}
        onClick={() => {
          show(true)
          select('')
          report('')
          modal.current?.showModal()
        }}
      >
        {app ? 'Transfer' : title}
      </button>
      <dialog
        ref={modal}
        aria-label={title}
        onClose={() => show(false)}
        onCancel={(e) => {
          if (busy) e.preventDefault()
        }}
      >
        <form
          className="account-picker"
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          <h2>{title}</h2>
          <p>
            {app
              ? 'The new owner can deploy code, manage invitations and access app data through that code. The previous owner loses owner access. Admins keep access.'
              : 'Choose a person with a personal device visible to this gateway. Adding a member leaves publishing disabled until you grant creator access.'}
          </p>
          {directory.loading ? (
            <p role="status">Looking up Tailscale accounts…</p>
          ) : directory.error ? (
            <p className="warning" role="alert">
              {directory.error}
            </p>
          ) : candidates.length ? (
            <label>
              {app ? 'New owner' : 'Tailscale account'}
              <select value={id} onChange={(e) => select(e.target.value)} required disabled={busy}>
                <option value="">Choose an account</option>
                {candidates.map((u) => (
                  <option key={u.id} value={u.id}>
                    {account(u)}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <p>
              {app
                ? 'Grant creator access to another member before transferring this app.'
                : 'No other accounts are visible. Ask the person to open this dashboard from a personal Tailscale device.'}
            </p>
          )}
          {target && <strong>{account(target)}</strong>}
          {error && (
            <p className="warning" role="alert">
              {error}
            </p>
          )}
          <div className="actions">
            <button type="button" disabled={busy} onClick={() => modal.current?.close()}>
              Cancel
            </button>
            <button className="primary" type="submit" disabled={!target || busy}>
              {busy ? 'Saving…' : action}
            </button>
          </div>
        </form>
      </dialog>
    </>
  )
}

export function Permissions({ users, allUsers, apps, viewer, changed, updated }: PeopleProps) {
  if (local || !viewer.admin || viewer.disabled) return null
  const picker = { allUsers, changed, updated }
  function ownedApps(list: App[]) {
    return list.map((app) => (
      <div key={app.slug} className="owned-app">
        <a href={'?app=' + encodeURIComponent(app.slug)}>{app.slug}</a>
        <AccountPicker app={app} {...picker} />
      </div>
    ))
  }
  const unassigned = apps.filter((a) => !a.ownerId)
  return (
    <>
      <div className="people-tools">
        <span>Members can manage their own apps. Creators can also publish new ones.</span>
        <AccountPicker {...picker} />
      </div>
      {users.map((user) => {
        const name = user.login || user.displayName || user.id
        const props = { name: name + ' (ID ' + user.id + ')', target: user.id, changed }
        const owned = apps.filter((a) => a.ownerId === user.id)
        return (
          <div key={user.id} className="person">
            <div>
              <Profile user={user} />
              <small>
                {user.id === viewer.id && 'You · '}
                {user.admin ? 'Admin' : user.canCreate ? 'Creator' : 'Member'}
                {user.disabled ? ' · Disabled' : ''} · ID {user.id}
              </small>
              <div className="owned">
                <small>{owned.length ? 'Owned apps' : 'No owned apps'}</small>
                {ownedApps(owned)}
              </div>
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
      {unassigned.length > 0 && users.length === allUsers.length && (
        <section className="unassigned">
          <h2>Admin-managed apps</h2>
          <p>Only admins can manage these apps until you assign an owner.</p>
          {ownedApps(unassigned)}
        </section>
      )}
    </>
  )
}
