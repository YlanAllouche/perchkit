---
name: perchkit
description: Publish, update, share, inspect or roll back sites and Lambda apps with the Perchkit CLI. Use for “perch it”, “perchkit this” and explicit Perchkit deployment, access or invitation requests.
---

## Check the target

Run `perchkit --version` and `perchkit help`. The checkout’s `./bin/perchkit` may differ from the installed binary. Use the chosen binary consistently and prefer `--json` for results.

- **Direct AWS operator.** Check the active profile with `perchkit doctor --json`. The v0.1.0 installer supports this workflow and lacks `connect`, `whoami` and `mixed`.
- **Creator over Tailscale.** For initial setup on a personal device, run `perchkit connect MANAGEMENT_HOST` with the supplied private address, for example `perch-admin.example.ts.net`. Use a separate `PERCHKIT_CONFIG` path if an operator profile exists. Check `perchkit whoami --json` for identity and grants. AWS permissions stay on the gateway. Keep management off Funnel.
- If blocked, report the missing capability and prepare the build locally where possible. Never substitute operator credentials, grant privileges or widen the audience to work around a denial.

## Prepare the deployment

1. Check `perchkit status SLUG --json` before updates. Preserve the slug, access, hostname, allowlist and expiry unless asked to change them. For a new app, use `perchkit list --json` to avoid collisions. Other owners’ apps and reserved names may be invisible. An admin must create apps with reserved data roles and can transfer ownership.
2. Select a single HTML file, dedicated build output or project root with `perchkit.json`. Deploy the root to include an API such as `api/index.ts`. Use app-relative assets and calls such as `fetch('./api/time')`. Keep profiles, infrastructure settings and credentials out of the bundle.
3. In a checkout, use `examples/welcome` for HTML, `examples/clock` for Lambda or `examples/rsvp` for one reply per invitation. For starters, run `node examples/create.mjs react NEW_DIR` to copy the Vite app and SDK with working relative imports. Choose `blog` or `birthday` instead for internet-facing mixed access. Check `docs/examples.md` for SDK imports and data-role prerequisites.
4. Review the manifest and build scripts. A dry run executes configured builds unless skipped. After a trusted build, run `perchkit deploy PATH --name SLUG --no-build --dry-run --json` with the intended options. Inspect files and API code for secrets, private data and unintended source. A dry run cannot serve a preview or verify remote permissions. Management uploads are limited to 32 MiB including the archive overhead.

## Choose visitor access

New apps default to **public** for standard AWS operators and **me** for delegated creators. Check profile and manifest overrides. Set the intended audience on first deploy. Resolve ambiguous privacy requirements before publishing.

| Visitors | Deploy options |
| --- | --- |
| Anyone online | `--access public` |
| Anyone with a valid invitation | `--access link` |
| App owner and configured private owners | `--access me` |
| Owners and selected identities | `--access team --allow ID,ID` |
| Peers with Tailscale Service access | `--access tailnet` |
| Allowed peers with an invitation | `--access tailnet-link` |
| Direct Tailscale visitors and internet guests | `--access mixed` with opt-in Funnel |

Private apps use `/SLUG/` on a shared host or `/` with `--host SERVICE` on a preconfigured dedicated Tailscale Service. Only admins can set `--host` through management. When mixedUrl is configured, public, link and mixed apps use the shared Funnel hostname at `/SLUG/`. Otherwise public and link apps use CloudFront. Use the returned URL. Their files are public. Share a browser origin only among mutually trusted publishers.

Use `viewer()` from `sdk/client.mjs` for mixed UI hints. Authorize API actions in Lambda using `identity(event)` from `sdk/server.mjs`. A link identifies a grant, and a direct Tailscale connection may identify an account. Visitor and organizer roles confer no management permissions.

## Publish, verify and operate

- Publish the inspected build with the same options, dropping only `--dry-run`. Check the returned URL, assets, API reads and unauthorized access. For mixed apps, test guest and direct paths separately. Report audience, version, expiry and verification limits.
- Issue separate links only when requested. Use `--display-name` only for names a guest may see, and `--label` for private labels. `perchkit share SLUG --recipient OPAQUE_REF --expires 7d --json` sets an explicit deadline. Keep secrets out of logs and source. Deliver only as authorized. Never test with a recipient’s one-use link.
- After a timeout, inspect status, releases or shares before retrying a write. Scope activity, audit, stats and logs to the requested app. Minimize personal details. Redemption counts cannot establish submission counts.
- Use `perchkit revoke SLUG --id ID --json` for one invitation. Use `perchkit rollback SLUG --version NUMBER_OR_ID --json` to restore code while preserving access and data. Verify afterward. `pause` and `resume` preserve invitations. Removal revokes them and requires an admin on the gateway. App data persists by default.
- Use `directory` and `add-user USER_ID` to register a visible personal account when asked. Membership grants no publishing rights. Only administer grants when explicitly requested. In a management admin session, check `users` for the verified Tailscale ID. `grant USER_ID --trust-shared-origin` permits creation by a trusted publisher. `revoke-creator USER_ID` stops creation but leaves ownership intact. `transfer SLUG --id USER_ID` changes ownership.
