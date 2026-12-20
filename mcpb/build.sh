#!/bin/sh
# Builds dist/diasso-scan-VERSION.mcpb (an MCP bundle for Claude Desktop and
# the MCP Registry) from the binaries goreleaser left in dist/.
# Usage: sh mcpb/build.sh 0.5.0
set -eu
v=$1
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
tmp=$(mktemp -d)
mkdir -p "$tmp/server"
jq -r '.[] | select(.type == "Binary") | "\(.goos) \(.goarch) \(.path)"' "$root/dist/artifacts.json" |
  while read -r os arch path; do
    ext=""
    [ "$os" = windows ] && ext=.exe
    cp "$root/$path" "$tmp/server/diasso-scan-$os-$arch$ext"
    chmod +x "$tmp/server/diasso-scan-$os-$arch$ext"
  done
test -f "$tmp/server/diasso-scan-windows-amd64.exe"
cp "$here/run.sh" "$tmp/server/run.sh"
cp "$root/LICENSE" "$tmp/LICENSE"
cp "$here/icon.png" "$tmp/icon.png"
sed "s/\"version\": \"0.0.0\"/\"version\": \"$v\"/" "$here/manifest.json" > "$tmp/manifest.json"
grep -q "\"version\": \"$v\"" "$tmp/manifest.json"
out="$root/dist/diasso-scan-$v.mcpb"
rm -f "$out"
(cd "$tmp" && zip -qrX "$out" manifest.json icon.png LICENSE server)
rm -rf "$tmp"
echo "$out"
