# How a request reaches your app

A Perchkit installation can serve many apps from one always-on cloud machine. Each Tailscale hostname has a separate Go process with an embedded Tailscale node (`tsnet`), its own persistent identity and its own HTTPS listener. All nodes use the same app registry in DynamoDB.

| Example address | What runs there | How requests arrive |
| --- | --- | --- |
| `admin.example.ts.net` | Dashboard and management API | Direct Tailscale only |
| `private.example.ts.net/notes/` | A private app on a shared node | Direct Tailscale only |
| `apps.example.ts.net/blog/` | A mixed app | Direct Tailscale or internet traffic through Funnel |
| `events.example.ts.net/dinner/` | A mixed event on a second Funnel node | Public details, invited replies and a Tailscale organizer |

The hostnames are examples. Operators [set up the nodes](setup.md). Creators connect to one management address regardless of where their apps run. Adding a path to an existing node needs no extra machine.

## What happens during a deploy

![The CLI builds locally. The private gateway checks the publisher and writes the release to AWS. Visitor nodes use the registry to serve the chosen release.](images/architecture.svg)

1. **Build locally.** The CLI runs any configured build, collects the static output and bundles the optional API into one Node.js handler. A dry run stops before upload. Review the build command before running someone else’s project.
2. **Check the publisher.** A connected CLI sends the prepared files to the private [management API](management.md). The gateway looks up the connecting Tailscale account with WhoIs, checks its rights and validates the upload. It never runs the project’s build scripts.
3. **Publish a release.** The gateway uses its AWS credentials to store versioned [files in S3](s3.md), publish a Lambda version if needed and update the app’s registry entry. A direct AWS operator can also publish with a local AWS profile.
4. **Serve the selected version.** Visitor nodes look up the app, check access and dispatch requests to the selected files or handler. The publisher’s laptop can go offline.

Rollback restores a retained release’s files and code. The app keeps its current audience and records. If a new handler changes the shape of saved data, make sure the older handler can still read it before rolling back.

## Follow the routes

Consider the [clock](../examples/clock) on a private node. The browser requests `/clock/` over Tailscale. The node identifies the peer, checks the audience and reads the selected HTML file. **No app Lambda runs for that file.**

The page then calls `./api/time`. The same node checks access to `/clock/api/time` and invokes the clock’s Lambda with the app-relative path `/api/time`. The response comes back through the node to the same browser origin. Use [relative paths](apps.md) so the same code works under a different app name or at a private hostname’s root.

On a Funnel node, the gateway can distinguish an internet connection from a direct tailnet connection. Only the direct connection can supply a Tailscale identity. The [audience](access.md) determines which identity the handler receives.

- A `public` app sees anonymous visitors on both routes.
- A `link` app checks the invitation session and grant on each protected request.
- A `mixed` app lets everyone in. The blog can show articles to an anonymous reader and allow an organizer on the same URL to edit them. Its Lambda checks the organizer role on every write.

## Security boundaries

![The blog and dinner app share browser privileges on one hostname. Moving dinner to a separate node changes its origin. App data roles and host permissions remain separate concerns.](images/visitors.svg)

**Browser.** Paths share an origin when their scheme, hostname and port match. A script injected into `/blog/` can read `/dinner/api/attendance` with the visiting organizer’s credentials on that origin. A path-scoped, HTTP-only cookie still accompanies a matching request. Only put apps together when you trust their code and publishers with each other’s users.

A separate hostname gives the browser a different origin. An administrator can assign a preconfigured second Funnel node with `--host events`. It still serves apps by path. Reserve it for one app if you need that separation. Keep management private on its own hostname. Check permissions in every handler, validate input and protect writes against cross-site requests.

**App backend.** By default, the Lambda execution role allows logging. An operator can enable `apps_with_data` for selected names. The corresponding role limits DynamoDB access to that app’s `APPDATA#<name>` and `SHARES#<name>` partitions. The blog Lambda can’t use that role to read dinner’s records directly. Browser code can still call dinner’s own API if the apps share an origin.

**Gateway host.** The management gateway acts on behalf of authorized creators using its own AWS permissions. A creator needs no AWS credentials. On EC2, multiple processes may have access to the same instance role. A compromise of a process with that access can affect everything the role permits, including publishing. Separate hostnames and Tailscale policies do not isolate host credentials. Limit permissions and use separate installations for independent trust groups.

## What stays running

The Tailscale host must stay online to serve its nodes. On EC2, budget for the instance, disk and any billed public IPv4 address even in a month with no visits. An outage on that host affects every node on it. Keep node state on persistent storage and plan for recovery.

There’s no always-running app server per site. Requests, Lambda execution, network transfer, retained releases, logs and stored records can add charges. One page view can fetch multiple files and make several API calls. Budget alerts help detect increased spend. They don’t cap it.

Request and audit history have [retention periods](dashboard.md#activity-and-devices). App records have no automatic cleanup by default. Expiring a link or removing an app leaves stored replies in place.

## Optional CloudFront delivery

When no Funnel URL is configured, public and invitation-only apps can use the installation’s CloudFront address. Mixed access requires a Funnel node. Private apps and hosted management still need their Tailscale nodes.

| Request | Path through AWS |
| --- | --- |
| Public `/welcome/` | A CloudFront Function resolves the index page. CloudFront signs a read of the public copy in a private S3 bucket. |
| Public `/clock/api/time` | CloudFront forwards to API Gateway and a Go gateway Lambda, which invokes the app’s handler. |
| Invitation-only `/s/dinner/` | The Go gateway Lambda handles redemption and checks the session before reading the release or invoking the app’s handler. |

The public copy bypasses gateway access checks, so public static files on this route can’t have an access deadline. Bucket public access is blocked and CloudFront caching is disabled. The internet-facing API endpoint checks a secret header supplied by CloudFront before dispatch. Rejected requests can still incur charges.

## From source to runtime

| Question | Start here |
| --- | --- |
| Which files ship? | [Local build](../internal/deploy/build.go) and [AWS publishing](../internal/cli/aws.go) |
| Who can manage an app? | [Management handlers](../internal/cli/management.go) |
| Who can visit? | [Tailscale listener](../cmd/tailnet/main.go) and [gateway checks](../internal/gateway/gateway.go) |
| Where are permissions defined? | [App and gateway roles](../infra/terraform/main.tf) and [operator policy](../infra/terraform/operator.tf) |
| How does the dashboard run? | [Frontend build](../dashboard/package.json), [build targets](../Makefile) and [local server](../internal/dashboard/server.go) |

Regenerate the [diagrams](../scripts/architecture.mts) from the repository root with `node scripts/architecture.mts` on Node 24 or later.
