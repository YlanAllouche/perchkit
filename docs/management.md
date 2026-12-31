# Manage apps over Tailscale

One private gateway can serve the dashboard, CLI and agents. Creators use a personal Tailscale device and a Perchkit binary with `connect` support. AWS credentials stay on the gateway. This workflow requires the private management listener in addition to the visitor gateway.

## Connect as a creator

Get the private management hostname from your operator. Use the dedicated private Tailscale node, for example `admin.example.ts.net`. Use the same origin in a browser to see the hosted dashboard.

```sh
perchkit connect admin.example.ts.net
perchkit whoami --json
```

Connecting registers your Tailscale profile. Ask the administrator to grant creation access after your first visit. Connecting again from another personal device on the same account gives you the same ownership. A tagged device, an app invitation and a role inside a hosted app give no management access.

The CLI keeps the gateway URL in its profile. To keep your direct AWS operator profile available for recovery, select a different file **before** connecting.

```sh
export PERCHKIT_CONFIG="$HOME/.config/perchkit/creator.json"
perchkit connect admin.example.ts.net
```

Once authorized, try a fresh app name.

```sh
printf '<h1>Notes</h1>' > notes.html
perchkit deploy notes.html --dry-run
perchkit deploy notes.html
perchkit status notes
```

New delegated apps default to `me` on the shared private host. The owner may explicitly select another audience, including `--access public`. Direct AWS operators and gateway admins keep the operator profile default, normally public. Updates and rollbacks preserve the current audience unless you change it. Use the current CLI for direct recovery so it preserves ownership and suspension fields.

```sh
perchkit access notes --access link
perchkit share notes --expires 7d
perchkit pause notes
perchkit resume notes
```

Pause withdraws public files and blocks serving, keeping invitations and application data intact. Only an administrator can lift an administrator suspension. Removal revokes invitations and retires the name. Retained releases prevent another creator from claiming the name. Visibility changes cannot recall copies already downloaded.

## Manage publishers

Open **People → Add from Tailscale** to register a member before their first visit. The directory uses personal devices visible to the gateway. A person with several devices appears once. Tagged machines and people without a visible personal device are omitted. Adding a member grants no publishing rights. Use the separate creator control for trusted publishers. Select **Transfer** beside an owned or admin-managed app to assign an enabled creator or administrator.

An administrator sets the gateway's `PERCHKIT_ADMINS` to verified Tailscale user IDs. Keep the management origin private, separate from hosted apps and Funnel. The listener must validate the hostname and resolve the actual peer with WhoIs. Use a dedicated AWS role with the operator permissions and restrict the tailnet policy to intended devices.

**Only grant access to publishers you trust with your shared origins.** Sites on different paths of the same hostname can run JavaScript with the same browser privileges. Use separate installations for independent trust groups. Keep management and public publishing on different origins even for trusted creators.

In an admin's connected profile, use the numeric ID from `users` after verifying the account.

```sh
perchkit directory --json
perchkit add-user 12345
perchkit users --json
perchkit grant 12345 --trust-shared-origin
```

A creator grant also enables in-app organizer access on [mixed apps that opt in](setup.md#let-creators-organize-one-mixed-app). Review those apps before granting access. Revoking or disabling the grant ends that source of organizer access on the next request.

- `revoke-creator 12345` stops new app creation. Existing ownership stays in place.
- `disable-user 12345` blocks management of existing apps too. Their published content stays online. `enable-user 12345` restores earlier grants unless separately revoked.
- `transfer notes --id 67890` gives a known, enabled creator or administrator control of that app, including its releases, grants and data through its code. Review the recipient carefully.
- `pause notes` as an administrator blocks the owner's mutations until an administrator runs `resume notes`. Administrators can repair apps while suspended without changing ownership.

An owner controls only their own apps. Existing operator apps without an owner remain admin-only. Operators must provision data-backed Lambda roles separately and reserve those names. A delegated creator cannot create an app under a configured data-role name. An admin can deploy it and then transfer ownership. Only an admin can assign a hostname or remove an app. For public, link and mixed apps, `--host events` selects a [configured Funnel node](setup.md#add-a-second-funnel-hostname) and keeps the app at `/SLUG/`. For private apps, `--host` selects a dedicated node mapped to that app at `/`. The CLI does not create nodes.

## API for scripts and agents

Use `perchkit --json` or send HTTPS requests to the private origin. The gateway checks the connecting account on every request. No browser token or client-supplied identity header is needed. A browser request must be same-origin. All writes require POST and the header `X-Perchkit: 1`. Options are URL query parameters using CLI flag names without the leading dashes. Use opaque recipient references and keep returned bearer URLs private.

The stable prefix is `/api/v1/`. The hosted dashboard also accepts `/api/`. The local loopback dashboard has its own read-only API and token.

| Method | Route after the prefix | Purpose |
| --- | --- | --- |
| GET | `whoami`, `doctor` | Verified account, permissions or connection check |
| GET | `list`, `status/{app}` | Visible apps or one app |
| GET | `activity`, `stats`, `audit` | Visible events, optionally scoped with `/{app}`. Use `since`, `limit` and, except for audit, `denied=true` |
| GET | `shares/{app}`, `releases/{app}`, `logs/{app}` | Invitations without secrets, releases or Lambda logs. Logs accept `since` |
| GET | `directory` | Personal accounts visible to the gateway, for admins |
| POST | `add-user/{id}` | Register a visible member without granting creator access |
| GET | `users`, `costs` | Admin-only accounts or configured AWS budget |
| POST | `grant/{id}?trust-shared-origin=true`, `revoke-creator/{id}` | Admin creator permissions |
| POST | `disable-user/{id}`, `enable-user/{id}` | Admin management access |
| POST | `deploy/{app}` | Upload the locally built bundle |
| POST | `access/{app}?access=link`, `expire/{app}?expires=7d` | Audience or protected app expiry |
| POST | `share/{app}`, `revoke/{app}?id=...` | Create or revoke an invitation. Share accepts `recipient`, `label`, `display-name`, `expires`, `max-uses` |
| POST | `rollback/{app}`, `pause/{app}`, `resume/{app}` | Restore a release, optionally with a release number or full ID in `version`, or change availability |
| POST | `transfer/{app}?id=...`, `remove/{app}` | Admin ownership transfer or retirement |

Use the CLI to package deployments. A direct upload takes an uncompressed `application/x-tar` body with generated files under `site/`, including `site/index.html`, and an optional bundled CommonJS Lambda handler at `api/index.js`. The gateway accepts one upload at a time, up to 32 MiB including headers, 5,000 static files and 4 MiB per protected file. It validates the archive in memory and never executes a project build. Deploy options are `access`, `allow`, `expires`, `spa=true` and admin-only `host`. A manifest-only access choice travels as `manifest-access`, so a manifest cannot silently change visibility on an update.

Responses are JSON. A denied action returns HTTP 403. Inaccessible or missing app reads return 404. An unavailable name returns 409. If you get 429, another upload is running. After a disconnected write or upstream error, inspect the app, release or grant before retrying.
