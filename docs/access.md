# Visitor access and invitations

Start with one question. **What should a stranger see if they get the base URL?** For a birthday party, `link` hides the entire page until a guest redeems an invitation. With `mixed`, everyone can see the event details and your handler decides who can reply or see the guest list.

[Publishing permissions](management.md) are separate. A person can visit a site or organize an event without being able to deploy code.

## Choose an audience

| `--access` | Who can open the app | What identifies the visitor |
| --- | --- | --- |
| `me` | App owner and configured private owners | Direct Tailscale connection |
| `team` | Owners plus the identities in `--allow` | Tailscale login or stable node ID |
| `tailnet` | Peers allowed to reach the private node | Direct Tailscale connection |
| `tailnet-link` | Allowed peers with a valid invitation session | Tailscale peer and invitation |
| `link` | Anyone with a valid invitation session | Invitation only |
| `mixed` | Everyone | Optional Tailscale account, invitation, both or neither |
| `public` | Everyone | Anonymous |

On a Funnel node, `public` and `link` withhold the visitor’s Tailscale identity even when the request arrives directly over the tailnet. A `mixed` app can use WhoIs on a direct connection. An internet request through Funnel cannot establish a Tailscale account. A tagged machine has a device identity and no personal account.

Use `--access` on the first deploy. Without an explicit choice or manifest setting, delegated creators default to `me` and operators normally default to `public`. Subsequent deploys keep the current audience. A conflicting manifest requires an explicit override.

To open an existing private app to a teammate, supply the teammate’s Tailscale login. Separate multiple identities with commas.

```sh
perchkit access notes --access team --allow reviewer@example.org
```

Check the returned URL when changing audiences. The app may move to a different hostname. Previously downloaded copies remain with their recipients.

## A personalized invitation

From the repository root, deploy a [greeting](../examples/invite) under an unused name. It needs no app data role.

```sh
perchkit deploy examples/invite --name garden --access link
```

Create a link for one guest and send it privately. Replace the sample display name with a greeting the guest is comfortable sharing.

```sh
perchkit share garden --display-name "Guest 1" --expires 7d
```

The app displays **Welcome, Guest 1!** Anyone with a forwarded copy can see the same greeting. The guest can use the original link on another device while it remains valid. Both visits carry the same invitation ID (`shareId`).

| Optional field | Where it goes |
| --- | --- |
| `--display-name` | The backend can display this to the link holder. The dashboard can also use it as the guest name. |
| `--label` | A private management label. The gateway leaves it out of the visitor identity. |
| `--recipient` | An opaque reference for your app to match against an existing record. Two links for the same recipient still have different invitation IDs. |

Find the grant ID to revoke a lost link. Listing invitations doesn’t recover the original secret.

```sh
perchkit shares garden
```

```sh
perchkit revoke garden --id GRANT_ID
```

Revocation invalidates existing sessions on the next check. A replacement link gets a new ID and may create a new reply slot. You can also [manage invitations in the dashboard](dashboard.md#shares).

## Short links

A link looks like `/garden/i#<secret>`. Reserve `i` at the app root. The 22-character random secret lives in the URL fragment, which the browser omits from the initial request. The gateway page clears the fragment from the address bar. When the tab becomes visible, it sends the secret to the gateway in a POST request.

By default, the guest goes straight to the app. If you set a session limit such as `--max-uses 1`, the gateway waits for the guest to select **Open invitation** before spending a use.

The gateway creates a session with a `Secure`, `HttpOnly`, `SameSite=Strict` cookie scoped to the app path. It checks the session and grant on protected requests. The grant ID appears in management records and the app’s trusted context. Keep the full link out of logs, screenshots and public messages.

## What expires?

| Item | Default | What changes it |
| --- | --- | --- |
| App access | No deadline | `perchkit expire garden --expires 24h` blocks visits to the entire app after one day. Use `--expires never` to clear a deadline. Public static files served directly through CloudFront don’t support expiry. |
| Invitation | No deadline and unlimited sessions in the CLI and dashboard | `share --expires 7d` sets a deadline for that link. `--max-uses 1` allows one successful redemption. The optional server-side invitation helper defaults to seven days. |
| Browser session | Up to 12 hours | Earlier app or invitation expiry and revocation still apply. A valid link with uses remaining can start another session. |
| Saved answers | Retained | Your app controls whether answers can change or be deleted. Ending access doesn’t erase them. |

A plain link preview (GET or HEAD) uses no sessions. A scanner that runs JavaScript in a visible page with the full link can start an unlimited invitation’s session. Reloading the app with a valid cookie uses no additional sessions. **One redemption and one reply are different rules.** For an event, leave sessions unlimited so a guest can come back on another device, then enforce one answer per invitation in the backend.

## What your app owns

Perchkit supplies the visitor identity. A mixed or private API can [check ownership and creator grants independently](examples.md#authorize-actions-in-your-backend) without changing node settings for each app. Your Lambda chooses how to use it. For example, the [birthday app](../examples/birthday/api/index.mjs) checks the organizer role first, then the invitation, then falls back to a public view. The organizer can read replies. A guest can submit once. Everyone else can see the event details.

If a request times out after saving, **Check again** reads the current result. A conditional DynamoDB write prevents two submissions from overwriting each other. The [RSVP app](../examples/rsvp/api/index.ts) lets the link holder read the saved answer. The birthday app reveals only whether someone answered. Choose that behavior with forwarded links in mind.

For server-side issuance, the [invitation helper](../internal/store/invitations.mjs) needs a data-enabled Lambda. Check who may create and revoke invitations, and set the destination URL in trusted configuration. See [the SDK examples](examples.md#reuse-the-sdk) for app-side authorization and storage.

## Storage on a shared hostname

An app’s Lambda role limits its direct DynamoDB access. In the browser, scripts on `/blog/` can call `/birthday/api/attendance` on the same origin as the visitor. An organizer visiting a vulnerable blog could expose the guest list.

The CLI and app overview warn when a data-enabled app uses a shared path. This warning leaves the deployment and audience unchanged. A connected dry run stays offline and cannot inspect the gateway’s configured roles.

For sensitive data, have an administrator reserve a separate hostname. With `--host events`, a preconfigured Funnel node serves `/birthday/` and can also serve other apps by path. A dedicated private node can mount one app at `/`. The CLI selects an existing node. The operator provisions it. See [security boundaries](architecture.md#security-boundaries) and [operator setup](setup.md).
