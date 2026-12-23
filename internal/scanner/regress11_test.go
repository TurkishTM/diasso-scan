package scanner

import (
	"strings"
	"testing"
)

// Regression fixtures from the leads QA batch 2 (docs/QA-1219-leads-scanner.md:
// C1-C4, A1-A9, T1-T7, S1-S8, W1-W7) and bench run 5 (team/bench/BUGS.md
// R1-R5). Made-up code only.

// C1: Ruby is read. Clients built with ruby-openai, RubyLLM, langchainrb and
// the AWS SDK, and Faraday / HTTParty requests to vendor hosts, are calls.
func TestQA1219C1Ruby(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"Gemfile": "gem 'ruby-openai'\ngem 'ruby_llm', '~> 1.3'\ngem 'langchainrb'\ngem 'aws-sdk-bedrockruntime'\n",
		"app/services/llm/base.rb": `# OpenAI wrapper
class Llm::Base
  def initialize
    @client = OpenAI::Client.new(access_token: ENV.fetch('OPENAI_API_KEY'))
  end

  def transcribe(file)
    @client.audio.transcribe(parameters: { model: 'whisper-1', file: file })
  end
end
`,
		"app/services/router_client.rb": `class RouterClient
  ENDPOINT = 'https://openrouter.ai/api'.freeze

  def call(body)
    Faraday.new(url: ENDPOINT).post('/v1/chat/completions', body.to_json)
  end
end
`,
		"app/services/crawl_service.rb": `class CrawlService
  def scrape(url)
    HTTParty.post('https://api.firecrawl.dev/v2/scrape', body: { url: url }.to_json)
  end
end
`,
		"config/initializers/llm.rb": "RubyLLM.configure do |config|\n  config.anthropic_api_key = ENV['ANTHROPIC_API_KEY']\nend\n",
		"app/services/chat.rb":       "class Chat\n  def self.ask(prompt)\n    RubyLLM.chat(model: 'claude-sonnet-4-5').ask(prompt)\n  end\nend\n",
		"lib/gemini.rb":              "require 'langchain'\nLLM = Langchain::LLM::GoogleGemini.new(api_key: ENV['GEMINI_API_KEY'])\n",
		"lib/bedrock.rb":             "require 'aws-sdk-bedrockruntime'\nclient = Aws::BedrockRuntime::Client.new(region: 'eu-west-1')\nclient.converse(model_id: 'anthropic.claude-3-haiku-20240307-v1:0', messages: msgs)\n",
	})
	wantTiers(t, inv, map[string]string{
		"openai": TierCalled, "openrouter": TierCalled, "firecrawl": TierCalled, "anthropic": TierCalled,
		"google-gemini": TierCalled, "bedrock": TierCalled, "ruby-llm": TierMentioned, "langchain": TierMentioned,
	})
	if inv.Unanalysed["Ruby"] != 0 {
		t.Errorf("Ruby still listed as not analysed: %v", inv.Unanalysed)
	}
	if p := providerOf(inv, "bedrock"); p == nil || !contains(p.Regions, "eu-west-1") {
		t.Errorf("bedrock region missing: %+v", p)
	}
	if !strings.Contains(all, "app/services/llm/base.rb:4") {
		t.Error("the OpenAI::Client.new line is not cited")
	}
}

// C1: comments, =begin blocks and spec files are not evidence; a provider
// symbol names RubyLLM's vendor; a base URL from an env default is read.
func TestQA1219C1RubyNegatives(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/a.rb":      "# client = Anthropic::Client.new\nx = 1 # OpenAI::Client.new\n=begin\nGroq::Client.new\n=end\n",
		"app/b_spec.rb": "Cohere::Client.new(api_key: 'x')\n",
		"app/c.rb":      "RubyLLM.configure { |config| config.openrouter_api_key = ENV['OPENROUTER_API_KEY'] }\nRubyLLM.chat(model: 'openai/gpt-4o', provider: :openrouter).ask(q)\n",
		"app/d.rb":      "c = OpenAI::Client.new(uri_base: ENV.fetch('LLM_BASE', 'https://api.mistral.ai/v1'))\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": "", "groq": "", "cohere": "", "openrouter": TierCalled, "mistral": TierCalled})
}

