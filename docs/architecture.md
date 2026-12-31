# How a request reaches your app

A perch gives several small apps paths on a shared CloudFront address. Each app starts with static files and can add a Node.js Lambda handler. A separate Tailscale host is optional.

![Browser to CloudFront, then public S3 files or optional APIs](images/overview.svg)

For example, the [clock](../examples/clock) serves HTML from `/clock/`. Its relative request to `./api/time` reaches its Lambda as `/api/time`. Both requests use the same browser origin. Other apps on the distribution share that origin too. Only combine apps whose authors trust one another.

## Follow the routes

![Public files go directly from CloudFront to S3. Internet APIs and invite links go through API Gateway and a Go Lambda. A private host runs the same Go checks locally.](images/architecture.svg)

| Request | What happens |
| --- | --- |
| `/welcome/` | A CloudFront Function resolves the index page. CloudFront signs a request to the public copy in a private bucket. No Lambda runs. |
| `/clock/api/time` | API Gateway sends the request to the Go gateway Lambda. The gateway checks the app and invokes its versioned handler. |
| `/s/rsvp/` | The gateway handles redemption, then checks the session and grant on each protected asset or API request. It reads the selected release or invokes the handler. |
| Private `/notes/` | A Tailscale Service sends HTTPS to a trusted, online host. It looks up the peer with WhoIs and runs the gateway code locally. This path bypasses CloudFront and API Gateway. |

The two S3 boxes represent prefixes in **one bucket**. The Go gateway box represents shared logic running in two places. Only the internet gateway runs in Lambda. The private service can mount a dedicated host at its root. Public custom domains remain on the [roadmap](../ROADMAP.md).

CloudFront caching is disabled on both origins. Direct S3 public access is blocked. The HTTP API endpoint is reachable over the internet. The gateway checks a secret header supplied by the distribution before dispatch. Rejected requests can still incur costs.

## What stays running

Public delivery uses managed services without an always-on application server. Stored files, retained versions, logs, requests and transfer can still cost money. Private apps need the Tailscale host online. Closing the local dashboard has no effect on either delivery path.

## What happens during a deploy

The Go CLI builds locally, stages a version in [S3](s3.md), publishes a Lambda version when needed and updates the current app in DynamoDB. Public apps also get a copy under the public prefix. Rollback selects retained files and code while preserving current access and app data. The dashboard reads through the same CLI using the local operator identity.

## Source map

| Question | Start here |
| --- | --- |
| Which files ship? | [Build and bundle](../internal/deploy/build.go) |
| Where do paths go? | [CloudFront behaviors](../infra/terraform/cdn.tf) and [index rewriting](../infra/terraform/routing.js) |
| Who can visit? | [Gateway checks](../internal/gateway/gateway.go) and [Tailscale listener](../cmd/tailnet/main.go) |
| How does the dashboard sign in? | [Local server](../internal/dashboard/server.go) and [operator guide](dashboard.md) |
| Why this stack? | [Original design decisions and goals](design.md) |

Regenerate both diagrams with `node scripts/architecture.mts` using Node 24. The [generator](../scripts/architecture.mts) contains all labels, shapes and colors.
