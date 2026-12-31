#!/bin/sh
# Rebuild the root icon from the two approved SVGs with librsvg and ImageMagick.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
set --
for size in 256 128 64 48 32 24 20 16; do
  src=favicon.svg
  if [ "$size" -le 20 ]; then src=favicon-small.svg; fi
  rsvg-convert -w "$size" -h "$size" "$src" -o "$tmp/$size.png"
  set -- "$@" "$tmp/$size.png"
done
magick "$@" -depth 8 favicon.ico