// C1: Rails YAML config with ERB env reads (config/*.yml, *.yml.erb).
func TestQA1219C1RailsYAML(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"config/llm.yml.erb": "production:\n  uri_base: <%= ENV.fetch('LLM_URI_BASE', 'https://api.groq.com/openai/v1') %>\n  model: <%= ENV['LLM_MODEL'] %>\n",
		"config/ai.yml":      "default:\n  api_key: <%= ENV['OPENAI_API_KEY'] %>\n  model: gpt-4o-mini\n",
	})
	wantTiers(t, inv, map[string]string{"groq": TierCalled, "openai": TierMentioned})
}

// C4, A2, T3: prompts and outputs exported to an LLM tracing vendor are an
// AI-data subprocessor (AI-27): PostHog LLM analytics, Sentry AI monitoring,
// Langfuse through OTLP, and trace attributes that carry prompts.
func TestQA1219PromptTraceExports(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"server/ai-observability.ts": "import { OTLPTraceExporter } from \"@opentelemetry/exporter-trace-otlp-http\";\n" +
			"export const exporter = new OTLPTraceExporter({ url: `${host}/i/v0/ai/otel`, headers: { Authorization: `Bearer ${token}` } });\n",
		"server/agent.ts": "import { generateText } from \"ai\";\nimport { openai } from \"@ai-sdk/openai\";\n" +
			"export const run = (p: string) => generateText({ model: openai(\"gpt-4o\"), prompt: p, experimental_telemetry: { isEnabled: true, recordInputs: true } });\n",
		"src/instrument.ts": "import * as Sentry from \"@sentry/node\";\nSentry.init({ dsn, sendDefaultPii: true, integrations: [Sentry.vercelAIIntegration({ recordInputs: true, recordOutputs: true })] });\n",
		"lib/tracing.rb": "class Tracing\n  def exporter\n    OpenTelemetry::Exporter::OTLP::Exporter.new(endpoint: \"#{base}/api/public/otel/v1/traces\")\n  end\n\n" +
			"  def record(span, messages)\n    span.set_attribute('langfuse.observation.input', messages.to_json)\n  end\nend\n",
		"app/wrap.py": "from posthog.ai.openai import OpenAI\nclient = OpenAI(api_key=key, posthog_client=posthog)\n",
		"app/llm.py":  "import sentry_sdk\nfrom sentry_sdk.integrations.openai import OpenAIIntegration\nsentry_sdk.init(dsn=d, send_default_pii=True, integrations=[OpenAIIntegration(include_prompts=True)])\n",
	})
	wantTiers(t, inv, map[string]string{"posthog-ai": TierCalled, "sentry-ai": TierCalled, "langfuse": TierCalled})
	for _, id := range []string{"posthog-ai", "sentry-ai", "langfuse"} {
		if p := providerOf(inv, id); p == nil || !p.Subprocessor {
			t.Errorf("%s is not a subprocessor: %+v", id, p)
		}
	}
	for _, s := range []string{"PostHog", "Sentry", "Langfuse", "langfuse.observation.input", "recordInputs"} {
		if !strings.Contains(draftRow(all, "AI-27"), s) {
			t.Errorf("AI-27 does not name %q:\n%s", s, draftRow(all, "AI-27"))
		}
	}
}

// Plain product analytics and error monitoring are not AI-data subprocessors.
func TestQA1219PromptTraceNegatives(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/analytics.ts":  "import posthog from \"posthog-js\";\nposthog.capture(\"signup\", { plan });\n",
		"src/instrument.ts": "import * as Sentry from \"@sentry/node\";\nSentry.init({ dsn, sendDefaultPii: true });\n",
		"app/log.py":        "logger.info(\"deploy completion\")\n",
	})
	wantTiers(t, inv, map[string]string{"posthog-ai": "", "sentry-ai": ""})
}

// A1, W2: an integration catalog of community pieces / nodes (each uses a key
// the customer connects) and eval or integration-test folders are not the
// product: their vendors stay Mentioned. Product code next to them is read.
func TestQA1219CommunityAndEvalFolders(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"packages/pieces/community/claude/src/ask.ts":     "import Anthropic from \"@anthropic-ai/sdk\";\nexport const run = (k: string) => new Anthropic({ apiKey: k }).messages.create({ model: \"claude-sonnet-4-5\", messages: [] });\n",
		"packages/community-nodes/groq/node.ts":           "import Groq from \"groq-sdk\";\nexport const g = new Groq({ apiKey: key });\n",
		"ai_evals/core/judge.ts":                          "import { Mistral } from \"@mistralai/mistralai\";\nconst m = new Mistral({ apiKey: process.env.MISTRAL_API_KEY });\n",
		"integration_tests/ai_agent_tests/run.py":         "import cohere\nco = cohere.ClientV2()\n",
		"llm-evals/score.py":                              "from openai import OpenAI\nOpenAI().responses.create(model=\"gpt-4o\", input=x)\n",
		"packages/server/src/app/ai/agent.ts":             "import { createOpenRouter } from \"@openrouter/ai-sdk-provider\";\nexport const or = createOpenRouter({ apiKey: process.env.OPENROUTER_API_KEY });\n",
		"packages/server/src/app/community/moderation.py": "import openai\nopenai.OpenAI().moderations.create(input=post)\n",
	})
	wantTiers(t, inv, map[string]string{
		"anthropic": TierMentioned, "groq": TierMentioned, "mistral": TierMentioned, "cohere": TierMentioned,
		"openrouter": TierCalled, "openai": TierCalled,
	})
}

