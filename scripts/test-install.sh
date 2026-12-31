#!/bin/sh
# Exercise the network and platform boundaries with local fixtures only.
set -eu
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export PATH="$tmp:$PATH" PERCHKIT_INSTALL_DIR="$tmp/destination with spaces"
cat > "$tmp/curl" <<'SH'
#!/bin/sh
while [ "$1" != '-o' ]; do shift; done
case "$3" in
  */v0.4.0/SHA256SUMS) echo 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  perchkit-darwin-arm64' > "$2" ;;
  */v0.4.0/perchkit-darwin-arm64) printf %s "${PAYLOAD:-abc}" > "$2" ;;
  *) exit 1 ;;
esac
SH
cat > "$tmp/uname" <<'SH'
#!/bin/sh
case "$1" in
  -s) echo Darwin ;;
  -m) echo arm64 ;;
esac
SH
chmod +x "$tmp/curl" "$tmp/uname"
sh install.sh
test -x "$PERCHKIT_INSTALL_DIR/perchkit"
if PAYLOAD=wrong sh install.sh; then exit 1; fi
test "$(cat "$PERCHKIT_INSTALL_DIR/perchkit")" = abc
test "$(ls -A "$PERCHKIT_INSTALL_DIR")" = perchkit
