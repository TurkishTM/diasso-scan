# Changelog

All notable changes to ai-inventory. Versions follow [semantic versioning](https://semver.org).

## v0.3.4 (2026-12-19)

Fixes from bench run 9 (10 company product repos at pinned commits, bug classes X10-X19) and from a second team's run 9 (Z1-Z4, Z7). On the 10 run 9 repos, 51 scored rows are right and none are wrong, up from 39 right and 5 wrong in v0.3.3, out of 58 vendors the products really call.

- Rules version 7. A `--diff` against a v0.3.3 baseline lists vendors found only by the new rules as "added (scanner update)".
- `const { OpenAI } = require("openai")` inside a docs template literal is a code sample, as `const OpenAI = require(...)` already was (Sentry's onboarding snippets).
- A base URL passed as `...(baseURL ? { baseURL } : {})` may be unset, so the vendor stays called (Formbricks' `createVertex`).
- `dev_settings.py`, `test_settings.py`, `settings_dev.py` and similar files are development config.
- Test folder names match in any case (`testHelpers`, `Tests`). Other skipped folder names still match only in lower case, so a component folder named `Build` or `Coverage` is scanned.
- A Python script with a `uv run --script` shebang or a `# /// script` header is repo tooling when it sits in a folder (Zulip's triage bot under `tools/`). One at the repo root, such as a single-file MCP server, is still the product.
- A constant or setting that holds a vendor's model list URL (`.../v1/models`) is a catalog read, not a call (Sentry's OpenRouter price list). Gemini and Replicate run models under that path, so their `/models` base still counts.
- A JS/TS named import split over several lines (`import {\n  TypeSafeClient,\n} from '@typesafe-ai/sdk'`) binds its names like a one-line import.
- Go: `github.com/anthropics/anthropic-sdk-go/bedrock` is Amazon Bedrock, and a `%s` in a `fmt.Sprintf` host (`bedrock-runtime.%s.amazonaws.com`) is a templated label (Coder's AI Bridge).
- Bifrost provider constants (`schemas.Anthropic`, `schemas.Bedrock`, ...) in a file that imports `github.com/maximhq/bifrost/core/schemas` are calls to those vendors (Mattermost Agents).
- In Camunda `io.camunda:http-json` element templates, the request URL counts as a call (the OpenAI, Hugging Face and ElevenLabs connectors).
- A file whose only Milvus or Qdrant client is a local store (Milvus Lite, embedded Qdrant) no longer credits that vendor with the generic retriever calls in the file. A URI read from the environment with a Lite file as its default still counts, since production can point it at Zilliz Cloud.
- Azure OpenAI's `openai/deployments/<name>/chat/completions` path appended to an endpoint from config is Azure OpenAI.
- Rust `test_*.rs` files (`test_cases_09.rs`, pulled into a test module with `include!`) are tests.
- The search hosts of consumer search engines (`baidu.com`, `sogou.com`, `so.com` and their `www.` hosts, `yandex.com`, `yandex.ru`, `search.yahoo.com`, `search.naver.com`), scraped as HTML, are never unlisted AI endpoints. Other hosts on those domains can still be listed, such as Baidu AI Studio's LLM API at `aistudio.baidu.com`.
- New vendors: Cursor (Background Agents API), E2B, the `@typesafe-ai/sdk` package for TypeSafe AI, Mathpix, Zidong Taichu, and the search APIs AnySearch, Context.dev, Outcrawl, SpecStream and TinyFish.

## v0.3.3 (2026-12-19)

Fixes from bench run 8 (10 company product repos at pinned commits, bug classes X2, X3, X4, X6 and X9). On those repos 39 of the 42 scored rows are right, up from 35 of 62 in v0.3.2.

- Rules version 6. A `--diff` against a v0.3.2 baseline lists vendors found only by the new rules as "added (scanner update)".
- An OpenAI or Anthropic client whose base URL comes from that vendor's own override setting (`baseURL: config.OPENAI_BASE_URL`, `base_url=settings.ANTHROPIC_BASE_URL`) now counts as a call to that vendor, as `process.env.OPENAI_BASE_URL` already did. The "endpoint set by configuration" row stays, because the setting can point elsewhere. v0.3.2 showed OpenAI as "mentioned" for Firecrawl's `createOpenAI` in `generic-ai.ts`.
- A URL whose path starts with `/mcp` is an MCP server. It shows up as MCP use, including deeper paths like `/mcp/sse` and URLs in template strings, and is no longer listed as an unlisted AI endpoint or a call to the vendor's API. Until now only GitHub's MCP server got this treatment. inkeep's MCP catalog (`mcp.exa.ai/mcp`, `mcp.granola.ai/mcp` and 8 more) drops 9 unlisted endpoints and an Exa "called" row, and lobe-chat's official MCP list drops 19 unlisted endpoints and a Parallel row.
- New vendors: Google Cloud Vision API (`vision.googleapis.com`, `google-cloud-vision`, `@google-cloud/vision`; roboflow's OCR block), Chutes (`llm.chutes.ai`, `api.chutes.ai`) and Tinfoil (`inference.tinfoil.sh`).
- ETL source connectors read the customer's own account at a vendor (`source-openai` pulls the organization usage API, `source-anthropic` pulls cost reports), so their requests are not calls and their findings show as mentioned. This covers Airbyte's `connectors/source-*`, PostHog's `warehouse_sources/sources/<vendor>` and top-level folders like Estuary's `source-anthropic`. A top-level `source-*` folder only counts when the rest of its name is a vendor id, so a product folder such as `source-app` still reports its calls. Destination connectors still count.
- A request URL on its own line counts as sent when comment lines sit between it and the call (`fetch(`, a comment, then the URL). The scanner looked only at the 3 lines above the URL, so 3 comment lines hid PostHog's ElevenLabs text-to-speech request in its desktop app.

## v0.3.2 (2026-12-19)

Fixes from bench run 7 (10 new repos at pinned commits, bugs W1-W4): vendors shown as "mentioned" that the app calls, registry base URLs that were not listed, and 3 wrong rows.

- Rules version 5. A `--diff` against a v0.3.1 baseline lists vendors found only by the new rules as "added (scanner update)".
- A vendor host set as `apiHost` (also `api_host`, `defaultApiHost`, `MOONSHOT_AI_API_HOST =`) is that vendor's address, like `baseURL`. chatbox's provider definitions now show Groq, Moonshot, SiliconFlow, Fish Audio, Tencent Hunyuan, Xiaomi MiMo, Zhipu, GitHub Copilot, Qwen and xAI as called, not mentioned.
- A URL passed by position into a field or parameter named for an address, of a class or function defined in the same file, is that address. deer-flow's `ManagedModelProvider("anthropic", "Anthropic", "https://api.anthropic.com")` (dataclass field `endpoint`) and cherry-studio's web-search catalog `capability('searchKeywords', 'required', 'https://api.tavily.com')` (parameter `defaultApiHost`) now count. One-line calls only.
- The app's own Python class that subclasses a vendor SDK class (`class GeminiChatModel(ChatGoogleGenerativeAI)`) uses that vendor (deer-flow). A subclass of a class whose base URL decides the vendor (`ChatOpenAI`, `ChatAnthropic`, `OpenAI`) or of an SDK error, warning or data type (`types.Part`, `openai.BaseModel`) does not count.
- A base URL in a provider-registry file that imports no AI library is listed as an unlisted AI endpoint when an LLM client name is a few lines away (`openaiCompatible({ baseUrl: 'https://api.qnaigc.com' })` in cherry-studio's provider registry, chatbox's LongCat). The client name must be in use there: a call, a member (`ModelProviderType.OpenAI`), a value (`adapterFamily: 'openai'`) or a quoted key. Words in prose strings ("enables LLMs to ..."), declared names (`OPENAI_MODEL =`, `function OpenAISettings()`), bare keys (`OpenAI: 'openai.png'`) and OTel tracers do not count, so an app's own API base, a CDN, PostHog's `api_host` or a trace collector next to them stays out. A URL passed into an address parameter (above) is not listed this way, and neither is an OAuth URL (`tokenEndpoint: 'https://auth.openai.com/oauth/token'`, `/userinfo`, `/revoke`, `/.well-known/...`).
- Not AI endpoints: a vendor's bare site root under a `url:` key (`url: 'https://metaso.cn/'` in cherry-studio's mini-app list), and chat or social platforms (WeCom and other `qq.com` hosts, LinkedIn, DingTalk, Feishu / Lark, Slack, Discord, Telegram). A cloud cluster's root URL (`https://abc-123.eu-central.aws.cloud.qdrant.io`) still counts.
- New web search and crawl vendors, named like Tavily instead of "Unlisted AI endpoint": Tencent Cloud Web Search API (Yuanbao), Crawl4AI Cloud, Desearch and SerpKite (cherry-studio's web-search catalog).
- `api.minimax.cn` is MiniMax, and a `dashscope.aliyuncs.com` subdomain (`coding.dashscope.aliyuncs.com`) is DashScope.

## v0.3.1 (2026-12-19)

Fixes from the v0.3.0 bench (23 repos at their run 6 commits): 5 vendors that v0.3.0 lost and 8 wrong rows.

- Rules version 4. A `--diff` against a v0.3.0 baseline lists vendors found only by the new rules as "added (scanner update)".
- The app's own class that extends a vendor SDK class of the same name, or a LangChain base class, counts as that vendor's client again. Flowise: `ChatXAI extends LCChatXAI` (from `@langchain/xai`), `ChatPerplexity` and `MongoDBAtlasVectorSearch extends VectorStore` bring back xAI, Perplexity and MongoDB Atlas, lost in v0.3.0. A same-name class that wraps no SDK class (nanobot's `MemoryClient`) still does not count. With xAI found again, `grok-beta` is credited to xAI, not OpenRouter.
- `createAzure({ baseURL })` with a base URL from config counts as Azure OpenAI again: the URL is the customer's Azure resource (langfuse, twenty).
- `https://api.githubcopilot.com/mcp/` is GitHub's MCP server, not the GitHub Copilot API. It now counts only as MCP use (Flowise, langfuse, twenty). Copilot's token exchange and chat hosts still count.
- Code inside a vendor's own SDK package built in the scanned repo (a `package.json` or `pyproject.toml` below the root named like the vendor's package) is that SDK, not a call to the vendor. Calls from code outside that folder still count. dify no longer lists "Dify Cloud API" as called from its own `sdks/nodejs-client`; it is mentioned, from UI docs demos. The Dify SDKs (`dify-client`, `dify_client`) are now detected in other apps.
- A docs host (`docs.*`, `*-docs.*`) is never an unlisted AI endpoint (lobe-chat's `modelsUrl` links to docs.cohere.com, inference-docs.cerebras.ai and docs.aihubmix.com). Test helper files (`providerTestUtils.ts`, `test_utils.py`) are tests.

## v0.3.0 (2026-12-19)

Fixes from a hand check of our 50-app report (AI vendors in 50 open-source AI apps): 45 rows were wrong and 142 vendors were missed.

- Rules version 3. A `--diff` against a v0.2.1 baseline lists vendors found only by the new rules as "added (scanner update)".
- Any vendor SDK client built with a base URL goes where that URL points, as OpenAI and Anthropic clients already did. `createMistral({ baseURL })`, `new GoogleGenAI({ httpOptions: { baseUrl: host } })` and `NVIDIAEmbeddings(base_url=self.base_url)` are no longer Mistral, Gemini or NVIDIA calls. A base URL from config reads "not determined". An optional override (`process.env.X`) keeps the SDK's vendor. Shorthand `{ baseURL }` counts as a base URL. A `/openai/v1` path names Azure only for an OpenAI SDK.
- Rust `tests.rs` and `*_tests.rs`, `test_data.py` and `*_test_data.*` files are tests. Static-site folders (`_data`, `_posts`, `_includes`) are dev-only, so a docs site's leaderboard YAML no longer confirms DashScope or Hyperbolic.
- A link key (`docsUrl`, `docs_url`, `helpUrl`, `signupUrl`, `apiKeyUrl` and similar) is a link for people to open, never a request, even on a vendor's API host. A URL inside a longer string (`'LLM_DEEPSEEK_BASE_URL=https://api.deepseek.com'` as help text) is not a base-URL setting.
- In-process and embedded modes are not hosted calls. `QdrantClient(path=...)`, `:memory:` and Milvus Lite (`uri="....db"`) no longer count as Called. LangChain `HuggingFaceEmbeddings` and LlamaIndex `HuggingFaceEmbedding` are listed as "Hugging Face models run locally".
- A class imported from the app's own code that shares a vendor SDK's name (`MemoryClient`, `OpenAI`, `ExaSearchResults`) is not that vendor's client. An SDK's private helper (`_create_usage_metadata`) and an SDK exception built in code (`anthropic.BadRequestError(...)`) are not calls.
- Env var names in an allowlist, a `<NAME>` placeholder or a JSON catalog no longer switch on a tracing vendor (Helicone, Opik, Langfuse). Reading the variable still does.
- A base URL in a plugin or provider manifest (`*.plugin.json`, `provider_descriptors.json`) configures the client and counts as an endpoint. Other JSON is still data.
- New vendors: fal.ai, Black Forest Labs, Stability AI, Baidu Qianfan / ERNIE, Tencent Hunyuan, iFlytek Spark, ModelScope, Meta Llama API, Xiaomi MiMo, StepFun, 01.AI, IBM watsonx.ai, Gemini Code Assist API, GitHub Copilot API, Cloudflare Workers AI, Snowflake Cortex, Dify Cloud, FastGPT, LinkAI, Nous Portal, Vercel v0, BytePlus ModelArk, OpenCode Zen, Venice AI, HeyGen, Fish Audio, Higgsfield, Kling AI, TwelveLabs, Microsoft Edge read-aloud TTS (`edge-tts`), MinerU, Alibaba Document Mind, ModelBest, Doc2X. Gateways and resellers: 302.AI, API2D, CometAPI, PPIO, Gitee AI, APIpie, Tetrate Agent Router Service, PayPerQ, Eden AI, Requesty, AiHubMix, x6.ai, Anspire. Search APIs: Microsoft Web IQ, Keenable, Traversaal Ares, Querit, Metaso, GroundRoute. More hosts for known vendors: `api.bocha.cn`, `mcp.exa.ai`, `mcp.parallel.ai`, `api.you.com`, `*.hf.space`, Volcengine `openspeech.bytedance.com`.

## v0.2.1 (2026-12-19)

- `--help` printed the name of the private build it came from; it now reads `Usage: ai-inventory [PATH] [flags]`.
- Run from the folder that holds the downloaded binary, the default `--out ai-inventory` hit the binary file and failed with "not a directory". The reports now go to `./ai-inventory-report` in that case, and the tool says so on stderr. An explicit `--out` is unchanged.
- Rules version 2 (`rules_version` in the JSON). A `--diff` against a v0.2.0 baseline lists vendors found only by the new rules as "added (scanner update)", which does not trip `--fail-on-added`.
- The README is shorter. Flags, the JSON schema, Action inputs, install steps and the full list of limits moved to [`docs/`](docs/). The README's vendor table is generated from the rules, and a test fails when they drift.

Fixes from a second QA run on five lead repos (Chatwoot, Activepieces, Twenty, Skyvern, Windmill) and from bench run 5 (open-webui, dify, Flowise, onyx, langflow, quivr).

- Ruby is read: `.rb` files, more gems (`ruby_llm`, `ruby-anthropic`, `gemini-ai`, `langfuse`, `firecrawl-sdk` and others), `OpenAI::Client.new` / `Anthropic::Client.new` (with `uri_base:` / `base_url:`), `Aws::BedrockRuntime::Client.new`, langchainrb `Langchain::LLM::*` classes, RubyLLM `config.<provider>_api_key` and `provider: :openrouter`, ruby-openai `chat(parameters:)` / `audio.transcribe`, HTTParty and Faraday requests, `ENV.fetch("X", "https://...")` defaults, and Rails `*.yml.erb`. `_spec.rb` / `_test.rb` files are tests. Chatwoot: 1 vendor Called (Langfuse) before, 4 now (OpenAI, OpenRouter, Firecrawl, Langfuse).
- Rust is read: `.rs` files and `Cargo.toml` (async-openai, rig, AWS Bedrock SDK, qdrant-client and others), `use` imports, base-URL constants (`pub const X_BASE_URL: &str = "..."`), rig `<provider>::Client::from_env()`, async-openai `Client::with_config(...with_api_base(...))`, `.chat().create(...)`. `#[cfg(test)]` modules are skipped. A vendor URL returned by a function named for a base URL or endpoint (`AIProvider::Groq => Ok("https://api.groq.com/...")` in `get_base_url`, or a Python `return`) is an address.
- Prompt-trace exports are AI-data subprocessors: PostHog LLM analytics (`@posthog/ai`, `posthog.ai`, `posthog_client=`, `$ai_generation` events, the `/i/v0/ai/otel` exporter path), Sentry AI integrations (`vercelAIIntegration`, `openAIIntegration`, `OpenAIIntegration(...)`, `gen_ai.*` span ops), Langfuse's OTLP path `/api/public/otel` and `@langfuse/*` packages. AI-27 lists trace attributes that carry prompts or outputs (`langfuse.observation.input`, `gen_ai.prompt`, `recordInputs: true`, `include_prompts=True`, AI SDK `experimental_telemetry`). Plain PostHog analytics and Sentry error monitoring do not count.
- New vendors: Tavily, Exa, Brave Search, Bing Search, SearchApi, Jina AI, Kagi, Linkup, Parallel, You.com, Serply, Bocha, Spider, Apify, Olostep; AssemblyAI, Deepgram, Unstructured, Zep Cloud, Mem0 Platform; Volcengine Ark (with its region), Inception Labs, TypeSafe AI; Astra DB, Upstash Vector, Azure AI Search, turbopuffer, and Elasticsearch, OpenSearch, Couchbase and MongoDB Atlas through their vector-store classes; Arize / Phoenix, Weave, Opik, Traceloop, Laminar, AgentOps, Lunary, Datadog LLM Observability.
- Dev-only: community integration catalogs (`pieces/community/`, `community-nodes/` and similar), `*_evals/`, `*-evals/`, `evaluation/`, `integration_tests/` and `*_tests/` folders. Windmill: the 3 vendors Called before all came from `ai_evals/`; now 13 are Called from the Rust backend.
- An OpenAI-compatible client named for Azure or sending an `api-key` header (`createOpenAICompatible({ name: "azure-foundry", ... })`) is Azure OpenAI / Azure AI Foundry. Code that writes `NAME=...` into an env file (a dev stack setting `LANGSMITH_TRACING=false`) no longer confirms a tracing vendor. A URL after `cfg.get("x") or "https://..."` is followed to its request.
- An AI SDK factory passed by reference to a builder (`buildProvider(config, createAnthropic)`) is a client, like one called in place. Twenty: OpenAI, Anthropic, Gemini, Groq and Mistral are Called from its provider switch (before, OpenAI and Anthropic were Called only from `claude.ai` / `chatgpt.com` links).
- Evidence lists start with product client calls and requests, then other product rows, model ids, and dev-only rows last.
- A UTF-8 source file with a single literal NUL (`lines.join('\x00')`) is read instead of skipped as binary. A consumer app link (`url: "https://claude.ai/..."` in a listing) is no longer an API endpoint.

## v0.2.0 (2026-12-19)

- Moved from github.com/jtizdev/ai-inventory to github.com/diasso-dev/ai-inventory; update `go install` paths and `uses:` lines.

Fixes from a QA run as a new user on 6 repos outside the bench list (rag-postgres-openai-python, e2b fragments, mods, maybe, spring-petclinic-ai, RAG_Techniques) and from bench run 4.

- Python: the closing `"""` of an assigned multi-line string (a prompt template) on its own line no longer opens a fake docstring. Every `"""` / `'''` opener and closer is tracked (with `r` / `f` / `b` / `u` prefixes), so code after a prompt is read and later docstring examples are not calls. RAG_Techniques: Amazon Bedrock is now found (`helper_functions.py:360`).
- Notebooks: the 512 KB cap applies to the code cells, not to saved outputs (whole file up to 20 MB). RAG_Techniques: 3 notebooks no longer skipped.
- A source file with a NUL byte is no longer dropped silently: it is listed in `truncated` as `skipped, binary content`, counted in `files_skipped_binary` and in the report header. UTF-16 files with a byte order mark are decoded and read.
- Unreadable files and folders are listed in `truncated`, counted in `files_unreadable` and in the report header, and the command prints a warning.
- Azure OpenAI through its v1 endpoint (`base_url=f"{AZURE_OPENAI_ENDPOINT}/openai/v1/"`, or any `AZURE_OPENAI_*` setting) is credited to Azure OpenAI. An `OLLAMA_*` base URL is listed as self-hosted Ollama.
- Java / Kotlin: Maven `pom.xml`, Gradle `build.gradle(.kts)` and version catalogs are read for AI SDKs (Spring AI, LangChain4j, openai-java, anthropic-java, azure-ai-openai, google-genai, AWS `bedrockruntime`). A Spring AI / LangChain4j starter plus its `api-key` property (`.properties` or YAML) counts as Called. spring-petclinic-ai: OpenAI and Azure OpenAI move from Mentioned to Called. Asked for in #4.
- JS/TS: an SDK loaded lazily (`await import("x")`, or a loader wrapping `() => import("x")`) and built from the module object (`new sdk.Mistral(...)`) counts as Called.
- The JSON records `tool_version` and `rules_version`. `--diff` against a baseline from other rules prints a note; a vendor whose evidence (file and match) was already in the baseline is listed as "added (scanner update)" and does not fail `--fail-on-added`. Any other addition still fails.
- `--fail-on-added` without `--diff` is an error. A run without `--diff` removes a stale `ai-subprocessors-changes.md` from `--out`. Reports are written to a temp file and renamed.
- Action: the step summary keeps the command's lines (text block), and each added vendor gets an `::error::` annotation.
- A call on a client built by a function in another file of the repo (`const client = await clientFor(id)`, `clientFor` imported from your own code) is credited to the vendor that function builds, with its flags (`store: false`).
- pgvector similarity searches in SQL (`ORDER BY embedding <=> $1::vector`) are retrieval calls; a `WHERE workspace_id = ...` filter in the statement counts as tenant scoping for AI-17.
- `.sql` files are read for key-named columns (AI-32) and `CREATE EXTENSION vector`. A column in an ORM schema and in its SQL migration is listed once.
- A model id with one unknown word after a versioned name (`gpt-6-luna`) is still that vendor's model. Bare Mistral ids are never Bedrock's (Bedrock ids carry a `mistral.` prefix), and newer Bedrock ids without a `-vN` suffix (`zai.glm-4.7-flash`) are read.
- A URL passed to `sign()` (aws4fetch) is a request. A region set as a default (`AI_GATEWAY_BEDROCK_REGION: z.string().default("us-east-1")`) is read, and a setting named for a vendor credits that vendor.
- Dev-only: `samples/`, `seed/`, `seeds/`, `storybook*` folders and `samples.*` / `seed*` files. Model price lists and catalogs (`defaultPrices.ts`, `model-catalog.json`) are skipped like price tables. trigger.dev: Langfuse no longer Called from sample webhook bodies; OpenAI's model list went from 82 ids to 5.
- AI-61: `*_AI_*_ENABLED` / `*_AGENT_ENABLED` settings, `aiGatewayEnabled`-style flags and early returns on a missing AI key (`if (!env.OPENAI_API_KEY)`) are kill switches.
- AI-25: a Responses API call without `store: false` (`responses.create`, or the AI SDK's `openai("...")` with `@ai-sdk/openai` 2.x or later) is reported: OpenAI stores those by default.
- A Go module cache (`pkg/mod` holding `cache/download`) inside the scanned tree is skipped. A progress line is printed every 30 s off a terminal too, with a warning when the path is `/` or the home folder. `--help` shows the `[PATH]` synopsis.

## v0.1.6 (2026-12-18)

Fixes from a bench run that checked a questionnaire draft for khoj by hand, and from a 20-repo run.

- New vendor: Google Programmable Search (Custom Search JSON API): `www.googleapis.com/customsearch/...` and `customsearch.googleapis.com` requests, `GOOGLE_CSE_ID`, LangChain `GoogleSearchAPIWrapper`.
- pgvector is recognised (`pgvector` Python, npm and Go packages, `langchain_postgres`, LlamaIndex Postgres store, `VectorField`, `VectorExtension`, `PGVector`, `CREATE EXTENSION vector`). AI-18 lists it as a vector store; it runs inside your own Postgres, so it is never a subprocessor.
- A regional label in front of a vendor API host (`au.api.openai.com`, `jp.api.openai.com`) is that vendor, with the label as its region, instead of an unlisted endpoint. `*.openai.azure.com` stays Azure OpenAI.
- A base URL taken from a variable or env var is reported as "OpenAI-compatible endpoint set by configuration". Its JSON id is now `endpoint:(configured)` so it no longer reads as a host named `config`; `--diff` treats the old `endpoint:config` id in a baseline as the same entry.
- AI-32 lists provider keys stored in database columns, with file and line: Django `CharField` / `TextField` in a models file, SQLAlchemy `Column` / `mapped_column`, Prisma `String` fields, named `*api_key`, `*apiKey`, `*api_token` or `*secret_key`. Only in a repo that uses an AI vendor. `.prisma` files are now read.
- The report header and the command's summary say how many files were skipped by type (`files_skipped_by_type` in the JSON).

## v0.1.5 (2026-12-18)

Fixes from a Show HN dry run on five public repos, plus two community contributions.

- New vendor: SerpAPI (`google-search-results` and `serpapi` packages, `SERPAPI_API_KEY` / `SERP_API_KEY`, `serpapi.com`, LangChain `SerpAPIWrapper`). Thanks @limeefun (#7).
- Report supported Ruby gems declared in `Gemfile` or the `DEPENDENCIES` section of `Gemfile.lock` as Mentioned. Ruby calls are not analysed. Thanks @pradeep123935 (#6).
- A call shape several vendors share (`messages.create`, `rerank`, `chat.completions.create`, `embed_content`...) is credited to a vendor only when its receiver was built from that vendor's client in the same file (`x = Client(...)`, `with Client(...) as x`, `self.x: Client`, two hops such as `index = pc.Index(...)`), or the file imports that vendor. A client of another class (Azure AI Foundry `AIProjectClient`, ZeroEntropy) no longer lends its call to Anthropic or Cohere, and a client passed in from another file leaves the call unattributed.
- `azure.ai.projects` / `azure.ai.agents` (`@azure/ai-projects`, `@azure/ai-agents`) are Azure AI Foundry.
- `documentation/` folders are dev-only, like `docs/` and `doc/`.
- Evidence lists put product rows first and tag rows from examples, docs, scripts, evals and CI with `(dev-only)`.
- When most references are in sample or dev paths (openai-cookbook), the report header says so, lists the product subprocessors and the vendors mentioned in samples with their counts.
- README: curl install for macOS and Linux with a checksum check, a complete Action workflow with its `on:` trigger, how to create the first baseline, an openai-cookbook FAQ entry.

## v0.1.4 (2026-12-18)

Fixes from a 20-repo bench run.

- A host outside the vendor table is an "Unlisted AI endpoint" only when its call site carries an AI payload (model, messages, prompt), an AI-shaped path (completions, embeddings, inference, speech), an LLM client or tracer name, or the host is named for AI. Other requests from AI code (weather, Airtable, Google Drive, OAuth logins, MCP catalogs) move to "Other hosts called from AI-related code".
- The project's own hosts are never reported: derived from the repo folder name, the npm scope, the root package name and package `homepage` / `url` fields.
- `upsert`, `query`, `similarity_search` and `as_retriever` count for a vector store only when its client is imported or built in the same file. A Qdrant or Chroma upsert is no longer Pinecone's.
- Dev-only: any dot-folder (`.github`, `.agents`, `.claude`...), `*-docs/` and `*fixture*/` folders, and test runner / CI files (`pytest.ini`, `tox.ini`, `noxfile.py`, `.gitlab-ci.yml`, ...).
- Svelte, Vue and Astro `<script>` blocks (and Astro frontmatter) and Jupyter notebook code cells are read. Line numbers point into the original file.
- `google/gemma*`, `google/embeddinggemma*` and other open-weights ids under a vendor prefix (T5, BERT, SigLIP, `openai/whisper-*`, `openai/gpt-oss-*`) are no longer read as the vendor's API.
- New vendor: Milvus / Zilliz Cloud (`pymilvus`, `@zilliz/milvus2-sdk-node`, `MILVUS_URI`, `ZILLIZ_*`, Zilliz Cloud hosts).
- Reports: from 8 LLM vendors called in code, the header says the list is what the code can call (a provider picker), not what one deployment uses.
- README "Limits": the rules above, plugin architectures and speed on large monorepos.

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
