# Perchkit

Publish a single HTML file, a static build or a small TypeScript API on AWS. Give each project a stable path, keep releases for rollback and issue independently revocable invitations. An optional Tailscale host serves private apps. The operator dashboard runs on your computer.

**New apps are public by default.** Review the dry run before deploying. Only publish builds you trust on the same hostname. Paths share a browser origin.

## First deployment

After [platform setup](docs/setup.md), use the CLI from a project directory or ask a coding agent with the [Perchkit skill](skills/perchkit/SKILL.md) to “perch it”.

```sh
perchkit doctor
perchkit deploy examples/welcome --dry-run
perchkit deploy examples/welcome
perchkit deploy examples/clock
perchkit dashboard
```

The first example serves HTML directly through CloudFront and private S3. The [clock](examples/clock) adds a Lambda at `./api/time`. The browser needs no AWS credentials or VPN for either app. Use relative asset and API paths, including a trailing slash on the app root. Each deployment returns the live URL and immutable release identifier. Pass `--json` for compact machine-readable output.

### A personalized invitation

```sh
perchkit deploy examples/rsvp
perchkit share rsvp --label "Guest 1" --recipient guest-1 --expires 7d
perchkit shares rsvp
perchkit revoke rsvp --id GRANT_ID
```

[RSVP](examples/rsvp) needs an application data role as described in setup. Use an opaque recipient reference. A link proves possession of an invitation. Anyone who receives a forwarded copy can use it. Link previews never consume a use. An explicit redemption opens an HTTPS session for up to 12 hours, subject to earlier expiry or revocation. Use `--max-uses 1` for a single session. The RSVP app independently enforces one answer per grant. A guest may reopen a multi-use link to see their original answer.

The [server-side invitation helper](internal/store/invitations.mjs) can create and revoke grants from a trusted, data-enabled app backend. Protect issuance with your own administrator authorization. Keep the destination URL in trusted configuration. Never expose an unrestricted minting endpoint.

## Choose an audience

| Access | Who can open the app | Route |
| --- | --- | --- |
| public | Anyone on the internet | /name/ |
| link | Anyone with a grant | /s/name/ |
| me | Configured owner identities | Private /name/ |
| team | Approved identities plus owners | Private /name/ |
| tailnet | Peers with service access | Private /name/ |
| tailnet-link | Allowed peers with a grant | Private /name/ |

Use `--access` at deployment, or `perchkit access NAME --access MODE` afterward. Use `--allow alice@example.org,bob@example.org` for team access. The optional private host supports `--host SERVICE` when mapped to that app. Existing apps retain their current audience when updated. A conflicting manifest requires an explicit override. There is no public directory.

## Build an app

```json
{
  "name": "notes",
  "output": "dist",
  "api": "api/index.ts",
  "build": ["npm", "run", "build"]
}
```

All fields in `perchkit.json` are optional. The CLI detects dist, build, public or the project root with an index.html. It also detects api/index.ts, api/index.js and api/index.mjs. Build commands run locally, including on dry runs unless you pass `--no-build`. Use a dedicated output directory. Allowed file types include JSON, PDFs and text files, so the filter alone cannot identify private content.

Export a Node.js Lambda `handler` returning an API Gateway v2 response. The gateway forwards a restricted set of headers and supplies `event.requestContext.authorizer.lambda` with slug, actor, shareId and recipient when available. It removes the deployment prefix from `event.rawPath`. A browser call to `./api/time` reaches the app as `/api/time`. App functions receive PERCHKIT_TABLE and PERCHKIT_SLUG. Data-enabled roles can access only their own app data and grants.

## Operations

```sh
perchkit list
perchkit status notes
perchkit releases notes
perchkit rollback notes --version VERSION
perchkit activity notes --since 7d
perchkit audit notes
perchkit stats --since 1d
perchkit costs
perchkit logs notes --since 1h
perchkit expire notes --expires 24h
perchkit remove notes
```

Expiry is for protected apps. Removal revokes grants and retires routes, retaining release objects, app functions and data. Rollback preserves the current audience and app data. A public update copies files into the public prefix with the entry point last. This is not an atomic directory swap. Retiring a URL cannot recall downloaded copies.

The dashboard is read-only. It binds to loopback and prints a private per-process URL. Keep that URL out of logs. Activity includes requests, denials and redemptions. Static HTML delivery uses best-effort CloudFront function logs in us-east-1. App versions deployed before metadata support need a redeploy to enable these records. OS and browser families are inferred. Private connections can also supply a Tailscale device ID and, on user-owned devices, a login. Statistics describe a bounded sample, not unique people or billing totals.

## Limits

- Deploy up to 5,000 files or 256 MiB. Gateway-served assets have a 4 MiB per-file limit. Use direct public S3 routes for larger public files.
- A shared hostname is appropriate for mutually trusted apps only. Use separate distributions and accounts for unrelated publishers. All operators of a platform are trusted to manage all its apps.
- Service hosting requires an online Tailscale gateway. Internet hosting has no always-on VM dependency. Custom public domains are on the [roadmap](ROADMAP.md).
- See [design decisions](docs/design.md) for architectural goals and [setup](docs/setup.md) for credentials, verification and cleanup.

Apache-2.0
