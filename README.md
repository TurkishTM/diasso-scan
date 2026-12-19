# ai-inventory

[![CI](https://github.com/diasso-dev/ai-inventory/actions/workflows/ci.yml/badge.svg)](https://github.com/diasso-dev/ai-inventory/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/diasso-dev/ai-inventory)](https://github.com/diasso-dev/ai-inventory/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/diasso-dev/ai-inventory.svg)](https://pkg.go.dev/github.com/diasso-dev/ai-inventory)

**Find every AI vendor your code sends data to, with `file:line` evidence, and draft the AI section of a security questionnaire from it.**

![ai-inventory scanning a public repo: 8 AI vendors found in 2 seconds, then questionnaire row AI-08 answered with file:line evidence](docs/demo.gif)

An enterprise buyer asks "list all AI subprocessors that process customer data". `ai-inventory` reads your repo and answers from the code: 57 model, vector-store, tracing and web-search vendors (OpenAI, Anthropic, Gemini, Bedrock, Azure OpenAI, Mistral, Groq and more), each with the file and line that calls it. It writes an AI subprocessor page and draft answers to 31 AI questionnaire rows.

It reads files and writes three reports. It does not run your code, call any vendor or send anything over the network. Findings record the matched token (a module name, env var name, host or model id). The tool never copies source lines into a report and never prints key values. MIT licensed.

## Install

> **Moved.** This repo moved from `github.com/jtizdev/ai-inventory` to `github.com/diasso-dev/ai-inventory` in v0.2.0. Update `go install` paths and `uses:` lines. The v0.1.x releases were removed; the old `go install` path still resolves through the Go module proxy, and Action users need the new `uses:` line.

With Go 1.24 or later:

```
go install github.com/diasso-dev/ai-inventory@latest
```

Or take a binary (Linux, macOS, Windows; amd64 and arm64) from the [releases page](https://github.com/diasso-dev/ai-inventory/releases) and check it against `checksums.txt`. Set `p` to `darwin_arm64` (Apple silicon), `darwin_amd64` (Intel Mac), `linux_amd64` or `linux_arm64`:

```
v=0.2.0 p=darwin_arm64
curl -sSLO https://github.com/diasso-dev/ai-inventory/releases/download/v$v/ai-inventory_${v}_$p.tar.gz
curl -sSLO https://github.com/diasso-dev/ai-inventory/releases/download/v$v/checksums.txt
shasum -a 256 -c checksums.txt --ignore-missing   # Linux: sha256sum -c --ignore-missing checksums.txt
tar xzf ai-inventory_${v}_$p.tar.gz ai-inventory
./ai-inventory --version
```

On macOS the release binary is not notarized, so Gatekeeper blocks a copy downloaded with a browser. Clear the quarantine flag with `xattr -d com.apple.quarantine ai-inventory`, download it with `curl` (which sets no flag), or build it with `go install`.

## Quick start

```
git clone --depth 1 https://github.com/vercel/chatbot && ai-inventory chatbot --out ai-inventory
```

PATH is a local checkout, not a URL. With the downloaded binary, run `./ai-inventory` or move it onto your `PATH` first; `go install` puts it in `$(go env GOPATH)/bin`. If you write the reports inside the repo you scan, add `ai-inventory/` to `.gitignore`. Then open `ai-inventory/ai-questionnaire-draft.md`. Every answer carries a status: "Evidence in code", "Partly from code: needs policy answer" or "Needs policy answer". When code can't answer a row, the draft says so instead of answering.

## Run it

```
ai-inventory [PATH] --out ai-inventory [--repo NAME] [--commit SHA] [--ignore GLOB]
                    [--diff previous/ai-subprocessors.json [--fail-on-added]]
ai-inventory --version
```

`--ignore` globs match repo-relative paths with `/` separators; a `\` is read as `/`, so `app\api\*` works too.

It runs on one core at about 100 files a second: a small repo takes under a second, and vercel/ai (11,000 files) about 70 seconds. On a terminal it prints a progress line to stderr every 5 seconds.

It writes:

- `ai-subprocessors.json`: the inventory in a machine-readable form (schema `diasso.ai-inventory/v1`).
- `AI-SUBPROCESSORS.md`: a draft page for a trust center. One row per vendor: purpose, data categories (a guess from variable names), models, regions, retention and training flags, and evidence.
- `ai-questionnaire-draft.md`: draft answers to 31 AI questionnaire rows (ids AI-01 to AI-80), each with evidence and a status: "Evidence in code", "Partly from code: needs policy answer" or "Needs policy answer".
- `ai-subprocessors-changes.md`, with `--diff`: vendors and models added or removed since the previous inventory, for subprocessor change notices. `--fail-on-added` exits with code 3 when a vendor was added. The JSON records the scanner and rules versions (`tool_version`, `rules_version`). Against a baseline from other rules, `--diff` prints a note, and a vendor whose evidence was already in the baseline under another name is listed as "added (scanner update)" and does not fail the gate.

## Sample output

From [mckaywrigley/chatbot-ui](https://github.com/mckaywrigley/chatbot-ui) at `81328b6`. Some model lists are shortened with `...` here; the tool prints every model. Vendors, counts and the summary line are exact.

```
$ ai-inventory chatbot-ui --out out
Anthropic                          33 refs  claude-2.1, claude-3-5-sonnet-20240620, ...
Azure OpenAI / Azure AI Foundry    23 refs  gpt-3.5-turbo, gpt-4-turbo-preview, gpt-4-vision-preview
Google Gemini API                  21 refs  gemini-1.5-flash, gemini-1.5-pro-latest, gemini-pro, gemini-pro-vision
Groq                                9 refs  -
Mistral AI                         26 refs  mistral-large-latest, mistral-medium-latest, ...
OpenAI                             62 refs  gpt-3.5-turbo, gpt-4, gpt-4o, text-embedding-3-small, ...
OpenRouter                         10 refs  -
Perplexity                          9 refs  -
8 AI subprocessors, 1 more to confirm, 0 customer-key providers (see AI-SUBPROCESSORS.md), 269 files scanned (45 skipped by type) -> out
```

A row of the evidence list in `AI-SUBPROCESSORS.md`:

```
### Anthropic (Called in code)

- `.env.local.example:13` reads env var `ANTHROPIC_API_KEY`
- `app/api/chat/anthropic/route.ts:5` imports `@anthropic-ai/sdk`
- `app/api/chat/anthropic/route.ts:58` `Anthropic()`
```

The full, unedited reports for three public repos are in [`examples/`](examples/): chatbot-ui, [langchain-ai/chat-langchain](https://github.com/langchain-ai/chat-langchain) and [danielmiessler/fabric](https://github.com/danielmiessler/fabric).

## GitHub Action

The action builds the tool from this repository inside your runner and scans your checkout there.

```yaml
name: ai-inventory
on:
  pull_request:
  push:
    branches: [main]
jobs:
  ai-inventory:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v7
        with:
          persist-credentials: false
      - uses: diasso-dev/ai-inventory@v0.2.0
        with:
          previous: .github/ai-subprocessors.json   # optional: a committed baseline
          fail-on-added: "true"                     # optional: fail a PR that adds a vendor
```

- The reports go to `$RUNNER_TEMP/ai-inventory` and upload as the `ai-subprocessors` build artifact. The step summary shows vendor names and model ids only.
- On pull requests the action reads `previous` from the base branch, so a PR can't add a vendor and update the baseline in the same change. It uses `git show` when the base branch is fetched, otherwise the GitHub API with the job token (`contents: read` is enough).
- With no baseline yet, the action prints a notice and runs without `--diff`. To start the change log, run `ai-inventory . --out /tmp/aiinv && cp /tmp/aiinv/ai-subprocessors.json .github/` and commit the file. Set `require-baseline: "true"` to fail instead.
- The action refuses to write reports through a symlink.
- Inputs: `path`, `out`, `previous`, `fail-on-added`, `require-baseline`, `artifact-name`. See [`action.yml`](action.yml).

The gate catches honest changes. Someone with commit access can hide a vendor from it (a file over 512 KB, a line over 2,000 characters, a `vendor/` directory, or an edit to the workflow). A source file with a NUL byte is skipped as binary, and an unreadable file is skipped too; both are counted and listed in the report header and in `truncated`, so check that list. Protect `.github/workflows/` and the baseline file with CODEOWNERS.

## How vendors are sorted

Each vendor gets one tier:

- **Called in code**: product code builds a client for the vendor or sends a request to its host. Only these go into the subprocessor table and the "yes" answers.
- **Unlisted endpoint**: AI-related code sends data to a host the tool doesn't know, or to a base URL set by configuration (a variable or env var; reported as "OpenAI-compatible endpoint set by configuration"). You name the vendor.
- **Customer key**: every client for this vendor uses a key your customer supplies at run time, and the repo has a per-customer key store. These get their own section.
- **Mentioned**: model ids, env var names, imports without a client call, or code under `examples/`, `scripts/`, `docs/`, `eval*/` and similar folders. You confirm or drop each one. In the evidence lists, rows from those folders come after product rows and carry a `(dev-only)` tag.

Libraries (LangChain, LlamaIndex, LiteLLM, Vercel AI SDK and others) and self-hosted runtimes (Ollama, vLLM, llama.cpp) appear in a separate list. They are not subprocessors on their own.

Detected vendors include OpenAI, Azure OpenAI, Anthropic, Gemini, Vertex AI, Bedrock, Cohere, Mistral, Groq, Together, Fireworks, OpenRouter, Vercel AI Gateway, Replicate, Hugging Face Inference, DeepSeek, xAI, Perplexity, Voyage, the Serper, SerpAPI, Google Programmable Search and Firecrawl web search and page-reading APIs, 18 OpenAI-compatible hosts (Moonshot, DashScope, Cerebras, DeepInfra and others), the Pinecone, Weaviate, Qdrant, Chroma Cloud and Milvus / Zilliz Cloud vector stores, pgvector (listed as a vector store in your own Postgres, never a subprocessor), and the LangSmith, Langfuse, Helicone and Braintrust tracing services. The full rule table is in [`internal/aiinv/rules.go`](internal/aiinv/rules.go).

## Limits

**You confirm the final list. This report points to evidence.** Code shows what your app requests (endpoints, models, `store=false`, zero-retention flags, regions). It can't show what a vendor keeps, your contract terms or your account settings.

- **Languages:** Python, JavaScript/TypeScript and Go source, the `<script>` blocks of Svelte, Vue and Astro components, Astro frontmatter, and the code cells of Jupyter notebooks (since v0.1.4). For Ruby, literal `gem` declarations in `Gemfile` and direct dependencies in `Gemfile.lock` can show a vendor as Mentioned. For Java and Kotlin, AI SDKs declared in Maven `pom.xml`, Gradle `build.gradle(.kts)` and version catalogs (Spring AI, LangChain4j, openai-java, anthropic-java, azure-ai-openai, google-genai, AWS `bedrockruntime`) are Mentioned, and a Spring AI or LangChain4j starter plus its `api-key` property counts as Called (Spring builds that client by itself). For Java, Kotlin, C#, Ruby, PHP, Rust, Swift, Scala, Elixir, Dart and C++ code the tool reads config files only (`.properties`, YAML, TOML, JSON); `.csproj` files are not read. The report header counts the files it skipped. When those outnumber the analysed files, "not detected" answers become "Not determined".
- **Regex, no data flow.** The tool follows a host from a constant to a request within one file, one hop. A call shape several vendors share (`messages.create`, `rerank`, `chat.completions.create`) counts for a vendor only when its receiver was built from that vendor's client in the same file, or the file imports that vendor; a client passed in from another file leaves the call unattributed (since v0.1.5). A model id or endpoint loaded from a database or runtime config is invisible to it. Data categories are guesses from identifier names.
- **Skipped:** tests, fixtures, model price lists and model catalogs (`*prices.*`, `model-catalog.*`), comments, docstrings, Markdown, notebook markdown cells and outputs, `node_modules`, `vendor`, build output, symlinks, `.env` and `.env.local`, files over 512 KB (notebooks: over 512 KB of code; saved outputs do not count) and lines over 2,000 characters. UTF-16 files with a byte order mark are read. From `.env.*` templates it reads variable names only.
- **Not inventoried:** search and scrape APIs other than Serper, SerpAPI, Google Programmable Search and Firecrawl (Tavily, Exa, Bing and others). Questionnaires often count them as subprocessors, so add them by hand. Speech, document-AI and vision vendors outside the table are covered only when AI-related code sends to their host.
- **Sample code in Python strings still counts.** Example code kept in a Python string (other than a docstring), such as an import line or a request, can still produce a finding; JS/TS template literals are ignored since v0.1.3.
- **Managed-key proxies:** when your company calls a vendor with its own key through its own proxy, the scan sees the proxy host, not the vendor.
- **Benchmarks:** folders named `bench*` count as dev-only. Benchmark code kept under other folder names is read as product code.
- **Dev-only paths:** code and config under any dot-folder (`.github`, `.claude`, `.agents`, `.circleci`), `examples/`, `scripts/`, `docs/`, `*-docs/`, `eval*/`, `*fixture*/`, `samples/`, `seed/`, `seeds/` and `storybook*` folders, `samples.*` and `seed*` files (sample payloads, seed scripts), and test runner or CI files (`pytest.ini`, `tox.ini`, `noxfile.py`, `.gitlab-ci.yml` and similar) count as "mentioned" only.
- **Unlisted endpoints need an AI call site.** A request to a host outside the vendor table is an "Unlisted AI endpoint" only when the code around the request (3 lines before, 12 after) carries a model, messages or prompt payload, a completion, embedding, inference or speech path, an LLM client or tracer name, or the host itself is named for AI (`*.ai`, `llm.`, `inference.`). Other requests from AI-related code (a weather or Airtable tool, an OAuth login) are listed under "Other hosts called from AI-related code". An AI vendor outside the table whose payload is built further from the request (for example Vectara or Unstructured in Flowise) lands in that list too.
- **Your own domains are dropped.** Hosts under the repo folder's name, the npm scope, the root package name or a package `homepage` / `url` are the product's own backend, update or share service, never a vendor. A domain that happens to share the repo's name is dropped as well.
- **Vector-store methods** (`upsert`, `query`, `similarity_search`) count for a store only when its client is imported or built in the same file.
- **Provider pickers:** an app that lets the admin choose among many providers lists all of them, because the code can send data to each. From 8 LLM vendors called in code the report says so in its header. The scan does not tell a provider that is on by default from one that is only selectable.
- **Plugin architectures:** providers loaded at run time from another repo or a plugin registry (Dify's model plugins, for example) are not in the scan. Scan the plugin repo too.
- **Speed:** monorepos with many large JSON catalogs or locale files scan more slowly, about 20 files a second on one bench run (LibreChat, 5,200 files, about 4 minutes).
- A missing pattern is never reported as evidence. The questionnaire says "Not detected by the scan: needs policy answer".

### Measured accuracy

These are the last three review rounds before release. In each one a reviewer wrote down the true vendor list for each repo before running the scanner, then scored the output. Each round used repos the earlier rounds had not seen. A true vendor is one that non-test product code sends data to; search APIs and self-hosted runtimes don't count.

| Round | Repos | "Called in code" precision | Recall, "Called in code" | Recall, any section |
|---|---|---|---|---|
| 3 | 11 | 36/36 (100%) | 36/50 (72%) | not measured |
| 4 | 12 | 57/71 (80%) | 57/70 (81%) | 67/70 (96%) |
| 5 | 12 | 65/65 (100%) | 65/76 (85.5%) | 75/76 (98.7%) |

The fixes after each round went into the next build. Round 5 still found three high-severity misses: OpenAI Agents SDK apps, `new URL(...)` used only for a host comparison, and vendors reached through consumer domains such as `chatglm.cn`. v0.1.0 fixes them. Re-run on round 5's repos after the fixes, the scores are 69/69 precision, 69/76 (90.8%) recall in "Called in code" and 76/76 in any section. Those repos had already shaped the fixes, so treat that as a regression check, not a blind score. No new blind round has measured v0.1.0. v0.1.1 changed no detection rule; v0.1.2 adds two vendors (Serper, Firecrawl) and changes no existing rule. v0.1.3 changes rules to cut false positives: gateway routing (Vercel AI Gateway, OpenRouter) is applied only from product code, OpenAPI/Swagger/AsyncAPI spec files count as mentions only, and sample code held in JS/TS template literals is ignored. No blind round has measured v0.1.3 either. v0.1.4 fixes bugs from a 20-repo bench run: unlisted endpoints need an AI call site, own domains are dropped, generic vector-store methods need the store's client in the same file, test runner and CI config is dev-only, Svelte / Vue / Astro and notebooks are read, `google/gemma*` ids are open weights rather than Gemini, and Milvus / Zilliz Cloud is detected. Re-run on five of those repos (open-webui, Flowise, mem0, dify, quivr), unlisted endpoints fell from 33 to 11 (open-webui 8 to 1, Flowise 19 to 7, mem0 3 to 2, dify 2 to 0), Pinecone call rows fell from 86 to 6, all 6 in Pinecone's own files, and the only vendor that left "Called in code" was one named only in `pytest.ini`. It is a regression check, not a blind score. v0.1.5 fixes two bugs from a Show HN dry run: a generic call such as `messages.create` or `rerank` was credited to a vendor used elsewhere in the repo (an Azure AI Foundry agent call listed under Anthropic, a ZeroEntropy rerank under Cohere), and dev-only rows were listed first, untagged, under "Called in code". Re-run on llama_index, 29 call rows changed: 27 lost a vendor they did not call (AI21, Prem, Isaacus, Friendli, Azure agents and reranker clients that had been credited to OpenAI, Anthropic, Mistral or Cohere) and 2 moved from Vertex AI to the Gemini API. No vendor changed tier there or on openai-cookbook. The 7 remaining misses land in "mentioned": LiteLLM routing set in a YAML `model_list` (3), hosts returned from a getter function (3) and a required `base_url` setting (1). v0.1.6 fixes bugs from a bench run that hand-checked a questionnaire draft for khoj: pgvector, Google Programmable Search and regional vendor hosts (`au.api.openai.com`) are named, provider keys kept in database columns are listed under AI-32, and the report header counts files skipped by type. Re-run on khoj and open-webui, each gained Google Programmable Search as a subprocessor and pgvector under AI-18; AI-32 now lists 6 key columns in khoj (the 5 the bench found by hand plus a web-scraper key) and 1 in open-webui. It is a regression check, not a blind score.

In every round, no planted secret (inline keys, `.env` values, URL passwords, files behind symlinks) reached any report.

## FAQ

**I scanned openai-cookbook and it says the only vendor is Cerebras.** Code under `examples/`, `docs/`, `scripts/` and similar folders is sample code, so it counts as Mentioned. Nearly all of the cookbook lives in `examples/`; the one Cerebras notebook sits in `articles/`. The report header says when most references are in sample paths and lists the vendors mentioned there with their counts (OpenAI: about 1,700).

**I scanned a vendor's own repo (firecrawl, for example) and it lists that vendor as called.** That's expected: the repo calls its own API, so the scan reports it like any other vendor call.

## Development

```
go vet ./...
go test -race ./...
```

## Contributing

Bug reports, missed vendors and false findings are the most useful issues: see [CONTRIBUTING.md](CONTRIBUTING.md). Each new vendor rule comes with a test fixture. Changes are listed in [CHANGELOG.md](CHANGELOG.md). Security reports go through [SECURITY.md](SECURITY.md).

## Who makes it

[Diasso](https://diasso.dev) answers AI security questionnaires for B2B software companies, with every answer labelled by what it rests on. `ai-inventory` is the code-evidence part of that work, released as open source. If you want the whole questionnaire answered, policy rows included, see [diasso.dev](https://diasso.dev).
