# Start with a working app

Run these commands from the repository root with an unused app name. The [starter copier](../examples/create.mjs) creates a new directory containing the selected sources and the SDK files they use. You can move that directory out of the checkout.

| Start here | What you can try | What persists |
| --- | --- | --- |
| [Welcome](../examples/welcome) | Deploy one HTML page | Static release |
| [Clock](../examples/clock) | Call a TypeScript Lambda from a static page | No application records |
| [React](../examples/react) | Build with Vite and call an optional API | No application records |
| [Invite](../examples/invite) | Greet a guest by name behind an invitation | Perchkit stores the invitation |
| [RSVP](../examples/rsvp) | Hide the whole event behind an invitation | One answer per invitation in DynamoDB |
| [Birthday](../examples/birthday) | Show public details, a guest form or an organizer list on one URL | One answer per invitation in DynamoDB |
| [Blog](../examples/blog) | Let everyone read and organizers edit Markdown | Articles in DynamoDB |

Use `node examples/create.mjs` for React, Invite, Birthday and Blog. Deploy the Welcome, Clock and RSVP directories directly. A dry run inspects the package locally. Publishing requires a [configured profile](management.md) and permission to create the app.

## React with an optional Lambda

Use Node 24 or later. The starter builds static HTML and JavaScript with relative URLs. Its server code is a separate Lambda. There’s no rendering server.

```sh
node examples/create.mjs react time-check
npm --prefix time-check ci
```

Build and inspect the files before you publish.

```sh
perchkit deploy time-check --access me --dry-run
```

Reuse that build for a private deployment.

```sh
perchkit deploy time-check --access me --no-build
```

The button calls `./api/time` and displays the server time in your locale. Vite’s local preview serves only the frontend. For a static site, remove the `api` directory and replace the button. After changing the source, omit `--no-build` to regenerate the frontend.

## Welcome a guest by name

This is the smallest example with a verified invitation. No app data role is required.

```sh
node examples/create.mjs invite greeting
perchkit deploy greeting --access link
```

```sh
perchkit share greeting --display-name "Guest 1"
```

Open the link to see **Welcome, Guest 1!** Without a name the page says **Welcome!** The [handler](../examples/invite/api/index.mjs) checks the invitation and returns just the display name. Even the owner needs a valid session to open the page. A forwarded copy gives its holder the same greeting.

## Before you store data