// Bench run 5 (BUGS.md 3, 4) and S1, S2: hosted search, scrape, vector,
// memory, speech and tracing vendors that builder apps ship one module each.
func TestBench5VendorTable(t *testing.T) {
	cases := map[string]string{
		"tavily":        "import requests, os\nr = requests.post(\"https://api.tavily.com/search\", json={\"query\": q}, headers={\"Authorization\": f\"Bearer {os.environ['TAVILY_API_KEY']}\"})\n",
		"exa":           "import httpx\nr = httpx.post(\"https://api.exa.ai/search\", json={\"query\": q})\n",
		"brave":         "import httpx\nr = httpx.get(\"https://api.search.brave.com/res/v1/web/search\", params={\"q\": q})\n",
		"searchapi":     "import requests\nr = requests.get(\"https://www.searchapi.io/api/v1/search\", params={\"q\": q})\n",
		"jina":          "import requests\nr = requests.get(\"https://r.jina.ai/\" + url)\n",
		"elasticsearch": "from langchain_elasticsearch import ElasticsearchStore\nstore = ElasticsearchStore(es_url=u, index_name=\"docs\", embedding=e)\n",
		"opensearch":    "from langchain_community.vectorstores import OpenSearchVectorSearch\nstore = OpenSearchVectorSearch(opensearch_url=u, index_name=\"docs\", embedding_function=e)\n",
		"upstash":       "from upstash_vector import Index\nindex = Index(url=os.environ[\"UPSTASH_VECTOR_REST_URL\"], token=t)\n",
		"couchbase":     "from langchain_couchbase import CouchbaseSearchVectorStore\nstore = CouchbaseSearchVectorStore(cluster=c, bucket_name=b, scope_name=s, collection_name=n, embedding=e, index_name=i)\n",
		"astra":         "from langchain_astradb import AstraDBVectorStore\nstore = AstraDBVectorStore(collection_name=\"c\", embedding=e, api_endpoint=ep, token=t)\n",
		"mongodb-atlas": "from langchain_mongodb import MongoDBAtlasVectorSearch\nstore = MongoDBAtlasVectorSearch(collection=c, embedding=e)\n",
		"azure-search":  "from azure.search.documents import SearchClient\nclient = SearchClient(endpoint=ep, index_name=\"docs\", credential=cred)\n",
		"zep":           "from zep_cloud.client import Zep\nzep = Zep(api_key=os.environ[\"ZEP_API_KEY\"])\n",
		"mem0":          "from mem0 import MemoryClient\nm = MemoryClient(api_key=os.environ[\"MEM0_API_KEY\"])\n",
		"assemblyai":    "import assemblyai as aai\nt = aai.Transcriber().transcribe(audio_url)\n",
		"deepgram":      "import httpx\nr = httpx.post(\"https://api.deepgram.com/v1/listen\", content=audio)\n",
		"unstructured":  "import requests\nr = requests.post(\"https://api.unstructuredapp.io/general/v0/general\", files={\"files\": f})\n",
		"arize-phoenix": "from phoenix.otel import register\ntp = register(project_name=\"app\", endpoint=\"https://app.phoenix.arize.com/v1/traces\")\n",
		"wandb-weave":   "import weave\nweave.init(\"team/app\")\n",
		"opik":          "from opik import track\n@track\ndef answer(q):\n    return q\n",
		"volcengine":    "from openai import OpenAI\nc = OpenAI(base_url=\"https://ark.cn-beijing.volces.com/api/v3\", api_key=k)\n",
		"inception":     "from openai import OpenAI\nc = OpenAI(base_url=\"https://api.inceptionlabs.ai/v1\", api_key=k)\n",
	}
	for id, src := range cases {
		t.Run(id, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"app/providers/" + strings.ReplaceAll(id, "-", "_") + ".py": src})
			wantTiers(t, inv, map[string]string{id: TierCalled})
		})
	}
	inv, _ := scanTree(t, map[string]string{"app/ark.py": cases["volcengine"]})
	if p := providerOf(inv, "volcengine"); p == nil || !contains(p.Regions, "cn-beijing") {
		t.Errorf("Volcengine region missing: %+v", p)
	}
}

