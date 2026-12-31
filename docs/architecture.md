# How a request reaches your app

With Funnel enabled and `mixedUrl` configured, public, link and mixed apps share the node’s HTTPS address. The gateway reads the current release from S3, checks invitation sessions for protected apps and invokes Lambda for API calls. Public apps receive anonymous requests. Invitation-only apps still require redemption. Private apps and management use separate Tailscale nodes.

Each hostname has its own `tsnet` process and persistent identity. For example, `perch-apps.example.ts.net/random/` and `perch-apps.example.ts.net/artifact/` share one node and browser origin. A private node can also share paths or mount one app at its root. The CLI talks to one private management address. All nodes consult the same app registry in DynamoDB.

Different hostnames separate browser origins. Processes on a shared EC2 host may still have access to the same instance role. An authorization bug in a privileged process could allow actions anywhere that role has access. App Lambda functions use separate execution roles. See the [roadmap](../ROADMAP.md) for planned isolation of publishing permissions.

Without Funnel, public and invitation apps use the CloudFront routes illustrated below. Each app starts with static files and can add a Node.js Lambda handler. A separate Tailscale host is optional.

![Browser to CloudFront, then public S3 files or optional APIs](images/overview.svg)

For example, the [clock](../examples/clock) serves HTML from `/clock/`. Its relative request to `./api/time` reaches its Lambda as `/api/time`. Both requests use the same browser origin. Other apps on the distribution share that origin too. Only combine apps whose authors trust one another.

## Follow the routes

![Public files go directly from CloudFront to S3. Internet APIs and invite links go through API Gateway and a Go Lambda. A private host runs the same Go checks locally.](images/architecture.svg)

| Request | What happens |
| --- | --- |
| `/welcome/` | A CloudFront Function resolves the index page. CloudFront signs a request to the public copy in a private bucket. No Lambda runs. |
| `/clock/api/time` | API Gateway sends the request to the Go gateway Lambda. The gateway checks the app and invokes its versioned handler. |
| `/s/rsvp/` | The gateway handles redemption, then checks the session and grant on each protected asset or API request. It reads the selected release or invokes the handler. |
| Private `/notes/` | A private node accepts HTTPS on a trusted, online host. It looks up the peer with WhoIs and runs the gateway code locally. This path bypasses CloudFront and API Gateway. |

The two S3 boxes represent prefixes in **one bucket**. The Go gateway box represents shared logic running in two places. Only the CloudFront gateway runs in Lambda. The private node can mount a dedicated host at its root. Public custom domains remain on the [roadmap](../ROADMAP.md).

CloudFront caching is disabled on both origins. Direct S3 public access is blocked. The HTTP API endpoint is reachable over the internet. The gateway checks a secret header supplied by the distribution before dispatch. Rejected requests can still incur costs.

## Mixed access and private management

A single online Go gateway can also listen on the Tailscale node hostname. At `/blog/` the same address works for external readers over Funnel and for authors connecting directly through Tailscale. Only the direct listener resolves the peer with WhoIs. The gateway passes verified roles, an app-scoped account identifier and an optional invitation to the Lambda. The backend checks the role before it saves an article. Anonymous visitors can read the blog.

The management dashboard and API run on a dedicated private Tailscale node on standard HTTPS. The CLI builds locally and sends only the validated output archive. The gateway checks the Tailscale user and app owner before publishing with its own AWS role. An invitation cannot grant deployment rights. See [management](management.md).

## What stays running

CloudFront delivery uses managed services without an always-on application server. Stored files, retained versions, logs, requests and transfer can still cost money. Private apps, Funnel apps and hosted management need the Tailscale host online. Closing the local dashboard has no effect on either delivery path.

## What happens during a deploy

The Go CLI builds locally, stages a version in [S3](s3.md), publishes a Lambda version when needed and updates the current app in DynamoDB. Public CloudFront apps also get a copy under the public prefix. Rollback selects retained files and code while preserving current access and app data. The local dashboard reads through the CLI using its active profile.

