---
name: perchkit
description: Publish, update, share, inspect or roll back sites and Lambda apps with the Perchkit CLI. Use for “perch it”, “perchkit this” and explicit Perchkit deployment, access or invitation requests.
---

## Check the target

Run `perchkit --version` and `perchkit help`. The checkout’s `./bin/perchkit` may differ from the installed binary. Use the chosen binary consistently and prefer `--json` for results.

- **Direct AWS operator.** Check the active profile with `perchkit doctor --json`.
- **Creator over Tailscale.** For initial setup on a personal device, run `perchkit connect MANAGEMENT_HOST` with the supplied private address, for example `admin.example.ts.net`. Use a separate `PERCHKIT_CONFIG` path if an operator profile exists. Check `perchkit whoami --json` for identity and grants. AWS permissions stay on the gateway. Keep management off Funnel.
- If blocked, report the missing capability and prepare the build locally where possible. Never substitute operator credentials, grant privileges or widen the audience to work around a denial.

## Prepare the deployment

1. Check `perchkit status SLUG --json` before updates. Preserve the slug, access, hostname, allowlist and expiry unless asked to change them. For a new app, use `perchkit list --json` to avoid collisions. Other owners’ apps and reserved names may be invisible. An admin must create apps with reserved data roles and can transfer ownership.
2. Select a single HTML file, dedicated build output or project root with `perchkit.json`. Deploy the root to include an API such as `api/index.ts`. Use app-relative assets and calls such as `fetch('./api/time')`. Keep profiles, infrastructure settings and credentials out of the bundle.
3. In a checkout, use `examples/welcome` for HTML, `examples/clock` for Lambda or `examples/rsvp` for one reply per invitation. For starters, run `node examples/create.mjs react NEW_DIR` to copy the Vite app and SDK with working relative imports. Choose `invite` for an invitation-only greeting, `blog` for a Markdown journal or `birthday` for an RSVP with an organizer view. The latter two use mixed access. Check `docs/examples.md` for SDK imports and data-role prerequisites.
4. Review the manifest and build scripts. A dry run executes configured builds unless skipped. After a trusted build, run `perchkit deploy PATH --name SLUG --no-build --dry-run --json` with the intended options. Inspect files and API code for secrets, private data and unintended source. A dry run cannot serve a preview or verify remote permissions. Management uploads are limited to 32 MiB including the archive overhead.

## Choose visitor access

New apps default to **public** for standard AWS operators and **me** for delegated creators. Check profile and manifest overrides. Set the intended audience on first deploy. Resolve ambiguous privacy requirements before publishing.

| Visitors | Deploy options |
| --- | --- |
| Anyone online | `--access public` |
| Anyone with a valid invitation | `--access link` |
| App owner and configured private owners | `--access me` |
| Owners and selected identities | `--access team --allow ID,ID` |
| Peers with private node access | `--access tailnet` |
| Allowed peers with an invitation | `--access tailnet-link` |
| Direct Tailscale visitors and internet guests | `--access mixed` with opt-in Funnel |

## Choose a shared path or a separate hostname

Decide who can visit first. Then consider what a script on another path of the same hostname could do in a visitor’s browser. Apps at `/blog/` and `/birthday/` on the same HTTPS origin share browser storage and can make same-origin requests to each other. A cross-site scripting (XSS) bug, embedded script or compromised dependency in either app could read the other app’s API responses or act with a visitor’s permissions, even when both apps are yours. Private access and cookie paths do not isolate those apps.

- **Prefer a shared path** for a trusted static artifact, mockup or simple demo with no sensitive data or privileged actions. Keep routine sharing simple. Check the other apps on that hostname too, especially if the artifact runs scripts.
- **Recommend a separate hostname** for a guest list, authenticated editor, sensitive records, third-party scripts, user-supplied HTML or a different publisher. Explain the specific exposure, such as a blog script reading the organizer’s guest list. A static HTML file can run code. Keep unreviewed active content off an origin with privileged apps.
- **Preserve existing addresses** on updates unless the user chooses to move. Explain any material risk and give the available options. If the requested isolation is unavailable, say so before publishing to a shared origin. Never place visitor apps on the dashboard or management API hostname.

Before publishing a storage-backed app on a shared hostname, warn that another app on that hostname can call its API with the visitor’s permissions. Explain what that means for this app and recommend a dedicated hostname for sensitive data. Surface any `warning` returned by the CLI. Connected dry runs cannot see the server’s data roles. A warning alone does not block deployment or change the requested audience.

Private apps can share `/SLUG/` or use `--host NODE` at `/` on a preconfigured private Tailscale node mapped to that app. Only admins can assign hosts through management. Use app-relative URLs for both layouts. Each new hostname needs a separately enrolled tsnet node. A shared path reuses the existing node. The CLI cannot provision nodes or dedicated public Funnel hostnames. For guests outside the tailnet, preserve the requested audience and explain this limitation if a separate host is warranted.

With `mixedUrl`, public, link and mixed apps use the shared Funnel hostname at `/SLUG/`. Without it, public and link apps use CloudFront. Use the returned URL. Public and mixed files are public. Link access requires a valid invitation session for files and API calls.

Use `viewer()` from `sdk/client.mjs` for mixed UI hints. Authorize API actions in Lambda using `identity(event)` from `sdk/server.mjs`. A link identifies a grant, and a direct Tailscale connection may identify an account. Visitor and organizer roles confer no management permissions.

## Publish, verify and operate

- Publish the inspected build with the same options, dropping only `--dry-run`. Check the returned URL, assets, API reads and unauthorized access. For mixed apps, test guest and direct paths separately. Report the base address, audience and identity source separately, then version, expiry and verification limits. Mixed apps are public and may receive a Tailscale account, an invitation, both or neither. Public mode always treats visitors as anonymous.
- Issue separate links only when requested. Use `--display-name` only for names a guest may see, and `--label` for private labels. `perchkit share SLUG --recipient OPAQUE_REF --expires 7d --json` sets an explicit deadline. Keep secrets out of logs and source. Deliver only as authorized. Never test with a recipient’s one-use link.
- After a timeout, inspect status, releases or shares before retrying a write. Scope activity, audit, stats and logs to the requested app. Minimize personal details. Redemption counts cannot establish submission counts.
- Use `perchkit revoke SLUG --id ID --json` for one invitation. Use `perchkit rollback SLUG --version NUMBER_OR_ID --json` to restore code while preserving access and data. Verify afterward. `pause` and `resume` preserve invitations. Removal revokes them and requires an admin on the gateway. App data persists by default.
- Use `directory` and `add-user USER_ID` to register a visible personal account when asked. Membership grants no publishing rights. Only administer grants when explicitly requested. In a management admin session, check `users` for the verified Tailscale ID. `grant USER_ID --trust-shared-origin` permits creation by a trusted publisher. `revoke-creator USER_ID` stops creation but leaves ownership intact. `transfer SLUG --id USER_ID` changes ownership.
