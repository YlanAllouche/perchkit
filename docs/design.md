# Perchkit · platform design and decision record

> This is the initial plan. For current behavior and limits, start with [request paths](architecture.md), [storage](s3.md) and [operator access](dashboard.md).

Draft for implementation · 2026-12-30 · Accepted direction · tracking implementation separately

## First-use contract

After the operator provisions a profile once, “Perch it” builds the current artifact, stages a version, checks it, activates it publicly on the default CloudFront hostname, verifies access and returns the actual URL. No account, tailnet, bucket or role names in the conversation or a portable project file. “Update this perch” preserves the URL and audience. A new deployment defaults to public. Never widen an existing restricted deployment implicitly. Publishing returns a link to the operator. It never sends invitations on the operator's behalf.

Success means an installed CLI and skill can deploy a real HTML page and a small app with an API, observe access, update, roll back and remove both. A first operator can repeat the process from a clean project using the documented profile. Record live tests separately from design decisions.

## Decisions

| Decision | Rationale |
| --- | --- |
| One product repository | A change to an API, Go client, UI, tests and documentation can merge and ship together. Embed the built dashboard into the CLI release. |
| Separate private infrastructure repository | Pin the public modules and release digest. Maintain account-specific IAM, region, domains, budgets, Tailscale policies and operator mappings here. Keep credentials, generated state, tokens and live logs out of both repositories. |
| Go CLI and Go gateway | Share the typed API and validation code. Use net/http, tsnet, the AWS SDK for Go v2 and structured logs. Publish versioned binaries and checksums. |
| TypeScript and React with Vite | A responsive management UI and a starter for apps with an optional TypeScript Lambda. Static output is framework-independent. |
| Terraform | Reusable AWS modules, encrypted and locked remote state, private environment roots and reviewed plans. No Terraform apply per static upload. |
| One shared private gateway | Tailscale HTTPS, device lookup and path authorization in one small service. One instance is a single point of failure for private routes. Keep application state outside it. |
| Managed AWS services | S3 for immutable releases, DynamoDB on demand for metadata, grants and recent activity. Lambda only for dynamic work. CloudFront for internet delivery. |
| Keep app semantics in apps | A reusable invitation gives access to one deployment's application with an opaque reference. RSVP answers and personal data belong in the application's storage. |

## Components and trust boundaries

- Product tree includes cmd/perchkit, cmd/gateway, cmd/tailnet, internal packages for policy, deploy, routing, telemetry, shares and AWS, dashboard, templates, infra/terraform, skills/perchkit and docs. Keep the dashboard API versioned. The skill reads the installed CLI's JSON response and never fabricates a deployment URL.
- Private entry goes through tsnet.ListenService on the shared tagged gateway, then route matching, WhoIs on the connection, policy check, and either GetObject or synchronous Lambda Invoke. Retain the service listener identity. Reject mismatched hosts, ambiguous or encoded traversal, conflicting mounts and unknown routes. The private request path requires no public app origin or open web port.
- Tailscale grants gate service and port access. The gateway authorizes each path. Use stable identity IDs, explicit device bindings and narrowly scoped tags. Missing identity denies protected operations. Never derive human ownership from a shared tag or trust incoming identity headers. Keep administration on authenticated loopback or a separate private service with an operator allowlist.
- Public entry uses a separate CloudFront distribution with private origins and origin access control. Only explicitly public artifacts may use direct S3 delivery. Route restricted internet content through a validating origin on every protected request, including assets and APIs. Disable shared caching there. Prevent direct origin bypass, block S3 public access and test authenticated writes through CloudFront. Invalidate retired public paths and explain that previous downloads cannot be recalled.
- Keep control-plane roles, instance role and individual app execution roles separate. Scope each app to its data. App code has no deployment permissions. Isolate the narrowly scoped provisioner for Lambda and IAM operations. Restrict PassRole and apply permission boundaries. Bound concurrency, timeouts, payloads, log retention and share attempts. Do not run user builds on the gateway.
- Use temporary operator credentials and instance roles. Prefer GitHub Actions OIDC scoped to the private deployment environment and approved ref if CI deploys. No root keys, arbitrary public PR cloud credentials or repository secrets in agent output. Keep the gateway's Tailscale state encrypted and persistent. Make service registration idempotent with scoped credentials or operator-managed definitions. Preserve existing tailnet policy and unrelated resources.
- Avoid NAT gateways, load balancers and provisioned concurrency by default. Include IPv4, instance, disk, logs, storage, transfer and DNS in estimates. Budget alerts provide notice, not enforcement. Record teardown and backup instructions.

## Publishing, routing and lifecycle

1. Load a named local profile from the OS config directory. It identifies gateway, AWS profile if needed, default audience, default host and optional public domain. Resolve a per-project manifest and explicit CLI overrides. Deny ambiguous audience changes. Never store a link secret in project metadata.
2. Detect a single HTML file, static output directory, or app with an API entry point. Allow explicit build, output, base path, fallback, runtime and storage. Validate the output allowlist, exclude credentials and source by default, reject escaping symlinks and produce a file digest manifest. Show what will ship in dry-run mode.
3. Choose an available slug and an app ID. Dedicated hosts isolate browser origins. Shared mounts such as /tools/clock/ require base-aware builds, relative assets, scoped API paths, correct trailing-slash redirects and app-local SPA fallback. Only co-host equally trusted apps. Keep untrusted scripts off admin and other sensitive origins. HTTPS hostnames can appear in certificate transparency logs.
4. Stage immutable objects under app ID and release ID. Publish a versioned Lambda for dynamic apps. Verify hashes and smoke tests before conditionally promoting a single active release pointer. Keep the old release on failure. Return an actionable error on concurrent update. Rollback must restore compatible static and API versions together without undoing later access restrictions or changing app data.
5. Check the final URL and a denied case. Return URL, audience, app ID, version and expiry. Record deployment identity, time, source revision when available and result. Make retries idempotent.
6. Expiration blocks access immediately in policy. Reclaim expired releases and links asynchronously. Deletion retires routes and shares first. Protect persistent app data with an explicit retention choice. Document recovery of the gateway and state.