## From source to runtime

The CLI, the dashboard and a deployed app have separate build steps. For example, the [clock page](../examples/clock/public/index.html) runs JavaScript in the visitor’s browser. Its [TypeScript API](../examples/clock/api/index.ts) becomes a separate JavaScript file that runs in Lambda.

![Source files, build steps and destinations for Terraform, CloudFront, the dashboard, the CLI, the two Go gateways and a deployed app. The links below follow each row.](images/source-to-runtime.svg)

### Infrastructure as code (IaC)

[Terraform configuration](../infra/terraform/main.tf) in HCL describes shared AWS resources. During [operator setup](setup.md), Terraform provisions those resources and installs the compiled gateway. The JavaScript files beside the Terraform files run at the edge. [CloudFront](../infra/terraform/cdn.tf) runs [routing.js](../infra/terraform/routing.js) on public file requests and optionally [navigation.js](../infra/terraform/navigation.js) on responses to record page visits.

### Building Perchkit

The [Makefile](../Makefile) compiles three Go commands for different machines.

| Build | Output | Where it runs |
| --- | --- | --- |
| [`make cli`](../cmd/perchkit/main.go) | `bin/perchkit`, including the dashboard | The operator runs the CLI locally. [`perchkit dashboard`](../internal/dashboard/server.go) serves the embedded web files on loopback. |
| [`make gateway`](../cmd/gateway/main.go) | Linux ARM64 `bootstrap` inside `bin/gateway.zip` | The gateway Lambda handles internet invitations and API requests. |
| [`make tailnet`](../cmd/tailnet/main.go) | `bin/perchkit-tailnet` | An online Tailscale host handles private requests using the same [Go access checks](../internal/gateway/gateway.go). |

Before Go compiles the CLI, [the dashboard build](../dashboard/package.json) type-checks the React code with `tsc --noEmit`. [Vite](../dashboard/vite.config.ts) writes HTML, JavaScript and CSS to `internal/dashboard/dist`. Go embeds those files in the binary, and the operator’s browser runs the JavaScript. The packaged CLI needs no local Node.js process to serve the dashboard.

### Deploying an app

The [CLI](../internal/deploy/build.go) reads `perchkit.json` if present and runs any configured build locally. Two kinds of output can ship together.

- **Web files** come from the selected output directory. The visitor’s browser renders the HTML and CSS and runs the client JavaScript.
- **Optional API code** starts at `api/index.ts`, `api/index.js` or `api/index.mjs` by default. The CLI uses esbuild to bundle it as CommonJS, zips `index.js` and [publishes a version](../internal/cli/aws.go) of the app Lambda. Node.js runs `index.handler` when the gateway invokes it.

A dry run still prepares these outputs locally. It stops before upload. Use `--no-build` to skip a project’s build command.

### Development tools

The [release script](../scripts/package.sh) packages CLI binaries. [GitHub Actions](../.github/workflows/verify.yml) runs build checks and tests. The [Python invitation check](../scripts/check-invitation.py) is a separate integration test that creates and revokes a real grant on a test deployment. These tools stay outside the app bundle.

## Source map

| Question | Start here |
| --- | --- |
| Which files ship? | [Build and bundle](../internal/deploy/build.go) |
| Where do paths go? | [CloudFront behaviors](../infra/terraform/cdn.tf) and [index rewriting](../infra/terraform/routing.js) |
| Who can visit? | [Gateway checks](../internal/gateway/gateway.go) and [Tailscale listener](../cmd/tailnet/main.go) |
| How does the dashboard sign in? | [Local server](../internal/dashboard/server.go) and [operator guide](dashboard.md) |
| Why this stack? | [Original design decisions and goals](design.md) |

Regenerate the three diagrams on this page with `node scripts/architecture.mts` using Node 24. The [generator](../scripts/architecture.mts) contains all labels, shapes and colors.
