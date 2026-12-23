# Usage

```
diasso-scan [PATH] [--out DIR] [--repo NAME] [--commit SHA] [--ignore GLOB]
             [--diff previous/ai-subprocessors.json [--fail-on-added]]
diasso-scan mcp [DIR...]
diasso-scan --version
```

PATH is a local checkout (default: the current directory), not a URL. Flags may come before or after it.

| Flag | Default | What it does |
|---|---|---|
| `--out DIR` | `diasso-scan` | Folder for the reports. If `./diasso-scan` is a file (the downloaded binary), the default becomes `diasso-scan-report` and the tool says so. A report folder inside the scanned repo is never scanned itself. |
| `--repo NAME` | folder name | Repository name shown in the reports. Give it as `github.com/owner/name` with `--commit` and each evidence line in the Markdown reports links to that line at that commit. The GitHub Action does this for you. |
| `--commit SHA` | none | Commit recorded in the reports. |
| `--ignore GLOB` | none | Skip repo-relative paths matching a shell glob (`path.Match`; a matching folder skips its subtree). Repeatable and comma-separated. Paths use `/`; a `\` is read as `/`, so `app\api\*` works too. |
| `--diff FILE` | none | A previous `ai-subprocessors.json`. Also writes `ai-subprocessors-changes.md`. |
| `--fail-on-added` | off | With `--diff`: exit 3 when a vendor was added (as a subprocessor, unlisted endpoint or customer-key provider). |
| `--version` | | Print the version and exit. |

Exit codes: 0 done, 1 error, 3 `--fail-on-added` tripped.

If you write the reports inside the repo you scan, add the folder to `.gitignore`.

`diasso-scan mcp` starts an MCP server on stdio for coding agents instead of scanning. DIR are the folders it may scan. Setup for each agent is in [agents.md](agents.md).

## Reports

- `AI-SUBPROCESSORS.md`: a draft page for a trust center. One row per vendor: purpose, data categories (a guess from variable names), models, regions, retention and training flags, and the evidence list.
- `ai-questionnaire-draft.md`: draft answers to 31 AI questionnaire rows (ids AI-01 to AI-80). Each answer has evidence and a status: "Evidence in code", "Partly from code: needs policy answer" or "Needs policy answer". When the code can't answer a row, the draft says so.
- `ai-subprocessors.json`: the same inventory for machines (schema below).
- `ai-subprocessors-changes.md`, written when you pass `--diff`. It lists the vendors and models added or removed since the previous inventory, which is what a subprocessor change notice needs.

## JSON schema (`diasso.ai-inventory/v1`)

Top level:

| Field | Type | Meaning |
|---|---|---|
| `schema` | string | Always `diasso.ai-inventory/v1`. |
| `repo`, `commit` | string | From `--repo` / `--commit`. |
| `tool_version` | string | Scanner version that wrote the file. |
| `rules_version` | int | Detection rules version; 0 or missing means before v0.2.0. |
| `files_scanned`, `code_files_analysed`, `files_skipped_by_type` | int | Counts. |
| `unanalysed_source_files` | object | Language to number of source files the scanner can't read. |
| `files_skipped_binary`, `files_unreadable` | int | Files skipped as binary content or unreadable. |
| `files_size_limited` | int | Files skipped or cut short by the size limits: files over 512 KB, JSON and YAML data files over 256 KB, files with too many findings. Counts all of them; `truncated` lists the first 100. |
| `truncated` | array | Files skipped, unreadable or cut short by the size limits. Check this list. |
| `ai_dependencies_outside_repo` | array | AI packages whose code is not in the repo, as `file:line name`: a `file:` / `link:` npm dependency on a folder outside the repo, or an LLM crate the scanner has no rules for. The vendors they call are not in the report. Omitted when empty. |
| `providers` | array | One entry per vendor (below). |
| `findings` | array | Every matched signal (below). |

`providers[]`: `id`, `name`, `kind` (`llm`, `web`, `vector-db`, `observability`, `framework`, `self-hosted`, `sandbox`), `subprocessor` (bool), `tier` (`called-in-code`, `unlisted-endpoint`, `customer-key`, `mentioned`), `reason` (why a mention is not confirmed), `note`, `purposes`, `models`, `regions`, `endpoints`, `data_categories`, `flags`, `files`, `evidence_count`.

`findings[]`: `file`, `line`, `provider`, `kind` (`import`, `dependency`, `env`, `endpoint`, `host`, `vendor-call`, `call`, `model`, `region`, `flag`, `prompt-logging`), `match` (the matched token), `purpose`, `model`, `region`, `flags`, `data_categories`, `dev_only`.

## Diffing across scanner versions

The JSON records `tool_version` and `rules_version`. Against a baseline written by other rules, `--diff` prints a note, and a vendor whose evidence was already in the baseline under another name is listed as "added (scanner update)". Those rows do not trip `--fail-on-added`.

## Speed

One core, about 100 files a second. A small repo takes under a second; vercel/ai (11,000 files) about 70 seconds. Monorepos with many large JSON catalogs or locale files are slower, about 20 files a second (LibreChat, 5,200 files, about 4 minutes). On a terminal a progress line goes to stderr every 5 seconds, every 30 seconds elsewhere.
