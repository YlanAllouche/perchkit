# Start with a working app

Choose a starter from the repository root. Use a new directory and unused app name for each project. The copier includes only the starter sources and the SDK files it needs. You can move the result out of the checkout.

| Starter | Frontend | Backend | Audience |
| --- | --- | --- | --- |
| [React](../examples/react) | Vite and TypeScript | Optional clock Lambda | Public by default |
| [Invite](../examples/invite) | Personal greeting | Reads the invitation name, no database needed by the app | Invitation holders |
| [Blog](../examples/blog) | Markdown editor and preview | Articles in DynamoDB | Everyone reads, organizers write |
| [Birthday](../examples/birthday) | Invitation with three views | One reply per invitation in DynamoDB | Public landing page, invited guests, organizer list |

There are also directly deployable examples for a [static page](../examples/welcome), a [clock](../examples/clock) and an [invitation-only RSVP](../examples/rsvp). The RSVP example requires a valid invitation to view the site. The birthday example lets anyone see the event details. Use fictional details when testing.

## React with an optional Lambda

Use Node 24 or later. The starter builds a static site with relative paths and bundles an API separately. No rendering server runs.

```sh
node examples/create.mjs react time-check
npm --prefix time-check ci
perchkit deploy time-check --dry-run
```

Review the listed files, then publish with a configured Perchkit profile.

```sh
perchkit deploy time-check --no-build
```

The button calls `./api/time` and displays the server time in your locale. Vite's local preview serves only the frontend. Delete the `api` directory and replace the button with your own content for a purely static site.

## Welcome a guest by name

```sh
node examples/create.mjs invite invite
perchkit deploy invite --dry-run
perchkit deploy invite
perchkit share invite --display-name Alex
```

Open the secret link and confirm the invitation to see “Welcome, Alex!” This app requires an invitation even for the owner. The [handler](../examples/invite/api/index.mjs) checks the grant and returns only the name. Without a display name the page says “Welcome!” Anyone with the link can see the greeting. The link identifies an invitation, so a forwarded copy gives the same greeting.

## Set up the two mixed apps

The blog and birthday examples need a gateway and CLI that support `mixed` access. Each uses one URL for both direct Tailscale visitors and external guests via Funnel. Only co-host applications from mutually trusted publishers on that origin.

1. Have the operator enable Funnel, set a persistent visitor key and configure the deployment profile's `mixedUrl` as the gateway's HTTPS node origin. See [operator setup](setup.md).
2. Before the first deployment, include your chosen app names in Terraform's `apps_with_data`, apply the change and refresh the deployment profile. For these commands the names are `blog` and `birthday`. The default log-only Lambda role cannot store data.
3. The app owner can organize the app from a personal Tailscale device. To assign additional organizers, set the gateway's `PERCHKIT_ORGANIZERS` to a JSON map like `{"blog":["123"],"birthday":["123","456"]}` with real Tailscale user IDs in your private configuration. Restart the gateway after changing its settings.

### Publish articles

```sh
node examples/create.mjs blog blog
perchkit deploy blog --dry-run
perchkit deploy blog
```

Open the URL over Tailscale as an organizer. Select **New article**, enter a title and Markdown body, then **Preview** and publish. Choose **Edit article** to revise a post in place. Headings, emphasis, lists, block quotes, code and HTTP(S) links render in both views. Raw HTML stays text.

The Lambda stores the source and publication date in DynamoDB under the app name and article ID. These records survive new deployments at the same app name. Editing keeps the publication date and checks the saved revision. If someone else saved first, copy your draft before reloading to see their changes.

Visit the same URL from outside the tailnet to read published articles. The Lambda checks the organizer role on every write. An invitation grants no publishing permissions.

### Collect birthday replies

```sh
node examples/create.mjs birthday birthday
perchkit deploy birthday --dry-run
perchkit deploy birthday
perchkit share birthday --display-name Alex --expires 7d
```

After redemption, the birthday API reads `identity(event).displayName` from the verified grant. The guest page uses text content to show “Welcome, Alex!” and falls back to a generic heading when no name was set. Organizers see the guest list instead.

The printed invitation URL is secret. Issue a separate link for each guest. The birthday app saves the invitation name with each new reply for the organizer list. Use `--recipient` only if you need to associate an invitation with an existing record. Older replies without a name still show their recipient reference if present. Open a test link in a non-organizer browser and reply. Reopen the same link on another device to see confirmation. The gateway identifies the link holder by grant. Forwarding a link lets another person use the same slot. A new link creates a new slot, even for the same recipient.

An organizer sees replies and counts, with a **More replies** button for additional pages. The guest sees only whether an answer exists. The browser's **Check again** button reads the result after a network failure. The Lambda uses a conditional write so two racing requests cannot both save. Revoking a link or letting it expire leaves the saved record intact.

## Reuse the SDK

The [browser module](../sdk/client.mjs) includes TypeScript declarations. Import the file directly from your frontend. Paths assume the page is at the app root, such as `/blog/`.

```js
import { viewer, api } from '../sdk/client.mjs'

const visitor = await viewer() // Mixed apps only. For choosing which controls to show.
const page = await api('posts')
```

Calling `api('posts', { title, body })` sends JSON with POST. The [server module](../sdk/server.mjs) is for app Lambdas. Read the verified authorizer context and check permissions before reading protected data or making changes.

```js
import { identity, json, records } from '../sdk/server.mjs'

export async function handler(event) {
  const visitor = identity(event)
  if (!visitor?.organizer) return json(403, {})
  if (event.requestContext.http.method !== 'GET') return json(405, {})
  return json(200, await records('posts').list({ limit: 10 }))
}
```

- `identity(event)` returns null for a missing, mismatched or unsupported authorizer. A valid result includes `userId`, `shareId`, `recipient`, `displayName` and `organizer`. Use the app-scoped user ID for account-specific records. Keep these identifiers server-side.
- `records(name)` stores JSON under the current app's partition. Use `get(id)`, `put(id, value)` and `list({ limit, after })`. Pass the previous page's `next` as `after`. A conditional `put(id, value, { createOnly: true })` returns false if the record already exists. For edits, `put(id, value, { ifUnchanged: previous })` returns false if the stored value has changed since `previous` was read with `get(id)`. Leave that previous object unmodified. Values are limited to 64 KiB each. Records have no automatic expiry.
- `form(name, { by: 'invitation', editable: false })` stores one response per grant. Choose `by: 'account'` for one per verified Tailscale account. Use `editable: true` for replacement on resubmission. Check for the required identity first. The application validates fields and decides who may read previous answers or list results. See [birthday's handler](../examples/birthday/api/index.mjs) for a complete example.

Run `node --test sdk/*.test.mjs` to exercise the handlers locally with an in-memory DynamoDB adapter. These tests do not provision AWS resources.
