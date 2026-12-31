# Dashboard

For the hosted dashboard, open the private management address from a personal Tailscale device. The [management API](management.md) checks your account and app ownership on every request. The People tab lets an administrator add visible Tailscale members, grant creation rights, disable accounts or transfer ownership. A visitor invitation or organizer role alone grants no management access.

For a read-only view on your computer, run `perchkit dashboard` and open the full URL it prints. Press Ctrl+C to end the local session.

Select an app for its overview, activity, releases, shares, devices and audit history. Switching apps keeps the current view. An owner can pause and resume an app through the hosted dashboard. Only administrators can lift an administrator suspension. Pausing keeps existing invitations. Removing an app revokes them.

The overview separates the app address, audience and identity source. A mixed app lets everyone visit. Its backend can receive a Tailscale account, a redeemed invitation, both or neither. For invitation-only apps, use **Shares** to create a guest link. The address alone cannot start a guest session.

## Local sign-in

The CLI binds to a random port on 127.0.0.1 and generates a random token for this process. The browser reads that token from the URL fragment, removes the fragment and keeps the token in session storage. Requests to the local API use the token. The server checks the host and origin, then runs a small set of read-only CLI commands with your active profile.

Keep this URL private. Never forward the port or share the token. A new process issues a different URL.

## Activity and devices

The dashboard shows a bounded sample of up to 200 requests. Gateway records can include a time, app, route, status, duration, grant and actor. Private traffic can identify a Tailscale device and, for user-owned devices, a login. Browser and OS families can be inferred. An anonymous browser visit cannot reliably identify a person or a physical device.

Public HTML on CloudFront uses optional, best-effort CloudFront Function logs in us-east-1. Records can arrive late. These records exclude raw URLs, IPs, cookies and raw user agents. An older app may require a redeploy to add the necessary object metadata. The Devices view shows the latest observation for identified devices within the sample. Audit lists changes separately. See [setup](setup.md) for retention and opt-out settings.

## Shares

On an invitation-enabled app, open **Shares → Create invitation**. Enter a guest name once or leave it blank. The dashboard uses this name too. **More options** lets you override the dashboard label privately, attach an existing recipient ID, or limit expiry and sessions. New invitations default to no expiry and unlimited sessions. Copy the secret link before closing the dialog. To replace a lost link, revoke it and create a replacement. A replacement gets a new ID.

Expand an invitation to see its session count, expiry and recent API calls. Last seen and call counts use the activity sample. Sessions and replies are counted separately. See [invitation rules](access.md).

## Releases

Releases are numbered per app. Hover over a number to see the full identifier. Use `perchkit rollback notes --version 2` to restore release #2. Full identifiers still work. Rollback keeps the audience and app data, and subsequent publishes continue the sequence.
