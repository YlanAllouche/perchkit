#!/bin/sh
# Run after make dashboard, from the root of a clean checkout.
set -eu
version=${1:?usage: scripts/package.sh vX.Y.Z}
printf '%s\n' "$version" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || exit 2
test -s internal/dashboard/dist/index.html || { echo 'Run make dashboard first' >&2; exit 1; }
out=bin/release
mkdir -p "$out"
cd "$out"
: > SHA256SUMS.tmp
for os in linux darwin; do
  for arch in amd64 arm64; do
    name=perchkit-$os-$arch
    echo "Building $name"
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.version=$version" -o "$name" ../../cmd/perchkit
    if command -v sha256sum >/dev/null; then
      sha256sum "$name" >> SHA256SUMS.tmp
    else
      shasum -a 256 "$name" >> SHA256SUMS.tmp
    fi
  done
done
mv SHA256SUMS.tmp SHA256SUMS
