# The operator dashboard

Run `perchkit dashboard` on your computer and open the full URL it prints. Press Ctrl+C to end the session. The screenshots use sample data.

![Four deployments and their audiences](images/dashboard.png)

Open an app name for releases, the arrow for activity or the external link for an eligible site. Search by name, audience or release. All six sections are available on [phones](images/phone.png).

## How sign-in works

The CLI binds to a random port on 127.0.0.1 and generates a random token for this process. The browser reads that token from the URL fragment, removes the fragment and keeps the token in session storage. Requests to the local API use the token. The server checks the host and origin, then runs a small set of read-only CLI commands with your AWS profile.

Keep this URL private. Never forward the port or share the token. A new process issues a different URL. There is no separate administrator password, remote login or invitation-based management account.

## Can a teammate monitor one app?

Today the operator role covers all apps. Selecting an app filters the display. It cannot restrict what the operator is authorized to read. Team access lets someone **visit** an app. Do not give a viewer an operator profile or the local dashboard URL.

A future per-app role should check each request on the server. Viewing status, publishing code, restoring a release and temporarily suspending an app need separate permissions. Until then a trusted operator can use the [CLI](apps.md) to update or remove an app. Removal revokes invitations. It is unsuitable as a temporary pause.

## Activity and devices

![Sample requests for a public API and private site](images/activity.png)

The dashboard shows a bounded sample of up to 200 requests. Gateway records can include a time, app, route, status, duration, grant and actor. Private traffic can identify a Tailscale device and, for user-owned devices, a login. Browser and OS families can be inferred. An anonymous browser visit cannot reliably identify a person or a physical device.

Public HTML uses optional, best-effort CloudFront Function logs in us-east-1. Records can arrive late. These records exclude raw URLs, IPs, cookies and raw user agents. An older app may require a redeploy to add the necessary object metadata. The Devices view shows the latest observation for identified devices within the sample. Audit lists changes separately. See [setup](setup.md) for retention and opt-out settings.

## Shares

![Usage and revocation status for two sample invitations](images/shares.png)

Select an app to inspect its grants, usage limits and expiry dates. The dashboard omits secret URLs. Generate a replacement and revoke a lost link with the [invitation commands](access.md).
