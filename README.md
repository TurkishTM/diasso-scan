<div align="center">

<a href="https://diasso.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/diasso-logo-dark.svg">
    <img src="docs/assets/diasso-logo.svg" alt="Diasso" width="200">
  </picture>
</a>

# Diasso Scan

**An open-source AI-BOM scanner for source code: it lists the AI vendors and models your code sends data to, with `file:line` evidence, and drafts the AI section of a security questionnaire from that list.**

[![CI](https://github.com/diasso-dev/diasso-scan/actions/workflows/ci.yml/badge.svg)](https://github.com/diasso-dev/diasso-scan/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/diasso-dev/diasso-scan)](https://github.com/diasso-dev/diasso-scan/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/diasso-dev/diasso-scan.svg)](https://pkg.go.dev/github.com/diasso-dev/diasso-scan)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[Quick start](#quick-start) · [Usage](docs/usage.md) · [GitHub Action](docs/github-action.md) · [How it works](docs/how-it-works.md) · [Changelog](CHANGELOG.md)

</div>

<p align="center">
  <img src="docs/assets/demo.svg" alt="Diasso Scan run on notes-ai-demo: three AI vendors found, then questionnaire row AI-08 answered with file:line evidence" width="820">
</p>

Diasso Scan (formerly ai-inventory) is a free, MIT-licensed command-line tool and GitHub Action that builds an AI bill of materials (AI-BOM) from your code. Point it at a repo and it lists the AI providers the code calls (OpenAI, Anthropic, Amazon Bedrock, vector stores, tracing tools and the rest of the [list below](#what-it-detects)), the models it names, and the file and line behind each finding. From that list it writes an AI subprocessor list and draft answers to 31 AI questionnaire rows.

Use it when a buyer asks you to "list all AI subprocessors that process customer data", or when you want to know which AI vendors your app sends data to.

It runs on your machine and only reads files. Your code doesn't run, no vendor gets called, and nothing goes out over the network. Reports don't copy source lines or key values either.

## Quick start

```sh
go install github.com/diasso-dev/diasso-scan@latest
git clone --depth 1 https://github.com/diasso-dev/notes-ai-demo
diasso-scan notes-ai-demo
```

The reports land in `./diasso-scan/`. Open `ai-questionnaire-draft.md` first. Other ways to install are [below](#install).

If your shell can't find `diasso-scan`, add `$(go env GOPATH)/bin` to your PATH. That's where `go install` puts it.

## AI-BOM and AI subprocessor list: example output

[notes-ai-demo](https://github.com/diasso-dev/notes-ai-demo) is a small notes app we keep public for this. Running v0.4.2 on it prints:

```console
$ diasso-scan notes-ai-demo
Anthropic                           8 refs  claude-haiku-5-5
Langfuse                           12 refs  -
OpenAI                             14 refs  gpt-6-luna, text-embedding-3-small
3 AI subprocessors, 0 more to confirm, 0 customer-key providers (see AI-SUBPROCESSORS.md), 25 files scanned (13 skipped by type) -> diasso-scan
```

The AI subprocessor list it writes (`AI-SUBPROCESSORS.md`, Type and Region columns left out here):

| Provider | Purpose (from code) | Data sent (from variable names) | Models | Retention / training flags in code | Evidence |
|---|---|---|---|---|---|
| Anthropic | chat / text generation | user prompts / messages | claude-haiku-5-5 | not set in code | 8 refs in 4 file(s) |
| Langfuse | feedback | not inferable from code | not set in code | not set in code | 12 refs in 6 file(s) |
| OpenAI | chat / text generation; embeddings | user prompts / messages | gpt-6-luna, text-embedding-3-small | store=false requested | 14 refs in 8 file(s) |

Each vendor then gets its evidence list:

```
### Anthropic (Called in code)

- `worker/summarize.py:8` `Anthropic()`
- `worker/summarize.py:15` `messages.create` (chat / text generation)
- `.env.example:6` reads env var `ANTHROPIC_API_KEY`
```

pgvector shows up too, under libraries and self-hosted models. It runs in your own Postgres, so it isn't a subprocessor.

The same AI-BOM as JSON, in `ai-subprocessors.json` (one entry, with `files`, `regions` and `endpoints` cut here):

```json
{
  "id": "openai",
  "name": "OpenAI",
  "kind": "llm",
  "subprocessor": true,
  "tier": "called-in-code",
  "purposes": ["chat / text generation", "embeddings"],
  "models": ["gpt-6-luna", "text-embedding-3-small"],
  "data_categories": ["user prompts / messages"],
  "flags": ["end-user-id", "store:false"],
  "evidence_count": 14
}
```

The JSON uses its own schema ([`diasso.ai-inventory/v1`](docs/usage.md#json-schema-diassoai-inventoryv1)). It does not write CycloneDX or SPDX.

The [`examples/`](examples/) folder has full, unedited reports for three public repos. To see a finished delivery, with the policy rows answered too, look at [this sample](https://diasso.dev/sample.html).

## What you get

- **`AI-SUBPROCESSORS.md`**: a subprocessor page draft, one row per vendor with purpose, data categories, models, regions, retention flags and evidence.
- **`ai-questionnaire-draft.md`**: draft answers to 31 AI questionnaire rows, each marked "Evidence in code", "Partly from code: needs policy answer" or "Needs policy answer".
- **`ai-subprocessors.json`**: the same inventory for scripts and CI ([schema](docs/usage.md#json-schema-diassoai-inventoryv1)).
- **A change gate**: `--diff previous.json --fail-on-added` exits 3 when a pull request adds a vendor, so subprocessor change notices don't get missed.

## What it detects

Every vendor lands in one tier. **Called in code** means product code builds a client or sends a request; only these go into the subprocessor table. **Unlisted endpoint** is an AI call to a host it doesn't know. **Customer key** covers vendors reached only with a key your customer brings. **Mentioned** covers model ids, env vars, and code under `examples/`, `scripts/` or `eval*/`, for you to confirm or drop. Details are in [How it works](docs/how-it-works.md#tiers).

<!-- vendors:start -->
| Category | Count | Vendors |
|---|--:|---|
| Model, speech and document APIs | 107 | 01.AI (Yi), 302.AI (gateway), AI/ML API, AI21 Labs, AiHubMix (gateway), Alibaba Cloud Document Mind, Alibaba Cloud Model Studio (DashScope / Qwen), Amazon Bedrock, Anspire (search API / LLM gateway), Anthropic, API2D (OpenAI reseller), APIpie (gateway), AssemblyAI, Atlas Cloud, Avian, Azure AI Document Intelligence, Azure AI Vision, Azure OpenAI / Azure AI Foundry, Baichuan, Baidu Qianfan / ERNIE, Black Forest Labs (FLUX API), BytePlus ModelArk, Cerebras, Chutes, Cloudflare Workers AI / AI Gateway, Cohere, CometAPI (gateway), Cursor (Background Agents API), Deepgram, DeepInfra, DeepSeek, Dify Cloud API, Doc2X (PDF parsing), Eden AI (gateway), ElevenLabs, fal.ai, FastGPT Cloud, Fireworks AI, Fish Audio, Forge (TensorBlock), GigaChat (Sber), Gitee AI, GitHub Copilot API, GitHub Models, Google Cloud Vision API, Google Gemini API, Google Gemini Code Assist API, Google Vertex AI, Groq, HeyGen, Higgsfield, Hugging Face Inference, Hyperbolic, IBM watsonx.ai, iFlytek Spark, Inception Labs, Kling AI, LinkAI, LlamaCloud (LlamaParse / LlamaExtract / LlamaCloud Index), Mathpix (PDF and image OCR), Mem0 Platform (agent memory), Meta Llama API / Meta AI API, Microsoft Edge read-aloud TTS (edge-tts), MinerU cloud (PDF parsing), MiniMax, Mistral AI, ModelBest (MiniCPM API), ModelScope API-Inference (Alibaba), Moonshot AI (Kimi), Nebius AI Studio, NetMind, Nomic, Nous Portal (Nous Research inference API), Novita AI, NVIDIA API Catalog (NIM), OpenAI, OpenCode Zen (model gateway), OpenRouter, PayPerQ (gateway), Perplexity, PPIO (gateway), Replicate, Requesty (gateway), RunPod, SambaNova Cloud, SiliconFlow, Snowflake Cortex AI, Stability AI, StepFun, Tencent Hunyuan, Tetrate Agent Router Service (gateway), Tinfoil, Together AI, TwelveLabs, TypeSafe AI, Unstructured (hosted API), Venice AI, Vercel AI Gateway, Vercel v0 API, Volcengine Ark (ByteDance), Voyage AI, x6.ai (gateway), xAI, Xiaomi MiMo, Zep Cloud (agent memory), Zhipu AI / Z.ai (GLM), Zidong Taichu (CASIA model API) |
| Web search and scraping APIs | 34 | AnySearch (search API), Apify, Bing Search API (Microsoft), Bocha (search API), Brave Search API, Context.dev (search API), Crawl4AI Cloud (crawl API), Desearch (search API), Exa (search API), Firecrawl, Google Programmable Search (Custom Search JSON API), GroundRoute (search API), Jina AI (Reader / Search / Embeddings), Kagi Search API, Keenable (search API), Linkup (search API), Metaso (search API), Microsoft Web IQ (search API), Olostep (scrape API), Outcrawl (search and scrape API), Parallel (web search API), Querit (search API), SearchApi, SerpAPI (Google search API), Serper (Google search API), SerpKite (search API), Serply (search API), SpecStream (search API), Spider (crawl API), Tavily (search API), Tencent Cloud Web Search API (Yuanbao), TinyFish (search and fetch API), Traversaal Ares (search API), You.com Search API |
| Agent sandboxes and hosting | 3 | Daytona (agent sandboxes), E2B (agent sandboxes), Maritime (agent hosting) |
| Vector stores | 14 | Azure AI Search, Chroma Cloud, Couchbase (vector store), DataStax Astra DB, Elasticsearch (vector store), Milvus / Zilliz Cloud, MongoDB Atlas Vector Search, OpenSearch (vector store), pgvector (Postgres extension), Pinecone, Qdrant, turbopuffer, Upstash Vector, Weaviate |
| Tracing and LLM observability | 14 | AgentOps, Arize / Phoenix, Braintrust, Datadog LLM Observability, Helicone, Laminar, Langfuse, LangSmith, Lunary, Opik (Comet), PostHog (LLM analytics), Sentry (AI agent monitoring), Traceloop, Weights & Biases Weave |
| Libraries (listed, not subprocessors) | 12 | CrewAI, DSPy, genai (Rust), Haystack, LangChain, LiteLLM, LlamaIndex, Mastra, OpenAI Agents SDK, Rig (Rust), RubyLLM, Vercel AI SDK |
| Self-hosted runtimes (listed, not subprocessors) | 6 | Hugging Face models run locally, llama.cpp (self-hosted), Local / self-hosted OpenAI-compatible server, Ollama (self-hosted), Text Generation Inference (self-hosted), vLLM (self-hosted) |
<!-- vendors:end -->

Languages: Python, JavaScript and TypeScript, Go, Ruby and Rust source, Svelte, Vue and Astro components, and Jupyter notebooks. For Java, Kotlin, C# and the rest it reads build and config files only.

## GitHub Action

```yaml
- uses: actions/checkout@v7
  with:
    persist-credentials: false
- uses: diasso-dev/diasso-scan@v0.4.3
  with:
    previous: .github/ai-subprocessors.json   # optional baseline
    fail-on-added: "true"                     # fail a PR that adds a vendor
```

The reports upload as a build artifact and the job summary lists the vendors. On pull requests the baseline is read from the base branch, so a PR can't add a vendor and update the baseline together. Full workflow, inputs and what the gate can't catch: [docs/github-action.md](docs/github-action.md).

## Install

| Method | Command |
|---|---|
| Go 1.24+ | `go install github.com/diasso-dev/diasso-scan@latest` |
| Binary | Linux, macOS and Windows, amd64 and arm64, from [Releases](https://github.com/diasso-dev/diasso-scan/releases). Checksum steps: [docs/install.md](docs/install.md) |
| GitHub Action | `uses: diasso-dev/diasso-scan@v0.4.3` |

## How it works and where it stops

- It's regex matching, with no data-flow analysis. It matches imports, dependencies, env var names, vendor hosts, constructors and model ids, and it follows a host from a constant to a request within one file. It can't see a model or endpoint loaded from a database or runtime config.
- Code only shows what you ask a vendor for. The scan can show endpoints, models, `store=false` and region settings. It can't show what a vendor keeps, your DPA or your account settings, so you confirm the final list.
- It skips tests, comments, Markdown, `node_modules`, `vendor/`, `.env` files, files over 512 KB and JSON or YAML data files over 256 KB. The report header counts what was skipped or unreadable.
- If an app has a provider picker, the scan lists every provider the code can reach. It can't tell which one is the default.
- We checked v0.3.2 by hand on 21 open-source AI apps, each pinned to a commit. Of the 458 vendor rows it reported, 455 were right. It found at most 455 of the 658 vendors those apps can call (69.1%), so expect misses, mostly in apps with a large provider catalog and in hosted vector stores and tracing vendors. Per-repo rows: [bench report](https://diasso.dev/reports/scanner-bench-v0.3.2.html). There are newer runs too. The [bench page](https://diasso.dev/bench/) has them, 32 repos in all.

The full list of limits, the accuracy rounds and a short FAQ are in [docs/how-it-works.md](docs/how-it-works.md).

## Contributing

Tell us when the scan gets it wrong. A missed vendor or a wrong row is the report we use most, so just [tell us which row is wrong or missing](https://github.com/diasso-dev/diasso-scan/issues/new?template=wrong-row.yml), with the repo and commit. A new vendor is one entry in [`internal/aiinv/rules.go`](internal/aiinv/rules.go) plus a test. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Security

Report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE). Made by [Diasso](https://diasso.dev). Need the whole questionnaire answered, policy rows included? See [diasso.dev](https://diasso.dev).
