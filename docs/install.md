# Install

## Go

With Go 1.24 or later:

```
go install github.com/diasso-dev/ai-inventory@latest
```

The binary goes to `$(go env GOPATH)/bin`.

## Release binaries

Linux, macOS and Windows, amd64 and arm64, from the [releases page](https://github.com/diasso-dev/ai-inventory/releases). Check the archive against `checksums.txt`. Set `p` to `darwin_arm64` (Apple silicon), `darwin_amd64` (Intel Mac), `linux_amd64` or `linux_arm64`:

```
v=0.2.1 p=darwin_arm64
curl -sSLO https://github.com/diasso-dev/ai-inventory/releases/download/v$v/ai-inventory_${v}_$p.tar.gz
curl -sSLO https://github.com/diasso-dev/ai-inventory/releases/download/v$v/checksums.txt
shasum -a 256 -c checksums.txt --ignore-missing   # Linux: sha256sum -c --ignore-missing checksums.txt
tar xzf ai-inventory_${v}_$p.tar.gz ai-inventory
./ai-inventory --version
```

Run it as `./ai-inventory PATH`, or move it onto your `PATH`. Run from this folder, the reports go to `./ai-inventory-report`, because `./ai-inventory` is the binary.

On macOS the release binary is not notarized, so Gatekeeper blocks a copy downloaded with a browser. Clear the flag with `xattr -d com.apple.quarantine ai-inventory`, download with `curl` (which sets no flag), or use `go install`.

## GitHub Action

See [github-action.md](github-action.md).

## Build from source

```
git clone https://github.com/diasso-dev/ai-inventory
cd ai-inventory && go build .
```

The tool uses the Go standard library only.