The next three examples need an [operator](setup.md) to add the chosen app names to Terraform’s `apps_with_data`, apply the change and refresh the deployment profile before the first deploy. The default logging role cannot store records. An administrator deploys each reserved name first and can [transfer ownership](management.md#manage-publishers) afterward.

Blog and Birthday also need a `mixed` gateway.

- Enable Funnel, configure `mixedUrl` and set a persistent visitor key with `PERCHKIT_SUBJECT_KEY_FILE`. External users and direct tailnet users can open the same URL.
- The assigned app owner is an organizer on a personal Tailscale device. For apps without an assigned owner or for additional organizers, set `PERCHKIT_ORGANIZERS` in the gateway’s private configuration. Use a map of app names to Tailscale user IDs, such as `{"blog":["123"],"birthday":["123","456"]}`. Restart the affected gateway after changing these settings.
- Review [shared browser access](architecture.md#security-boundaries). For private replies, reserve a separate origin for the event. The optional `--host events` below selects an additional preconfigured Funnel node. That node can still host other apps under other paths.

## Collect birthday replies

The event details are public. Use fictional details for testing. This example assumes an administrator has configured the `events` node. Omit `--host events` to use the default Funnel hostname when sharing that origin is appropriate.

```sh
node examples/create.mjs birthday birthday
perchkit deploy birthday --access mixed --host events
```

Issue a separate link for each guest and keep it private.

```sh
perchkit share birthday --display-name "Guest 1" --expires 7d
```

Try three visits to the same deployment.

| Visit | Expected behavior |
| --- | --- |
| Base address from outside the tailnet | Anyone can read the event details. No reply form or guest list. |
| Invitation in a non-organizer browser | The link opens the app directly. The guest can answer once. Reopen the same link on a different device to see whether a reply exists. The saved answer stays private. |
| Base address from an organizer’s personal Tailscale device | The organizer sees replies and counts. **More replies** loads another page. This role takes priority even when the browser also has a guest session. |

The [birthday handler](../examples/birthday/api/index.mjs) saves the name from the verified invitation with the answer. A forwarded link uses the same slot. Issuing a new link creates a new slot, even with the same optional `--recipient` value.

If a submission times out, **Check again** reads the current state. A conditional write prevents concurrent replies from replacing each other. Expiring or revoking the link leaves the record intact.

### Hide the whole event

For an invitation-only event, try the [RSVP app](../examples/rsvp) under its own data-enabled name.

```sh
perchkit deploy examples/rsvp --access link
```

```sh
perchkit share rsvp --expires 7d
```

The [storage adapter](../examples/rsvp/api/index.ts) saves one answer per invitation in DynamoDB. A returning link holder can see the original answer. Use this design only if you’re comfortable with someone who receives a forwarded link seeing it too.

## Publish articles

```sh
node examples/create.mjs blog blog
perchkit deploy blog --access mixed
```

Open the URL directly over Tailscale as an organizer. Select **New article**, enter a title and Markdown body, choose **Preview** and publish. Use **Edit article** to revise it in place. Headings, emphasis, lists, block quotes, code and HTTP(S) links render in both views. Raw HTML stays text.

Visit the same URL outside the tailnet to read the published article. The [Lambda](../examples/blog/api/index.mjs) checks the organizer role before every write. An invitation gives no publishing rights.

The initial sample article is built into the handler. Publishing or editing writes the article source and publication date to DynamoDB under the app name and article ID. Redeploying at the same name keeps those records. Edits preserve the publication date and check the saved revision. If another organizer saved first, copy your draft before reloading their changes.

## Reuse the SDK

The [browser helpers](../sdk/client.mjs) include TypeScript declarations. In a bundled frontend such as the copied React starter, import them from `src/`. These calls assume the page is at the app root, such as `/blog/`.

```js
import { viewer, api } from '../sdk/client.mjs'

const visitor = await viewer() // Mixed apps only. Use this for display.
const page = await api('posts')
```

`api('posts', { title, body })` sends JSON with POST. Always authorize the request independently in Lambda. For example, this handler exposes a private report only to organizers. It assumes the [server module](../sdk/server.mjs) is in the project’s `sdk/` directory alongside `api/`, as in the copied Birthday starter.

```js
import { identity, json, records } from '../sdk/server.mjs'

export async function handler(event) {
  if (event.rawPath !== '/api/report') return json(404, {})
  if (event.requestContext.http.method !== 'GET') return json(405, {})
  const visitor = identity(event)
  if (!visitor?.organizer) return json(403, {})
  return json(200, await records('posts').list({ limit: 10 }))
}
```

| Helper | What it does |
| --- | --- |
| `identity(event)` | Checks the gateway authorizer context against the app and returns `null` for missing or unsupported identity context. A valid visitor can have an app-scoped `userId`, `shareId`, `recipient`, `displayName` and separate `owner`, `creator` and `organizer` flags. |
| `records('posts')` | Stores JSON values up to 64 KiB each in this app’s DynamoDB partition, without automatic expiry. Use `get(id)`, `put(id, value)` and `list({ limit, after })`. Pass a page’s `next` as `after`. |
| `form('attendance')` | Stores one response per invitation by default. Use `{ by: 'account' }` for one per verified account or `{ editable: true }` to permit replacement. Check the required identity and validate fields before `submit(visitor, fields)`. Authorize reads and reports separately. |

For a first write, `put(id, value, { createOnly: true })` returns false if the record already exists. For edits, pass the unmodified result of `get(id)` as `{ ifUnchanged: previous }`. A false result means the stored value no longer matches. Ask the editor to review the latest version.

### Authorize actions in your backend

Use `identity(event)` on each request. For example, this function lets the app owner and creators read replies, and reserves deletion for the owner. Call it in the handler before accessing records.

```js
function may(event, action) {
  const visitor = identity(event)
  if (!visitor) return false
  if (action === 'readReplies') return visitor.owner || visitor.creator
  if (action === 'deleteReply') return visitor.owner
  return false
}
```

- `owner` means the verified Tailscale account owns **this app**. A deployment without an assigned owner has no matching account.
- `creator` means the account has an explicit, enabled creator grant on this installation. A grant can change between requests. Choosing `creator` includes future creators too. Admin status alone sets neither flag.
- `organizer` retains the mixed app's existing organizer policy, including the owner and any additional accounts or creator group configured for that app.

The first two flags are available to mixed and private API handlers with a configured subject key. A personal Tailscale connection must pass the app’s access checks first. Public and invitation-only routes, anonymous visitors and tagged devices receive neither privilege. A guest link can accompany a direct account on a mixed app without changing its permissions.

The browser viewer endpoint only exposes the organizer hint. Return the actions a visitor may take if your UI needs them, and check again on the server. To use these flags in an existing starter, copy the current `sdk/server.mjs` into the project and redeploy its API.

Run the SDK tests with an in-memory DynamoDB adapter and no AWS resources.

```sh
node --test sdk/*.test.mjs
```
