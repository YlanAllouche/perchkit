# Dashboard

Open your private management address, such as `https://admin.example.ts.net/`, on a personal Tailscale device. The hosted dashboard and CLI use the same [management API](management.md). Each request is checked against your Tailscale account and app ownership. An invitation, an organizer role or a tagged machine alone can’t sign you in.

Start in **Apps**. Owners see apps they manage. Administrators see every app, including deployments without an assigned owner. If an app is missing, confirm the active profile and account in your connected CLI.

```sh
perchkit whoami --json
perchkit list --json
```

## Find the right address

Select an app and look at **Overview**.

| Field | What to check |
| --- | --- |
| **Address** | The base URL of the current deployment. For an invitation-only app, send a link from **Shares** instead. |
| **Audience** | Who can open that URL. A mixed app’s page is public even when it has an organizer view. |
| **Identity source** | What the app can use to distinguish visitors. A mixed app can receive a Tailscale account, a redeemed invitation, both or neither. |

A warning on a data-enabled app points out that another app sharing its hostname could use the visitor’s browser to call its API. [Review which apps can share an origin](architecture.md#security-boundaries) before collecting real responses.

An owner can pause an app and resume it later. Pausing blocks visits while keeping releases, invitations and data. An administrator’s suspension also blocks owner changes. Only an administrator can lift it. Removing an app through the CLI revokes its invitations and retires the name.

## Shares

For `link`, `tailnet-link` or `mixed` apps, open **Shares → Create invitation**.

1. Optionally enter a guest name. The dashboard uses it to identify the invitation. The app can show it to anyone who has the link.
2. Use **More options** for a private label, an existing recipient ID, an expiry or a session limit. The defaults are no expiry and unlimited sessions.
3. Copy the secret link before closing the dialog. Send it privately. If lost, revoke the invitation and create another one. The replacement has a new ID.

Expand an invitation to inspect its session count, expiry and recent API calls. Last seen and call counts come from the activity sample. An invitation with two sessions could be one guest using two devices. Even a successful API call doesn’t tell you how they answered. For attendance, open the [birthday app’s organizer view](examples.md#collect-birthday-replies).

See [what expires](access.md#what-expires) for the difference between an invitation, a session and a saved reply.

## Activity and devices

**Activity** shows a sample of up to 200 recent requests. Use the global view across your apps or select a single app. Gateway records can include time, route, status, duration, invitation ID and actor. **Audit** separately tracks management changes such as deployments and revocations.

App artwork currently comes from bundled marks or initials. The dashboard does not infer a visitor’s location from a request.

**Devices** shows the latest observation for identified devices within that sample. Direct Tailscale requests can identify a device and, on personal devices, a login when the audience permits. Browser and operating system families may be inferred. Anonymous traffic can’t reliably identify a person or physical device.

With optional CloudFront delivery, public HTML observations come from best-effort CloudFront Function logs in `us-east-1`. Visits can arrive late or be missing. These records exclude raw URLs, IP addresses, cookies and raw user agents.

Request records are scheduled for expiry after 30 days and audit events after 365 days using DynamoDB TTL. App data has its own lifecycle. See [operator setup](setup.md) for logging controls.

## Releases

Release numbers are local to each app. Hover over a number to see its full identifier. The audience shown here is the one at deployment time. Check **Overview** for the current audience.

Inspect retained releases before restoring an earlier one.

```sh
perchkit releases notes
```

To restore release #2 of `notes`, run the following with an authorized profile.

```sh
perchkit rollback notes --version 2
```

Rollback selects older files and code while preserving today’s access rules and app records. Check compatibility with the saved data first. The next deploy continues the numbering sequence.

## People

Administrators use **People → Add from Tailscale** to register a member with a personal device visible to the gateway. Adding someone leaves publishing disabled until an administrator grants creator access.

- **Grant creator access** allows new apps. It also grants in-app organizer privileges in [mixed apps configured for creators](setup.md#let-creators-organize-one-mixed-app). Review the shared-origin acknowledgement with the publisher first.
- **Revoke creator access** stops new apps. Existing ownership remains.
- **Disable** blocks management, including existing apps. Published content stays online. **Enable** restores any permissions still assigned.
- **Transfer** gives an enabled creator or administrator control of an app. The new owner can deploy code that accesses the app’s records.

For API routes, CLI equivalents and permission details, see [manage publishers](management.md#manage-publishers).

## Local sign-in

To inspect the active CLI profile in a read-only dashboard, run the following locally.

```sh
perchkit dashboard
```

Open the full printed URL. The server listens on a random port on `127.0.0.1` and issues a token for that process. The browser removes the token from the URL fragment and keeps it in session storage. The server checks the token, host and origin before running read-only CLI commands.

Never forward the port or share the URL. Press Ctrl+C to stop the local dashboard. Closing it leaves the hosted gateway and published apps running.
