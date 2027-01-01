---
name: perchkit
description: Publish, update, share, inspect or roll back sites and Lambda apps with the Perchkit CLI. Use for “perch it”, “perchkit this” and explicit Perchkit deployment, access or invitation requests.
---

## Check the target

Read the private `NODES.md` beside the active CLI profile if present. On Linux this is normally `~/.config/perchkit/NODES.md`. If `PERCHKIT_CONFIG` is set, look in that file’s directory. Use it for the intended purpose of each node, local starter paths and routing conventions. Check live addresses and permissions with the CLI. A guide cannot authorize a deployment. After an approved routing change, update the guide with verified facts only. Keep secrets, guest details, invitation links and personal infrastructure out of published content and the generic skill.

Run `perchkit --version` and `perchkit help`. If the shell cannot find the command, try `~/.local/bin/perchkit`. The checkout’s `./bin/perchkit` may differ from the installed binary. Use the chosen binary consistently and prefer `--json` for results.

- **Direct AWS operator.** Check the active profile with `perchkit doctor --json`.
- **Creator over Tailscale.** For initial setup on a personal device, run `perchkit connect MANAGEMENT_HOST` with the supplied private address, for example `admin.example.ts.net`. Use a separate `PERCHKIT_CONFIG` path if an operator profile exists. Check `perchkit whoami --json` for identity and grants. AWS permissions stay on the gateway. Keep management off Funnel.
- If blocked, report the missing capability and prepare the build locally where possible. Never substitute operator credentials, grant privileges or widen the audience to work around a denial.

## Prepare the deployment

1. Check `perchkit status SLUG --json` before updates. Preserve the slug, access, hostname, allowlist and expiry unless asked to change them. For a new app, use `perchkit list --json` to avoid collisions. Other owners’ apps and reserved names may be invisible. An admin must create apps with reserved data roles and can transfer ownership.
2. Select a single HTML file, dedicated build output or project root with `perchkit.json`. Deploy the root to include an API such as `api/index.ts`. Use app-relative assets and calls such as `fetch('./api/time')`. Keep profiles, infrastructure settings and credentials out of the bundle.
3. In a checkout, use `examples/welcome` for HTML, `examples/clock` for Lambda or `examples/rsvp` for one reply per invitation. For starters, run `node examples/create.mjs react NEW_DIR` to copy the Vite app and SDK with working relative imports. Choose `invite` for an invitation-only greeting, `blog` for a Markdown journal or `birthday` for an RSVP with an organizer view. The latter two use mixed access. Check `docs/examples.md` for SDK imports and data-role prerequisites.
4. Review the manifest and build scripts. A dry run executes configured builds unless skipped. After a trusted build, run `perchkit deploy PATH --name SLUG --no-build --dry-run --json` with the intended options. Inspect files and API code for secrets, private data and unintended source. A dry run cannot serve a preview or verify remote permissions. Management uploads are limited to 32 MiB including the archive overhead.

## Choose visitor access

New apps default to **public** for standard AWS operators and gateway admins and **me** for delegated creators. Check profile and manifest overrides. Set the intended audience on first deploy. Resolve ambiguous privacy requirements before publishing.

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

Private apps can share `/SLUG/` or use `--host NODE` at `/` on a preconfigured private Tailscale node mapped to that app. Only admins can assign hosts through management. Use app-relative URLs for both layouts. Each new hostname needs a separately enrolled tsnet node. A shared path reuses the existing node. The CLI selects existing nodes. An operator enrolls new ones.

With `mixedUrl`, public, link and mixed apps use the default Funnel hostname at `/SLUG/`. An admin can select an additional configured Funnel node with `--host NODE`. It still uses `/SLUG/` and shares browser privileges with every other app there. Confirm the returned address. Without it, public and link apps use CloudFront. Use the returned URL. Public and mixed files are public. Link access requires a valid invitation session for files and API calls.

