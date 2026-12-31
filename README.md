# <img src="favicon.svg" align="left" width="88" alt=""> Perchkit

**Deploy sites and apps to AWS from a single CLI binary.** &ensp; [Get started](docs/install.md) · [Agent skill](skills/perchkit/SKILL.md) · [Dashboard](docs/dashboard.md)

Set up Perchkit once in your AWS account. Each deploy gives you a stable URL, with CloudFront serving static files from S3 and Lambda running your API if you have one.

| [A static page](examples/welcome) | [A page with an API](examples/clock) | [An invitation with RSVP](examples/rsvp) |
| --- | --- | --- |
| [![Illustrated welcome page](docs/images/welcome.png)](docs/images/welcome.png) | [![Clock using Lambda time](docs/images/clock.png)](docs/images/clock.png) | [![Garden supper invitation](docs/images/rsvp.png)](docs/images/rsvp.png) |

## Try it locally

Install the [CLI](docs/install.md) on Linux or macOS. The local preview needs no AWS credentials.

```sh
curl -fsSLo install-perchkit.sh https://raw.githubusercontent.com/YlanAllouche/perchkit/v0.1.0/install.sh
sh install-perchkit.sh
export PATH="$HOME/.local/bin:$PATH"

mkdir hello-perch
echo '<h1>Hello from Perchkit</h1>' > hello-perch/index.html
perchkit deploy hello-perch --dry-run
```

## Publish your first site

One operator [sets up the platform](docs/setup.md) and configures an AWS profile. Then deploy from your project and open the dashboard.

```sh
perchkit doctor
perchkit deploy hello-perch
perchkit dashboard
```

**New apps are public by default.** Use `--access link` on the first deploy for [revocable invitations](docs/access.md). Choose `--access me` for owner-only access with a configured Tailscale host. Updates preserve the existing audience. Only share a hostname between apps you trust with the same browser origin.

## From a build folder or a conversation

Already have a site in `dist`? Run `perchkit deploy ./dist --name my-app`. Repeat the command to update the same URL. With the [Perchkit skill](skills/perchkit/SKILL.md) configured in your coding agent, you can also ask in plain language.

> Hey Claude, perch this app as `my-app` and send me the URL.

## How it works

![CloudFront sends file requests to S3 and API requests to Lambda](docs/images/overview.svg)

Each site gets a path on one CloudFront address. Static files come from a private S3 bucket. Add `api/index.ts` and the CLI packages a Lambda for requests under `./api/`. The internet routes need no always-on server. [Follow a request through AWS and Tailscale →](docs/architecture.md)

## See what’s live

The CLI serves a local, read-only dashboard. Check who can visit each app, inspect releases and review recent requests. The example below uses sample data.

[![Perchkit operator dashboard with four sample apps](docs/images/dashboard.png)](docs/dashboard.md)

[Phone view](docs/images/phone.png) · [Activity](docs/images/activity.png) · [Invitations](docs/images/shares.png)

## Guides

| I want to… | Start here |
| --- | --- |
| Install the CLI or skill | [First run](docs/install.md) · [Releases](https://github.com/YlanAllouche/perchkit/releases) |
| Bring my own app | [Build and operate an app](docs/apps.md) · [Examples](examples) |
| Invite guests and collect answers | [Access modes and RSVP](docs/access.md) |
| See requests and devices | [Dashboard and sign-in](docs/dashboard.md) |
| Run a platform | [AWS and Tailscale setup](docs/setup.md) · [S3 operations](docs/s3.md) |
| Understand the design | [Architecture diagrams](docs/architecture.md) · [Decision record](docs/design.md) · [Roadmap](ROADMAP.md) |

[Apache-2.0](LICENSE)
