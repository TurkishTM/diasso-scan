#!/bin/sh
# Starts the diasso-scan binary for this OS and CPU (macOS and Linux; Windows
# runs the .exe directly, see manifest.json).
d=$(dirname "$0")
os=$(uname -s | tr '[:upper:]' '[:lower:]')
case $(uname -m) in
  x86_64 | amd64) arch=amd64 ;;
  aarch64 | arm64) arch=arm64 ;;
  *) echo "diasso-scan: no build for $(uname -m)" >&2; exit 1 ;;
esac
bin="$d/diasso-scan-$os-$arch"
[ -x "$bin" ] || chmod +x "$bin"
exec "$bin" "$@"