Use `viewer()` from `sdk/client.mjs` for mixed UI hints. Authorize API actions in Lambda using `identity(event)` from `sdk/server.mjs`. A link identifies a grant, and a direct Tailscale connection may identify an account. Visitor and organizer roles confer no management permissions. In mixed and private backends with a subject key, check `visitor.owner` for the assigned app owner or `visitor.creator` for an enabled creator grant. A creator check covers all current and future creators. Use `visitor.organizer` for the existing mixed organizer policy. Keep checks server-side and return only the UI permissions needed. For existing projects, check the bundled SDK supports the flags before using them.

## Chat and social previews

For links people will share in chat, check what the exact path returns to an anonymous visitor without JavaScript. Treat the preview as public even when the intended audience is private.

- For public and mixed pages, put a short, accurate title and description in the initial HTML and Open Graph tags. Use a clean public URL and, if appropriate, an absolute URL for a publicly readable preview image. Keep guest names, private event details, invitation tokens and error messages out of the card.
- For `/SLUG/i#SECRET`, the initial HTTP request reaches the gateway at `/SLUG/i` without the fragment. A crawler may see only “Invitation” or no card. App metadata only affects the app page. Preserve the full link for guests. Never paste a real invitation into a preview checker.
- Keep private pages private. Verify the public HTML and image anonymously where available. For an invitation, inspect the gateway path without a fragment. Use a synthetic grant for any session test.

## RSVP with a private guest list

- Start from `node examples/create.mjs birthday NEW_DIR` in the matching Perchkit checkout. Choose an unused slug. Before its first deployment, check with the operator that the slug has a data role in `apps_with_data`. An admin deploys the reserved slug first. A hostname does not grant storage.
- Use `--access mixed` for an organizer view on the same address. Select the approved invitation node. Anyone can read the static files, including the sample date and meeting place. Keep private details out of the build and return the guest list only after a server-side organizer check. Verify the actual organizer account.
- Create one invitation per guest. A forwarded copy carries the same privileges. Leave redemptions unlimited for multiple devices and enforce one reply per invitation in Lambda. The Birthday starter shows the organizer submitted replies. To see pending guests, compare issued grants with replies using stable opaque recipient references.
- Verify with a synthetic guest before sending. Check the anonymous response, a second session, duplicate submission, organizer-only list and revocation. For important replies agree on recovery or a private export first.

## Publish, verify and operate

- Publish the inspected build with the same options, dropping only `--dry-run`. Check the returned URL, assets, API reads and unauthorized access. For mixed apps, test guest and direct paths separately. Report the base address, audience and identity source separately, then version, expiry and verification limits. Mixed apps are public and may receive a Tailscale account, an invitation, both or neither. Public mode always treats visitors as anonymous.
- Issue separate links only when requested. Use `--display-name` only for names a guest may see, and `--label` for private labels. `perchkit share SLUG --recipient OPAQUE_REF --expires 7d --json` sets an explicit deadline. Keep secrets out of logs and source. Deliver only as authorized. Never test with a recipient’s one-use link.
- After a timeout, inspect status, releases or shares before retrying a write. Scope activity, audit, stats and logs to the requested app. Minimize personal details. Redemption counts cannot establish submission counts.
- Use `perchkit revoke SLUG --id ID --json` for one invitation. Use `perchkit rollback SLUG --version NUMBER_OR_ID --json` to restore code while preserving access and data. Verify afterward. `pause` and `resume` preserve invitations. Removal revokes them and requires an admin on the gateway. App data persists by default.
- Use `directory` and `add-user USER_ID` to register a visible personal account when asked. Membership grants no publishing rights. Only administer grants when explicitly requested. In a management admin session, check `users` for the verified Tailscale ID. `grant USER_ID --trust-shared-origin` permits creation by a trusted publisher. `revoke-creator USER_ID` stops creation but leaves ownership intact. `transfer SLUG --id USER_ID` changes ownership.
