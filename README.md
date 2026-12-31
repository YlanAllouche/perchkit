# <img src="favicon.svg" align="left" width="88" alt=""> Perchkit

**Deploy static sites and Lambda apps to AWS from one CLI binary. Give private apps their own Tailscale hostnames.**

## How it works

[Set up Perchkit](docs/setup.md) once in your AWS account. Deploy an HTML file or a folder and the CLI prints its URL. Deploy again under the same name to update the app.

**New apps are public by default** unless your profile overrides it. Share a public URL, issue a revocable [invite link](docs/access.md), or restrict access to Tailscale. Updates keep the existing audience unless you change it.

<picture>
  <source media="(max-width: 635px)" srcset="docs/images/visitors-phone.svg">
  <img src="docs/images/visitors.svg" alt="CloudFront serves public pages and invitation links. An online Tailscale host checks private access, optionally requiring an invitation too. A private app can use a shared path or a dedicated hostname.">
</picture>

Public apps share a CloudFront hostname. Only put apps you trust together on the same browser origin. Private apps need a [Tailscale gateway](docs/setup.md#optional-tailnet-gateway) that stays online.

## Publish a page

### 1. Install the CLI

On Linux or macOS, download and run the [installer](docs/install.md).

```sh
curl -fsSLo install-perchkit.sh https://raw.githubusercontent.com/YlanAllouche/perchkit/v0.1.0/install.sh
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

The dry run lists the files locally without AWS credentials. It uploads nothing and starts no preview server. To see this page, open `hello-perch.html` in your browser. For projects with a build command, add `--no-build` to skip it.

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

**Dedicated hostname** — Serve the page at `/` on its own hostname. Your operator must first map the `notes` Tailscale Service to the `notes` app.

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

## What runs on AWS?

CloudFront serves public files directly. Perchkit’s gateway runs in Lambda for internet invitations and API calls, and on your Tailscale host for private requests. The diagram uses the clock’s default name, `clock`.

<picture>
  <source media="(max-width: 635px)" srcset="docs/images/requests-phone.svg">
  <img src="docs/images/requests.svg" alt="Public files need no Lambda. The internet gateway or the private host serves protected files and invokes the app Lambda for authorized API calls. The browser loads /clock/ and then requests /clock/api/time. The handler receives /api/time.">
</picture>

[Follow a request through AWS and Tailscale](docs/architecture.md) · [What stays running](docs/architecture.md#what-stays-running) · [From source to runtime](docs/architecture.md#from-source-to-runtime)

## Guides

[Install](docs/install.md) · [Build an app](docs/apps.md) · [Access and invitations](docs/access.md) · [Local dashboard](docs/dashboard.md) · [AWS and Tailscale setup](docs/setup.md)

[Apache-2.0](LICENSE)