## Access and invitations

- Default public for new apps, owner-only for administration. Support selected identities/groups, authorized tailnet, tailnet plus secret, internet plus secret and explicitly public access. Discovery is independent. No unauthenticated index. Filter listings by permission and suppress unlisted shares. Return a generic response for inaccessible resources.
- Generate independent high-entropy bearer links with a cryptographic RNG. Store token digests and opaque IDs. Prefer a URL fragment and explicit POST exchange into a scoped, short-lived, secure HttpOnly session. Use no-referrer, no-store, secure cookies, CSRF protection and server-side expiry/revocation checks. Keep tokens out of access logs, analytics, terminal history and referrers. Offer per-link labels, expiry, limits, revocation and an optional identity requirement. A link identifies a grant, not a person.
- A trusted app backend may mint and revoke grants only for its own app using a scoped API. A static page cannot mint privileged invitations on its own. Pass validated grant ID and opaque recipient reference via trusted invocation context, stripping client-supplied equivalents. Never put names, addresses or answers in share URLs.
- For an RSVP, opening the page is read-only. Count intentional redemption separately from a successful response. The app atomically saves an answer keyed by event and invite, deduplicates retries and decides whether edits are allowed. Do not burn a response on GET, preview bots, failed saves or double clicks. An invitation can allow repeat views while permitting one answer. Test forwarding, wrong-app access, expiration, revocation, replay and concurrent submissions.

## Operator experience and records

- CLI surface covers init, doctor, deploy, list, open, status, share, shares, revoke, access, expire, rollback, remove, activity, stats, logs, costs and audit. Provide stable JSON, actionable errors and nonzero failure statuses. The agent skill infers defaults, proposes short names, tests builds, respects visibility and verifies outcomes.
- Dashboard shows applications, activity, shares and devices. App detail shows audience, last access, releases, errors, grants and actions. Separate destructive controls and clearly label internet exposure. Include keyboard navigation, small screen layouts, empty states and timezone display.
- Separate access events, operational measurements and administrative audit history. Capture UTC timestamp, request ID, app and release ID, normalized route, outcome, latency, bytes and grant ID. For tailnet requests include user or service identity, stable node ID, name and OS when available. Public browser/OS are estimates. Identify anonymous visits as such. Distinguish navigation, API, asset and likely preview traffic.
- CloudFront logs are delayed and best effort. Select safe fields. Record authoritative grant and deployment changes at the service that commits them. No cookies, raw tokens, query strings, bodies or unfiltered paths. No phone-home telemetry. Make analytics configurable. Limit reader roles and redact CLI output.
- Suggested retention is 30 days for access events, 14 days for error logs and a year for aggregates and audits. Apply DynamoDB TTL and S3 lifecycle policies. Filter expired grants synchronously. Index by app and time, with scoped indexes for actor, device and grant. Bound collection costs and avoid scans per request.

## Delivery and verification

Use gh, Conventional Commits, small feature branches and merge commits into main. Each PR records tests, risks and rollout. Pin CI dependencies, keep public tests independent of live accounts, validate Terraform and scan for leaked environment data. Maintain a release and change log.

| Sequence | Deliverable | Exit check |
| --- | --- | --- |
| 1 | Repo, design, CLI contract, Go/TS CI and local test fixtures | Clean checkout builds, tests and passes secret checks |
| 2 | Auth, gateway, profile, static deploy, path and hostname routing | Owner allowed, unrelated node denied, fallback and traversal tests |
| 3 | AWS modules and private environment | Scoped roles, encrypted state, cost notices, repeatable plan and gateway restart |
| 4 | Dynamic app, versioning and storage | API read/write, failure recovery, rollback and isolation tests |
| 5 | Share management, internet delivery and invitations | Origin bypass denied, expiry and revocation effective, preview-safe RSVP demo |
| 6 | Activity, audit and dashboard | Correct per-device attribution, private records protected, secrets redacted |
| 7 | Agent skill, release packaging, docs and first application | Fresh CLI deploy, real HTTPS access, negative test, update and rollback, cleanup |

Use a harmless public welcome page first and test from outside the tailnet. Use synthetic data in a small invitation demo to exercise Lambda and storage. Never invite real people or publish private material in smoke tests. Record actual URLs privately with remaining limitations and runbooks.


## Scope and sequencing

This is the target architecture. See README for implemented commands and deployment limitations. Dedicated public domains and certificate management belong on the roadmap. The first public deployment uses the AWS-assigned CloudFront hostname. Private hostnames may use Tailscale Services. Use a loopback operator dashboard and an optional Go tailnet process to avoid idle VM fees for public hosting. Keep private configuration in a local Git repository for later migration to a private GitLab.
