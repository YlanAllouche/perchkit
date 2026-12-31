# <img src="favicon.svg" align="left" width="88" alt=""> Perchkit

**Deploy static sites and Lambda apps to AWS from one CLI binary. Give private apps their own Tailscale hostnames.**

## How it works

An operator [sets up Perchkit](docs/setup.md) once in AWS. Deploy an HTML file or a prebuilt site and the CLI prints its URL. Deploy again under the same name to update the app. Add a Lambda API when you need server-side logic.

With the standard operator profile, **new apps are public by default**. Share a public URL, issue a revocable [invite link](docs/access.md), or restrict access to Tailscale. Updates keep the existing audience unless you change it.

<picture>
  <source media="(max-width: 635px)" srcset="docs/images/visitors-phone.svg">
  <img src="docs/images/visitors.svg" alt="CloudFront serves public pages and invitation links. An online Tailscale host checks private access, optionally requiring an invitation too. A private app can use a shared path or a dedicated hostname.">
</picture>

With Funnel configured, public pages and invitation links use the [Tailscale gateway](docs/setup.md#optional-tailnet-gateway) at `https://apps.example.ts.net/name/`. Without Funnel, the AWS deployment uses CloudFront as shown above. Private apps use a private Tailscale node. Each hostname gets a separate `tsnet` node. Apps like `/random/` and `/artifact/` can share one hostname. Only share a hostname between mutually trusted apps.

## Publish a page

Use a local AWS operator profile or [connect over Tailscale](#connect-over-tailscale) without AWS credentials.

### 1. Install the CLI

On Linux or macOS, download and run the [installer](docs/install.md).

```sh
curl -fsSLo install-perchkit.sh https://raw.githubusercontent.com/YlanAllouche/perchkit/v0.4.0/install.sh
sh install-perchkit.sh
export PATH="$HOME/.local/bin:$PATH"
```

### 2. Create a page

The filename sets the app name. Use a fresh name for each example to avoid replacing an existing app.

```sh
printf '%s\n' '<h1>Hello from Perchkit</h1>' > hello-perch.html
```

### 3. Check what will ship

```sh
perchkit deploy hello-perch.html --dry-run
```

A dry run lists files locally without uploading them or starting a server. Open `hello-perch.html` in your browser to preview it. Use `--no-build` to skip project build commands.

### 4. Publish

Once you [configure your profile and sign in to AWS](docs/install.md#publish), check your connection and publish the page for anyone to read.

```sh
perchkit doctor
perchkit deploy hello-perch.html --access public
```

Open the URL ending in `/hello-perch/`. Edit the file and repeat the deploy command to update the same URL.

## Common use cases

### Send a draft for review

Start with a new app so the draft is invitation-only from the first deploy.

```sh
printf '%s\n' '<h1>Proposal for review</h1>' > draft.html
perchkit deploy draft.html --access link
perchkit share draft --expires 7d
```

Send the URL printed by `share`. Anyone with a copy can open it for seven days unless you [revoke it](docs/access.md) sooner.

### Keep notes on Tailscale

Create a page and choose one of the two Tailscale addresses below.

```sh
printf '%s\n' '<h1>Team notes</h1>' > notes.html
```

**Shared hostname** — Serve the page at `/notes/` alongside other private apps.

```sh
perchkit deploy notes.html --access tailnet
```

**Dedicated hostname** — Serve the page at `/` on its own hostname. Your operator must first map the private `notes` node to the `notes` app.

```sh
perchkit deploy notes.html --access tailnet --host notes
```

Or ask Claude with the [Perchkit skill](skills/perchkit/SKILL.md) enabled.

> Hey Claude, perch `notes.html` on Tailscale only. Use the dedicated `notes` hostname and send me the URL.

### Add a live clock with a Lambda API

From the root of this repository, deploy the [clock example](examples/clock) under an unused name.

```sh
perchkit deploy examples/clock --name demo-clock --access public
```

Open the URL ending in `/demo-clock/` and click **Check again**. The page calls `./api/time` to get the current time from [a Lambda handler](examples/clock/api/index.ts). Only the API request runs your handler.

### Collect dinner RSVPs

Have the operator [enable app data](docs/setup.md) for an unused name such as `demo-rsvp`. From the repository root, deploy the [RSVP example](examples/rsvp) and issue a separate invitation for each guest.

```sh
perchkit deploy examples/rsvp --name demo-rsvp --access link
perchkit share demo-rsvp --recipient guest-1 --expires 7d
```

The example saves one answer per invitation in DynamoDB. Anyone with the same valid link can reopen the saved answer. App data persists by default, even after the invitation expires.

## What runs on AWS?

The Funnel gateway reads each release directly from storage and calls the app Lambda for API requests. In the AWS-only setup shown below, CloudFront serves public files directly and sends invitations and API calls to the gateway Lambda. Private requests go through your Tailscale host. The diagram uses the clock’s default name, `clock`.

<picture>
  <source media="(max-width: 635px)" srcset="docs/images/requests-phone.svg">
  <img src="docs/images/requests.svg" alt="Public files need no Lambda. The internet gateway or the private host serves protected files and invokes the app Lambda for authorized API calls. The browser loads /clock/ and then requests /clock/api/time. The handler receives /api/time.">
</picture>

[Follow a request through AWS and Tailscale](docs/architecture.md) · [What stays running](docs/architecture.md#what-stays-running) · [From source to runtime](docs/architecture.md#from-source-to-runtime)

## Connect over Tailscale

Install the CLI above and follow the [creator guide](docs/management.md).

On a personal Tailscale device, set `MANAGEMENT_HOST` to the private dashboard and API address supplied by your operator, such as `perch-admin.example.ts.net`. If you have an operator profile, point `PERCHKIT_CONFIG` at a new file first.

```sh
perchkit connect "$MANAGEMENT_HOST"
perchkit whoami
```

The private dashboard uses the same address. Use **People** to register creators and **Shares** on an invitation-enabled app to issue a personalized link.

The gateway uses the operator’s AWS IAM role, so creators need no AWS credentials. Admins grant creation rights to trusted users and can manage every app. Delegated creators own their apps, which default to private access (`me`).

**Mixed access is internet-facing.** With Funnel enabled, `--access mixed` serves public files at `/slug/` on one shared hostname. Direct Tailscale visitors can use the same URL with their Tailscale identity. Enforce permissions in the app’s API. Management stays private. For private access that also requires an invitation, use `tailnet-link`.

### Start from an example

The [React + Vite starter](examples/react) pairs a static page with a Lambda time API. It needs no server-side rendering. From the repository root, create a project with Node.js 24 or later.

```sh
node examples/create.mjs react demo-react
npm --prefix demo-react ci
```

Build locally and inspect the files.

```sh
perchkit deploy demo-react --access me --dry-run
```

With permission to create apps, deploy the same build on the shared private host.

```sh
perchkit deploy demo-react --access me --no-build
```

Try the [invitation](examples/invite) for a guest greeting with `--display-name Alex`. Use the [blog](examples/blog) for public reading and organizer-only Markdown editing, or the [birthday app](examples/birthday) for one reply per invitation. Both use mixed access and need app data permissions. See the [example guide](docs/examples.md) and optional [JS/TS SDK](sdk/) for identity, forms and records.

## Guides

[Install](docs/install.md) · [Build an app](docs/apps.md) · [Access and invitations](docs/access.md) · [Dashboard](docs/dashboard.md) · [AWS and Tailscale setup](docs/setup.md) · [Agent guide](llms.txt) · [Roadmap](ROADMAP.md)

[Apache-2.0](LICENSE)