// R1: a docs link is not a request. R2: an OpenAI-compatible client named
// for Azure (or sending an api-key header) is Azure, not OpenAI. R3: a dev
// tool that writes NAME=false into an env file is not the vendor being used.
// R4: a URL behind cfg.get(...) or "https://..." that reaches a request.
func TestBench5R1toR4(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app/model_metadata.py": "MODELS = {\"typesafe\": {\"provider_id\": \"typesafe\", \"api_docs_url\": \"https://docs.typesafe.ai/api\"}}\n"})
	if len(inv.Providers) != 0 {
		t.Errorf("R1: providers = %+v", inv.Providers)
	}
	inv, _ = scanTree(t, map[string]string{"search/provider.ts": "import { createOpenAICompatible } from \"@ai-sdk/openai-compatible\";\n" +
		"const p = createOpenAICompatible({ name: \"azure-foundry\", baseURL: cfg.endpoint, headers: { \"api-key\": cfg.apiKey } });\nexport const model = p.chatModel(\"gpt-5\");\n"})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCalled, "openai": ""})
	inv, _ = scanTree(t, map[string]string{"tools/ods/internal/devstack/envfile.go": "package devstack\n\nimport \"strings\"\n\nfunc rewrite(line string, out []string) []string {\n" +
		"\tswitch {\n\tcase strings.HasPrefix(line, \"LANGSMITH_TRACING=\"):\n\t\tout = append(out, \"LANGSMITH_TRACING=false\")\n\t}\n\treturn out\n}\n"})
	wantTiers(t, inv, map[string]string{"langsmith": TierMentioned})
	inv, _ = scanTree(t, map[string]string{"app/images.py": "IMAGE_CONNECTION_TYPES = (\"openai\", \"gemini\")\n\nasync def gen(cfg, client, body, key, conn_type):\n" +
		"    if conn_type == \"gemini\":\n        url = cfg.get(\"gemini.api_base_url\") or \"https://generativelanguage.googleapis.com/v1beta\"\n" +
		"        r = await client.post(f\"{url}/models/imagen:predict\", json=body, headers={\"x-goog-api-key\": key})\n"})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled})
}

// R5: a vendor's evidence starts with its client call in product code, not a
// package file, a model string or an example.
func TestBench5R5EvidenceOrder(t *testing.T) {
	_, all := scanTree(t, map[string]string{
		"package.json":         "{\"dependencies\": {\"openai\": \"^4\"}}\n",
		"examples/demo.ts":     "import OpenAI from \"openai\";\nnew OpenAI();\n",
		"core/hosting.py":      "MODELS = [\"gpt-4o\", \"gpt-4o-mini\"]\n",
		"services/moderate.py": "import openai\nopenai.OpenAI().moderations.create(input=x)\n",
	})
	i := strings.Index(all, "### OpenAI (")
	if i < 0 {
		t.Fatal("no OpenAI evidence section")
	}
	first := strings.SplitN(all[i:], "\n", 4)[2]
	if !strings.Contains(first, "services/moderate.py") {
		t.Errorf("first OpenAI evidence row = %q, want the client in services/moderate.py", first)
	}
}

// A8: one literal NUL in a normal-sized UTF-8 source file (lines.join('\x00'))
// does not make it binary; a NUL-heavy file still is.
func TestQA1219A8IsolatedNUL(t *testing.T) {
	pad := strings.Repeat("const filler = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';\n", 120)
	inv, _ := scanTree(t, map[string]string{
		"web/pills.tsx": "import Anthropic from \"@anthropic-ai/sdk\";\nconst c = new Anthropic();\nconst key = lines.join('\x00');\n" + pad,
		"web/blob.ts":   strings.Repeat("\x00\x01\x02", 200),
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})
	if inv.SkippedBinary != 1 {
		t.Errorf("SkippedBinary = %d, want 1 (web/blob.ts)", inv.SkippedBinary)
	}
}

