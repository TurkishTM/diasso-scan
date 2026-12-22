# GitHub Action

The Action builds Diasso Scan from this repository inside your runner and scans your checkout there. Nothing leaves the runner except the build artifact it uploads to your own workflow run.

```yaml
name: diasso-scan
on:
  pull_request:
  push:
    branches: [main]
jobs:
  diasso-scan:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v7
        with:
          persist-credentials: false
      - uses: diasso-dev/diasso-scan@v0.5.2
        with:
          previous: .github/ai-subprocessors.json   # optional: a committed baseline
          fail-on-added: "true"                     # optional: fail a PR that adds a vendor
```

## Inputs

| Input | Default | What it does |
|---|---|---|
| `path` | `.` | Folder to scan, relative to the workspace. |
| `out` | `$RUNNER_TEMP/diasso-scan` | Report folder. Outside the checkout by default, so a committed symlink can't redirect it. |
| `previous` | none | Repo path of a committed `ai-subprocessors.json` baseline. |
| `fail-on-added` | `false` | With `previous`: fail the job when a vendor is added. |
| `require-baseline` | `false` | With `previous`: fail when the baseline file doesn't exist yet. |
| `artifact-name` | `ai-subprocessors` | Name of the uploaded artifact. |

## What it does

- The reports upload as the `ai-subprocessors` build artifact. The step summary shows vendor names and model ids only.
- On pull requests the Action reads `previous` from the base branch, so a PR can't add a vendor and update the baseline in the same change. It uses `git show` when the base branch is fetched, otherwise the GitHub API with the job token (`contents: read` is enough).
- With no baseline yet, it prints a notice and runs without `--diff`. To start the change log, run `diasso-scan . --out /tmp/aiinv && cp /tmp/aiinv/ai-subprocessors.json .github/` and commit the file.
- It refuses to write reports through a symlink.

## What the gate can't catch

The gate catches honest changes. Someone with commit access can hide a vendor from it: a file over 512 KB (a JSON or YAML file over 256 KB), a line over 2,000 characters, a `vendor/` folder, or an edit to the workflow. A source file with more than one NUL byte per 4 KB is skipped as binary, and an unreadable file is skipped too; both are counted in the report header and listed in `truncated`, so check that list. Protect `.github/workflows/` and the baseline file with CODEOWNERS.

A live example runs on [diasso-dev/notes-ai-demo](https://github.com/diasso-dev/notes-ai-demo/actions).
