---
name: perchkit
description: Publish, update, share, inspect or roll back small sites and serverless apps with the installed Perchkit CLI. Use for “perch it”, “perchkit this”, or explicit Perchkit deployment and invitation requests.
---

Use the active local profile. Never include its account, role, storage, credentials or tailnet settings in source files. Run `perchkit help` for the installed command set and `perchkit doctor --json` for a connectivity check. If the host lacks an installation or a working profile, report the specific missing dependency and still prepare and inspect the artifact locally where possible.

## Publish

1. Identify the artifact from the conversation. Prefer a single HTML file or a dedicated build-output directory. For an API, package the site with a project root containing `perchkit.json` and an optional `api/index.ts` exporting a Lambda handler. Serve links, asset URLs and API requests relative to the deployment directory.
2. Reuse the existing app slug on updates. For a new app, suggest a short descriptive lowercase slug, check `perchkit list --json` and avoid collisions. Check the manifest and any build command before execution. Never run an untrusted build. Inspect `perchkit deploy PATH --name SLUG --no-build --dry-run --json` after building. Inspect what will be sent, exclude source trees, private files, secrets and unintended personal data. Never upload the surrounding workspace for a single file.
3. New deployments default to **public** in the standard profile. Respect explicit visibility and local defaults. Use `--access link` for anyone with an invitation, `me` for the operator, `team --allow ID,ID` for selected identities, `tailnet` for allowed peers and `tailnet-link` for invited peers. A private hostname must already be advertised. For updates inspect `perchkit status SLUG --json` and preserve visibility unless a change was requested. Ask before publishing sensitive or ambiguously private material to the internet.
4. Run `perchkit deploy PATH --name SLUG --no-build --json` with the chosen options. For repeat projects save portable name, output, API and build settings in the manifest when appropriate. Keep credentials and environment-specific values in the local profile.
5. Use the returned URL. Check status, asset loading and relevant API behavior. A protected deployment should reject an unauthenticated request. Issue a link only for an intended share. Never consume a recipient's one-use link in a test. Report the live URL, audience, version, expiry and any verification limits. Do not claim success from a dry run.

## Operate

- Create separate invitations with `perchkit share SLUG --recipient OPAQUE_REF --expires 7d --json`. Only share the secret URL with the intended operator. Do not transmit to third parties without explicit instructions. A bearer link identifies a grant. It cannot verify who is holding it.
- Use `shares`, `revoke SLUG --id ID`, `activity`, `audit`, `stats`, `logs`, and `releases` to answer operational questions. Minimize device and identity details in summaries.
- For rollback, use `perchkit rollback SLUG --version VERSION --json` and verify the URL. It preserves audience and application data. Removal disables routes and retains stored releases. Keep the scope to the applications and operations the user requested.
