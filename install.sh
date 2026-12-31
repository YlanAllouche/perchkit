#!/bin/sh
# Downloads a release from GitHub. No sudo, AWS access or shell profile edits.
set -eu

main() {
  version=${PERCHKIT_VERSION:-v0.1.0}
  dest=${PERCHKIT_INSTALL_DIR:-"$HOME/.local/bin"}
  case "$version" in
    *[!v0-9.]*|'') echo 'Expected a version like v0.1.0' >&2; exit 2 ;;
  esac
  printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || exit 2
  case "$(uname -s)" in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) echo 'Supported systems are macOS and Linux' >&2; exit 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) echo 'Supported CPUs are x86-64 and ARM64' >&2; exit 1 ;;
  esac

  asset=perchkit-$os-$arch
  base=https://github.com/YlanAllouche/perchkit/releases/download/$version
  mkdir -p "$dest"
  tmp=$(mktemp -d "$dest/.perchkit.XXXXXXXX")
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  for file in SHA256SUMS "$asset"; do
    curl -fsSL --proto '=https' --proto-redir '=https' --retry 2 -o "$tmp/$file" "$base/$file"
  done
  expected=$(awk -v name="$asset" '$2 == name {print $1}' "$tmp/SHA256SUMS")
  if command -v sha256sum >/dev/null; then
    actual=$(sha256sum < "$tmp/$asset")
  else
    actual=$(shasum -a 256 < "$tmp/$asset")
  fi
  if [ -z "$expected" ] || [ "$expected" != "${actual%% *}" ]; then
    echo "Checksum mismatch for $asset" >&2
    exit 1
  fi
  test ! -d "$dest/perchkit" || { echo 'Destination is a directory' >&2; exit 1; }
  chmod 755 "$tmp/$asset"
  mv -f "$tmp/$asset" "$dest/perchkit"
  printf 'Installed Perchkit %s in %s\n' "$version" "$dest"
  case ":$PATH:" in
    *":$dest:"*) ;;
    *) printf 'Add %s to your PATH to run perchkit.\n' "$dest" ;;
  esac
}

main
