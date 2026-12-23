# Contributing to Diasso Scan

Thanks for helping. The most useful contributions are small and come with evidence: a vendor the scan missed, a finding that is wrong, or a new vendor rule with a test.

## Report a miss or a false finding

Just open an issue with the ["A row is wrong or missing"](https://github.com/diasso-dev/diasso-scan/issues/new?template=wrong-row.yml) form, so we can fix it. Include:

- a public repo and commit where it happens (or a minimal snippet that reproduces it),
- what the scan reported and what it should have reported,
- the `diasso-scan --version` output.

Never paste API keys, `.env` values or private code into an issue. If a report leaked something it should not have, that is a security bug: follow [SECURITY.md](SECURITY.md) instead of opening a public issue.

## Add a vendor

Vendors live in one table, `providers` in [`internal/scanner/rules.go`](internal/scanner/rules.go). A new vendor is one entry:

```go
{ID: "example", Name: "Example AI", Kind: "llm",
	Py:    []string{"example_ai"},              // python module prefixes
	NPM:   []string{"@example/ai"},             // exact npm package names
	Env:   []string{"EXAMPLE_API_KEY"},         // env var names
	Hosts: []string{`api\.example\.ai`},        // anchored host regexes
	Calls: []string{`\bExampleClient\(`}},      // vendor-specific constructors
```

Kinds: `llm`, `web` (search and page-reading APIs), `vector-db`, `observability`, `framework` (libraries, not subprocessors) and `self-hosted`.

The vendor table in the README is generated from this list. After adding a vendor, refresh it with `SCANNER_UPDATE_README=1 go test ./internal/scanner -run TestReadmeVendorTable`; CI fails while they differ.

Every rule needs a test. Copy a case from `internal/scanner/regress5_test.go`: a few lines of fake source that call the vendor, and the tier you expect (`TierCalled` when product code builds a client or sends a request). Add a second case for a mention that must *not* count, if the vendor's name or host is easy to confuse. Use fake keys only.

If the vendor's host is in `nonAIHostRe` in `scan.go` (search APIs are listed there so they are not reported as unknown AI endpoints), remove it from that list in the same change.

## Build and test

Go 1.24 or later.

```
go vet ./...
go test ./...
```

CI runs `go test -race ./...` as well. The race detector needs cgo, so if it won't run on your machine, plain `go test ./...` is enough and CI covers the rest. CI also runs gitleaks over the history. Keep the tool stdlib-only: no new dependencies.

To see what your change does on a real project, run your build against it:

```
go run . /path/to/some/repo --out /tmp/scan
```

and read `/tmp/scan/AI-SUBPROCESSORS.md`.

## Picking an issue

Issues labelled [good first issue](https://github.com/diasso-dev/diasso-scan/labels/good%20first%20issue) have a repro and point at the function to change. Leave a comment before you start so two people don't take the same one, and check that no open PR already covers it.

## Reviews

We reply to issues and PRs the same day. On a first PR from a fork, GitHub holds the CI run until a maintainer approves it, so the checks may show as waiting for a few hours. That's a GitHub setting, nothing wrong with the PR.

## Pull requests

- One change per pull request, with a test that fails without it.
- Update `CHANGELOG.md` under "Unreleased".
- Plain wording in reports and docs: say what the code shows and what it can't show.

By contributing you agree that your contribution is licensed under the MIT license of this repository.
