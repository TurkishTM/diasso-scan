# Install

## Go

With Go 1.24 or later:

```
go install github.com/diasso-dev/diasso-scan@latest
```

The binary goes to `$(go env GOPATH)/bin`.

## Release binaries

Linux, macOS and Windows, amd64 and arm64, from the [releases page](https://github.com/diasso-dev/diasso-scan/releases). Check the archive against `checksums.txt`. Set `p` to `darwin_arm64` (Apple silicon), `darwin_amd64` (Intel Mac), `linux_amd64` or `linux_arm64`:

```
v=0.4.0 p=darwin_arm64
curl -sSLO https://github.com/diasso-dev/diasso-scan/releases/download/v$v/diasso-scan_${v}_$p.tar.gz
curl -sSLO https://github.com/diasso-dev/diasso-scan/releases/download/v$v/checksums.txt
shasum -a 256 -c checksums.txt --ignore-missing   # Linux: sha256sum -c --ignore-missing checksums.txt
tar xzf diasso-scan_${v}_$p.tar.gz diasso-scan
./diasso-scan --version
```

Run it as `./diasso-scan PATH`, or move it onto your `PATH`. Run from this folder, the reports go to `./diasso-scan-report`, because `./diasso-scan` is the binary.

On macOS the release binary is not notarized, so Gatekeeper blocks a copy downloaded with a browser. Clear the flag with `xattr -d com.apple.quarantine diasso-scan`, download with `curl` (which sets no flag), or use `go install`.

## GitHub Action

See [github-action.md](github-action.md). For GitLab CI, see [gitlab-ci.md](gitlab-ci.md).

## pre-commit

To run the scan from [pre-commit](https://pre-commit.com), add this to `.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/diasso-dev/diasso-scan
    rev: v0.5.7
    hooks:
      - id: diasso-scan
        args: [--diff, .ai-subprocessors.json, --fail-on-added]   # optional: fail a commit that adds a vendor
```

pre-commit builds the hook with Go, and downloads Go first if you don't have it. The hook scans the whole working tree, including files you haven't staged. It writes the reports to `./diasso-scan/`, so add that folder to `.gitignore` and keep the baseline somewhere else.

## Build from source

```
git clone https://github.com/diasso-dev/diasso-scan
cd diasso-scan && go build .
```

The tool uses the Go standard library only.
