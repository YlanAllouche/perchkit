# Install Perchkit

The CLI includes the dashboard. You can preview a deployment on a laptop without an AWS account. Publishing requires a configured [platform](setup.md) and an operator identity. Installing the CLI does not create cloud resources or change your shell profile.

## Linux and macOS

On x86-64 and ARM64, download the installer and inspect it before running it.

```sh
curl -fsSLo install-perchkit.sh https://raw.githubusercontent.com/YlanAllouche/perchkit/v0.1.0/install.sh
cat install-perchkit.sh
sh install-perchkit.sh
export PATH="$HOME/.local/bin:$PATH"
perchkit --version
```

The installer uses curl and either sha256sum or shasum. It checks the binary against SHA256SUMS from the same [GitHub release](https://github.com/YlanAllouche/perchkit/releases/tag/v0.1.0) before replacing an existing CLI. This detects corrupt downloads. You still trust the publisher and GitHub. Set `PERCHKIT_INSTALL_DIR` to choose a different directory. No sudo is needed. To uninstall, remove the binary from that directory. Your profile and deployments remain.

For a manual install, download the matching binary and SHA256SUMS from the release. Verify the file, then install it as `perchkit` in a directory on your PATH. From source, run `make cli` to build `bin/perchkit` with the web UI embedded. A plain Go build from a fresh checkout omits the UI.

## Try a local preview

```sh
mkdir hello-perch
printf '%s\n' '<h1>It works.</h1>' > hello-perch/index.html
perchkit deploy hello-perch --dry-run
```

Review the files and name. An empty access field uses the configured default for a new app. A build command in a project runs locally even during a dry run. Use trusted projects or pass `--no-build`.

## Publish

If you manage a new platform, start with [operator setup](setup.md). If a platform already exists, obtain its profile privately and sign in with the configured AWS identity. Only trusted operators should have this role. Run these commands from the parent of the example directory.

```sh
perchkit init --config-file profile.json
perchkit doctor
perchkit deploy hello-perch --access public
perchkit dashboard
```

The deployment prints the public address. Repeating the deploy updates that path. The dashboard prints a private local address that stops working when you stop the process.

## Optional agent skill

From a trusted checkout of the same release, install the [skill](../skills/perchkit/SKILL.md) separately for Codex.

```sh
mkdir -p "$HOME/.codex/skills"
cp -R skills/perchkit "$HOME/.codex/skills/"
```

Restart your agent session. In a project, ask it to “Perch it” or “Perch it with an invite link”. Review what will be published before sharing a URL.

## Maintainer release checklist

From a clean release checkout, set the default version in [install.sh](../install.sh) and update the pinned examples and [installer test](../scripts/test-install.sh). Run `make dashboard test` and `scripts/package.sh vX.Y.Z` on Linux or macOS. Verify the four binaries in `bin/release` against SHA256SUMS. Test the native binary with `--version`, a dry run and the dashboard. Publish the four binaries and checksum file together on the corresponding GitHub release. Test a fresh install into a temporary directory before announcing the release.
