# <img src="favicon.svg" align="left" width="88" alt=""> Perchkit

**Publish a page on your tailnet, share it by invitation, or open it to the internet with Tailscale Funnel.** Perchkit deploys static files and optional Lambda APIs to your AWS account.

[Publish a page](#publish-a-page) · [Choose access](docs/access.md) · [Try a starter](docs/examples.md) · [Set up a gateway](docs/setup.md)

## How it works

Imagine a blog at `apps.example.ts.net/blog/`. A reader opens it from the internet and sees the published articles. As an organizer, you open the same URL from your personal Tailscale device and see **New article** and **Edit article**. The page is public. The app’s Lambda checks your organizer role every time you save.

![Internet readers arrive through Funnel. A direct Tailscale connection can identify an organizer on the same mixed app. A separate node serves private apps.](docs/images/requests.svg)

An operator runs the [gateway](docs/architecture.md) on an always-on host such as a small EC2 instance. Your laptop can go offline after publishing. Static files need no app server. Lambda runs your backend on API requests, and optional DynamoDB records survive deployments.

> **Pre-launch.** Use trusted publishers and test data while evaluating Perchkit. Interfaces, addresses and data formats can change. A single gateway host is a point of failure for every node on it.

## Publish a page

### 1. Install the CLI

Follow the [Linux and macOS installation guide](docs/install.md), then check that the CLI is on your path.

```sh
perchkit --version
```

### 2. Make a page and inspect it locally

Start in a scratch directory. The filename gives the app its name.

```sh
printf '%s\n' '<h1>Field notes</h1>' > field-notes.html
```

```sh
perchkit deploy field-notes.html --access me --dry-run
```

The dry run lists what would ship without uploading files or requiring credentials. It can’t verify a live hostname or AWS permissions. Open the HTML file in your browser to preview it. For a project with a build command, the CLI runs that command locally unless you pass `--no-build`.

### 3. Connect over Tailscale

On a personal Tailscale device, replace the example host with your operator’s private management address. If you already have an AWS operator profile, [choose a separate configuration file](docs/management.md) first.

```sh
perchkit connect admin.example.ts.net
perchkit whoami
```

An administrator grants creation rights in **People**. Creators need no AWS CLI or AWS credentials. If you’re setting up the first gateway, start with [operator setup](docs/setup.md).

### 4. Deploy privately

Choose an unused name. Deploying again under the same name updates that app.

```sh
perchkit deploy field-notes.html --access me
```

Open the returned URL from your Tailscale device. `me` allows the app owner and configured private owners. The private [dashboard](docs/dashboard.md) at the management address shows the app’s audience, activity and releases.

**Set access explicitly on the first deploy.** Delegated creators default to `me`. Direct AWS operators and gateway administrators normally default to `public`. Updates preserve the current audience unless you explicitly change it.

## Choose who can visit

| Goal | Access | What the app can rely on |
| --- | --- | --- |
| Keep a page private | `me`, `team` or `tailnet` | A direct Tailscale connection and the chosen access rule |
| Invite someone outside the tailnet | `link` | Possession of a valid invitation |
| Require both checks | `tailnet-link` | Tailnet access and a valid invitation |
| Publish for everyone | `public` | Anonymous access |
| Let anyone read and selected users write | `mixed` | Optional Tailscale identity, invitation, both or neither. The app checks each action. |

### Send a draft for review

Create a fresh invitation-only page. The base address alone won’t let a reviewer in.

```sh
printf '%s\n' '<h1>Draft for review</h1>' > review.html
perchkit deploy review.html --access link
```

```sh
perchkit share review --expires 7d
```

Send the secret URL privately. Anyone with a forwarded copy can use it. The link opens the app directly and starts a session of up to 12 hours. Links with a session limit ask guests to confirm first. See [expiry, revocation and reply limits](docs/access.md#what-expires).

### Add an API or save answers

From the repository root, try the [clock](examples/clock) with a prebuilt frontend and one TypeScript handler.

```sh
perchkit deploy examples/clock --name team-clock --access tailnet
```

The page calls `./api/time` from the same origin. Perchkit routes that request to the [app Lambda](examples/clock/api/index.ts). Use the [starter guide](docs/examples.md) to build a React app, greet a guest by name, edit Markdown articles or collect one reply per invitation.

## Decide which apps can share a hostname

![Paths on one hostname share a browser origin. A dedicated hostname separates the browser, while AWS permissions control backend access.](docs/images/visitors.svg)

Shared paths work well for trusted mockups and small artifacts. A script on one path can call another app’s API as the visitor. A bug in a blog could expose a birthday guest list when the organizer visits the blog.

**Reserve a hostname for an app with sensitive data or privileged actions.** An administrator can select a second Funnel node with `--host events`. It still serves apps by path, so keep unrelated apps off that hostname. A private node can also serve one app at its root.

Each hostname has its own Tailscale node. Several nodes can share one machine and its AWS permissions. Keep the dashboard on a separate private hostname. [Review the security boundaries](docs/architecture.md#security-boundaries) before granting publishing access.

## Where to go next

- [Build an app](docs/apps.md) · [Examples and SDK](docs/examples.md) · [Visitor access](docs/access.md)
- [Manage publishers and use the API](docs/management.md) · [Dashboard](docs/dashboard.md) · [CLI skill](skills/perchkit/SKILL.md)
- [Architecture and costs](docs/architecture.md) · [AWS and Tailscale setup](docs/setup.md) · [Roadmap](ROADMAP.md)

[Apache-2.0](LICENSE)
