---
name: ai-subprocessor-inventory
description: List the AI vendors and models a codebase sends data to, with file:line evidence, using diasso-scan. Use when the user asks which AI or LLM providers a repo uses, where prompts or customer data go, to list AI subprocessors for a DPA or trust page, to fill the AI section of a security questionnaire (SIG, CAIQ, HECVAT, a customer's own), or whether a change adds a new AI vendor.
when_to_use: Requests like 'which AI vendors does this repo send data to', 'list our AI subprocessors', 'fill the AI questions in this security questionnaire', 'do we use OpenAI anywhere', 'what models do we call', 'did this PR add an AI provider'.
---

# AI subprocessor inventory

Answer from the code with diasso-scan instead of grepping for SDK names. It knows over 170 AI vendors and the ways code reaches them (SDK clients, raw HTTP, gateways like LiteLLM and OpenRouter, env-configured base URLs), and it separates vendors the code actually calls from ones that are only mentioned.

## Run it

If the diasso-scan MCP tools are connected, call them:

- `scan_ai_vendors` for the vendor list as JSON (providers with tier, models, regions, flags; findings with file and line).
- `ai_subprocessor_table` for a markdown subprocessor table ready for a DPA, trust page or vendor list.
- `ai_questionnaire_draft` for draft answers to AI questionnaire rows, each with its evidence.

Pass `path` when the repo is not the project root. Pass `ignore` globs for vendored code or fixtures.

Otherwise use the CLI. Check `diasso-scan --version`; if it's missing, install it with `go install github.com/diasso-dev/diasso-scan@latest` (needs Go 1.24+) or a release binary from https://github.com/diasso-dev/diasso-scan/releases. Then:

```sh
diasso-scan PATH --out /tmp/diasso-scan
```

Read `/tmp/diasso-scan/AI-SUBPROCESSORS.md`, `ai-questionnaire-draft.md` and `ai-subprocessors.json`. It reads files only and never runs the scanned code.

To check a branch for a new vendor: scan the base branch to `base.json`, then run `diasso-scan . --diff base.json --fail-on-added` (exit 3 means a vendor was added).

## Present the results

- Lead with the vendors in the "called in code" tier. Those are the AI subprocessors. Give each one's purpose, models and one or two `file:line` references.
- List "mentioned", "unlisted endpoint" and "customer key" rows separately as things to confirm. Don't add them to a subprocessor list on your own.
- Say what code can't show: contract terms, DPAs, zero-data-retention agreements, account settings, and anything configured only at deploy time.
- For a questionnaire, keep the draft's labels ("Evidence in code", "Needs policy answer") and leave policy answers for the user to fill in. Never invent a retention period, region or certification.
- If the scan header says files were skipped or a language isn't analysed, tell the user the list may be incomplete for those parts.
