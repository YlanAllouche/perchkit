# Install Perchkit

The CLI includes the dashboard. You can inspect deployment files locally without an AWS account. Publishing requires a configured [platform](setup.md) and either an operator identity or a [private gateway connection](management.md). Installing the CLI does not create cloud resources or change your shell profile.

## Linux and macOS

On x86-64 and ARM64, download the installer and inspect it before running it.

```sh
curl -fsSLo install-perchkit.sh https://raw.githubusercontent.com/YlanAllouche/perchkit/v0.5.0/install.sh
cat install-perchkit.sh
sh install-perchkit.sh
export PATH="$HOME/.local/bin:$PATH"
perchkit --version
```

The installer uses curl and either sha256sum or shasum. It checks the binary against SHA256SUMS from the same [GitHub release](https://github.com/YlanAllouche/perchkit/releases/tag/v0.5.0) before replacing an existing CLI. This detects corrupt downloads. You still trust the publisher and GitHub. Set `PERCHKIT_INSTALL_DIR` to choose a different directory. No sudo is needed. To uninstall, remove the binary from that directory. Your profile and deployments remain.

For a manual install, download the matching binary and SHA256SUMS from the release. Verify the file, then install it as `perchkit` in a directory on your PATH. From source, run `make cli` to build `bin/perchkit` with the web UI embedded. A plain Go build from a fresh checkout omits the UI.

## Check what will ship

Create a single HTML page.

```sh
printf '%s\n' '<h1>It works.</h1>' > hello-perch.html
```

Inspect the deployment locally.

```sh
perchkit deploy hello-perch.html --dry-run
```

The dry run prints the app name and file list. It starts no preview server. Open `hello-perch.html` in your browser to see the page.

An empty access field uses the configured default for a new app. A build command in a project runs locally even during a dry run. Use trusted projects or pass `--no-build`.

## Publish

**Creators** can publish without installing the AWS CLI or creating an AWS account. On a personal Tailscale device, connect to the private address supplied by your administrator. See [creator access](management.md) if you already use an operator profile.

```sh
perchkit connect admin.example.ts.net
perchkit whoami
```

Once your administrator grants access, you can deploy. Delegated creators default to private. Admins normally default to public. Use `--access public` to publish to the internet.

**Operators** can use AWS directly. If you manage a new platform, start with [operator setup](setup.md). If a platform already exists, obtain its profile privately and sign in with the configured AWS identity. Only trusted operators should have this role. If you have a profile file, install it and check your connection.

```sh
perchkit init --config-file profile.json
perchkit doctor
```

From the directory containing `hello-perch.html`, publish under an unused app name.

```sh
perchkit deploy hello-perch.html --access public
```

The deployment prints the public address. Repeating the deploy updates that path. Run [`perchkit dashboard`](dashboard.md) to inspect deployments at a local address that works while the process is running.

## Optional agent skill

From a trusted checkout of the same release, install the [skill](../skills/perchkit/SKILL.md) separately for Codex.

```sh
mkdir -p "$HOME/.codex/skills"
cp -R skills/perchkit "$HOME/.codex/skills/"
```

Restart your agent session. In a project, ask it to “Perch it” or “Perch it with an invite link”. Review what will be published before sharing a URL.

### Keep local node choices private

The skill can read an optional `NODES.md` next to the active CLI profile, usually `~/.config/perchkit/NODES.md` on Linux. For a custom `PERCHKIT_CONFIG`, put it in the same directory as that file. Keep the guide outside the skill directory so replacing the skill leaves your setup intact.

Record the management hostname, which node handles public artifacts, where private documents belong, which nodes are reserved for trusted apps and where to find starters. Update the guide after verifying an approved routing change. Skip credentials, invitation links and personal records. These notes help an agent choose a destination. The gateway still enforces permissions.

## Maintainer release checklist

From a clean release checkout, set the default version in [install.sh](../install.sh) and update the pinned examples and [installer test](../scripts/test-install.sh). Run `make dashboard test` and `scripts/package.sh vX.Y.Z` on Linux or macOS. Verify the four binaries in `bin/release` against SHA256SUMS. Test the native binary with `--version`, a dry run and the dashboard. Publish the four binaries and checksum file together on the corresponding GitHub release. Test a fresh install into a temporary directory before announcing the release.
