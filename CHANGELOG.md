# Changelog

All notable changes to ai-inventory. Versions follow [semantic versioning](https://semver.org).

## Unreleased

- Report supported Ruby gems declared in `Gemfile` or the `DEPENDENCIES` section of `Gemfile.lock` as Mentioned. Ruby calls are not analysed.

## v0.1.3 (2026-12-18)

- Fewer false positives. Gateway routing (Vercel AI Gateway, OpenRouter) claims calls repo-wide only when the gateway, set up in product code, is the product's only LLM client. A vendor used only in examples, scripts or evals no longer receives calls made elsewhere.
- OpenAPI, Swagger and AsyncAPI documents: `servers` entries are mentions, not calls.
- JS/TS: multi-line template literals holding an import line or an install/curl command (sample code in docs or dashboards) are ignored.
- README: new limits (Python sample-code strings, managed-key proxies, benchmark folders) and an FAQ.

## v0.1.2 (2026-12-18)

- New vendors: Serper (Google search API) and Firecrawl (page reading), kind `web`. Questionnaire rows label them as web search / scraping.
- README: demo GIF, quick start, binary install line, contributing guide, issue templates.
- Action: Marketplace branding and a shorter description. No change to inputs or behaviour.

## v0.1.1 (2026-12-18)

- `--version`.
- "no such path" error for a missing path.
- `--ignore` globs: a `\` is read as `/`; invalid globs are rejected.
- The refs column widens for long vendor names; "1 AI subprocessor" plurals.
- Progress line on stderr every 5 seconds when stderr is a terminal.
- Repos with no AI drop the empty Evidence heading.
- Action and CI: Go 1.26.12, pinned checkout, setup-go and upload-artifact versions.
- SECURITY.md: report through GitHub private vulnerability reporting.

## v0.1.0 (2026-12-18)

- First release: scans Python, JavaScript/TypeScript and Go source plus config and dependency files; writes `ai-subprocessors.json`, `AI-SUBPROCESSORS.md` and `ai-questionnaire-draft.md`; `--diff` and `--fail-on-added` for subprocessor change notices; GitHub Action.