// T5: a consumer app link in a listing ({ url: "https://claude.ai/..." }) is
// not an API endpoint; a request to it still is.
func TestQA1219T5ConsumerHostLinks(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/listings.ts": "import OpenAI from \"openai\";\nnew OpenAI();\nexport const L = [{ name: \"Claude\", url: \"https://claude.ai/settings/connectors\" }, { name: \"ChatGPT\", url: \"https://chatgpt.com/apps\" }];\n",
	})
	if p := providerOf(inv, "openai"); p == nil || contains(p.Endpoints, "chatgpt.com") {
		t.Errorf("chatgpt.com listed as an endpoint: %+v", p)
	}
	if tierOf(inv, "anthropic") == TierCalled {
		t.Error("a claude.ai link made Anthropic Called")
	}
}

// W1: Rust is read: Cargo.toml crates, base-URL constants, a base URL
// returned by a getter's match arm, rig / async-openai clients, Bedrock.
func TestQA1219W1Rust(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"backend/Cargo.toml": "[package]\nname = \"svc\"\n\n[dependencies]\nasync-openai = \"0.28\"\nrig-core = { version = \"0.9\" }\naws-sdk-bedrockruntime = \"1\"\n\n[dev-dependencies]\nqdrant-client = \"1\"\n",
		"backend/src/providers.rs": `// AI providers
pub const DEEPSEEK_BASE_URL: &str = "https://api.deepseek.com/v1";

pub enum AIProvider { DeepSeek, Groq, Mistral }

impl AIProvider {
    pub async fn get_base_url(&self) -> Result<String> {
        match self {
            AIProvider::DeepSeek => Ok(DEEPSEEK_BASE_URL.to_string()),
            AIProvider::Groq => Ok("https://api.groq.com/openai/v1".to_string()),
            AIProvider::Mistral => Ok("https://api.mistral.ai/v1".to_string()),
        }
    }
}

fn docs() -> &'static str { "https://api.together.xyz/v1" } // a docs table, not a getter
`,
		"backend/src/agent.rs": "use rig::providers::anthropic;\n\npub fn agent() {\n    let client = anthropic::Client::from_env();\n}\n\n" +
			"#[cfg(test)]\nmod tests {\n    #[test]\n    fn vertex() {\n        let base_url = \"https://us-central1-aiplatform.googleapis.com/v1\";\n    }\n}\n",
		"backend/src/chat.rs":    "use async_openai::{Client, config::OpenAIConfig};\n\npub async fn ask(req: Req) {\n    let client = Client::with_config(OpenAIConfig::new().with_api_base(\"https://openrouter.ai/api/v1\"));\n    let r = client.chat().create(req).await;\n}\n",
		"backend/src/bedrock.rs": "use aws_sdk_bedrockruntime as bedrock;\n\npub async fn run(conf: &aws_config::SdkConfig) {\n    let c = aws_sdk_bedrockruntime::Client::new(conf);\n    c.converse().model_id(\"anthropic.claude-3-haiku-20240307-v1:0\").send().await;\n}\n",
	})
	wantTiers(t, inv, map[string]string{
		"deepseek": TierCalled, "groq": TierCalled, "mistral": TierCalled, "together": TierMentioned,
		"anthropic": TierCalled, "openrouter": TierCalled, "bedrock": TierCalled, "qdrant": "", "rig": TierMentioned, "google-vertex": "",
	})
	if inv.Unanalysed["Rust"] != 0 {
		t.Errorf("Rust still listed as not analysed: %v", inv.Unanalysed)
	}
}

// A URL returned by a function named for a base URL is an address in Python
// too; one returned by another function stays a mention.
func TestBaseURLGetterReturn(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app/llm.py": "def get_base_url(provider):\n    if provider == \"groq\":\n        return \"https://api.groq.com/openai/v1\"\n\ndef pricing_page():\n    return \"https://api.mistral.ai/v1\"\n"})
	wantTiers(t, inv, map[string]string{"groq": TierCalled, "mistral": TierMentioned})
}

// T2: an AI SDK factory passed by reference to a builder is a client, like
// one called in place. A type-only use or an import alone is not.
func TestQA1219T2FactoryByReference(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/factory.ts": "import { createAnthropic } from \"@ai-sdk/anthropic\";\nimport { createGroq } from \"@ai-sdk/groq\";\n" +
		"import { createMistral } from \"@ai-sdk/mistral\";\nexport type M = typeof createMistral;\n" +
		"export function build(c: Cfg) {\n  switch (c.npm) {\n    case \"a\":\n      return this.buildStandardProvider(c, createAnthropic);\n" +
		"    case \"g\":\n      return this.buildStandardProvider(c, createGroq, { middleware: m });\n  }\n}\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "groq": TierCalled, "mistral": TierMentioned})
}
