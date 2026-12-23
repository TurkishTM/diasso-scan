package scanner

import "testing"

// Regression fixtures from the hand check of the 50-app AI vendors report
// (docs/QA-1219-report50.md, causes W1-W7 and M1-M2). Made-up code only; keys
// are fakes.

// W1: a vendor SDK client built with a base URL from config, a local server
// or another vendor's gateway does not send to the SDK's vendor.
func TestReport50W1SDKBaseURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		// createMistral pointed at a Vertex URL (shorthand baseURL)
		"src/vertex.ts": "import { createMistral } from '@ai-sdk/mistral';\n" +
			"export const m = (baseURL: string, model: string) => createMistral({ apiKey: '', baseURL })(model);\n",
		// GoogleGenAI pointed at a local LiteRT server
		"src/local.ts": "import { GoogleGenAI } from '@google/genai';\n" +
			"export class Local {\n  constructor(host: string) {\n    this.client = new GoogleGenAI({\n      apiKey: 'no-key',\n      httpOptions: { baseUrl: host },\n    });\n  }\n}\n",
		// NVIDIA's LangChain class pointed at LM Studio
		"app/lmstudio.py": "from langchain_nvidia_ai_endpoints import NVIDIAEmbeddings\n" +
			"def build(self):\n    return NVIDIAEmbeddings(model=self.model, base_url=self.base_url)\n",
		// a gateway path under a maker's origin is not Azure
		"src/gw.ts": "import { createDeepSeek } from '@ai-sdk/deepseek';\n" +
			"export const p = createDeepSeek({ apiKey: k, baseURL: `${origin()}/gateway/openai/v1` });\n",
		// an Anthropic client with a computed base URL (shorthand)
		"src/mantle.ts": "import Anthropic from '@anthropic-ai/sdk';\n" +
			"export const c = (baseURL: string) => new Anthropic({ apiKey: null, baseURL });\n",
	})
	// A carrier SDK's import moves to where its client points (resolve), so
	// Gemini and Anthropic drop out; the others stay mentioned.
	wantTiers(t, inv, map[string]string{"mistral": TierMentioned, "google-gemini": "", "nvidia": TierMentioned,
		"deepseek": TierMentioned, "azure-openai": "", "anthropic": ""})
	// An optional override keeps the vendor (TestGate4R5BaseURLOverride); a literal vendor host names that vendor.
	inv, _ = scanTree(t, map[string]string{"src/a.ts": "import { createGoogleGenerativeAI } from '@ai-sdk/google';\n" +
		"export const g = createGoogleGenerativeAI({ baseURL: process.env.GEMINI_BASE_URL });\n" +
		"import { createMistral } from '@ai-sdk/mistral';\nexport const m = createMistral({ baseURL: 'https://api.groq.com/openai/v1' });\n"})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled, "groq": TierCalled, "mistral": TierMentioned})
	// A conditional spread is optional too (chatbox's Vercel AI Gateway provider).
	inv, _ = scanTree(t, map[string]string{"src/gw.ts": "import { createOpenRouter } from '@openrouter/ai-sdk-provider';\n" +
		"export const p = (o) => createOpenRouter({\n  apiKey: o.key,\n  ...(o.apiHost ? { baseURL: o.apiHost } : {}),\n});\n"})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
}

// W2: test sources, test data and static-site data files are not the product.
func TestReport50W2TestAndSiteData(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"crates/runtime/src/config/tests.rs": "fn t() {\n    let c = r#\"\nbase_url = \"https://dashscope-intl.aliyuncs.com/compatible-mode/v1\"\n\"#;\n}\n",
		"crates/app/src/client_tests.rs":     "const U: &str = \"https://api.openai.com/v1\";\nfn t() { reqwest::Client::new().post(U); }\n",
		"backend/copilot/_test_data.py": "import anthropic, httpx\ndef err():\n" +
			"    r = httpx.Response(400, request=httpx.Request(\"POST\", \"https://api.anthropic.com/v1/messages\"))\n" +
			"    return anthropic.BadRequestError(\"x\", response=r, body=None)\n",
		"aider/website/_data/leaderboard.yml":                  "- command: OPENAI_API_BASE=https://api.hyperbolic.xyz/v1/ aider --model openai/x\n",
		"crates/config/src/route/providers-export.golden.json": "{\"together\": {\"base_url\": \"https://api.together.xyz/v1\"}}\n",
	})
	wantTiers(t, inv, map[string]string{"dashscope": "", "openai": "", "anthropic": "", "hyperbolic": TierMentioned, "together": ""})
	// Product Rust code with a &'static str base URL is still read.
	inv, _ = scanTree(t, map[string]string{"src/provider.rs": "pub const GROQ_BASE_URL: &'static str = \"https://api.groq.com/openai/v1\";\n"})
	wantTiers(t, inv, map[string]string{"groq": TierCalled})
}

// W3: help, docs and sign-up links, and example strings in UI text, are not
// requests, even on a vendor's API host.
func TestReport50W3HelpLinks(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/settings/registry.ts": "export const P = {\n  together: {\n    signupUrl: \"https://api.together.ai/settings/api-keys\",\n  },\n" +
			"  helicone: { docsUrl: \"https://helicone.ai/models\" },\n  perplexity: { helpUrl: 'https://www.perplexity.ai/account/api/keys' },\n}\n",
		"app/registry.py": "P = dict(\n    docs_url=\"https://openrouter.ai/keys\",\n)\n",
		"src/Editor.tsx":  "export const E = () => <Field fieldKey=\"LLM_BASE_URL\"\n  examples={['LLM_DEEPSEEK_BASE_URL=https://api.deepseek.com']} />\n",
	})
	wantTiers(t, inv, map[string]string{"together": TierMentioned, "helicone": TierMentioned, "openrouter": TierMentioned,
		"deepseek": TierMentioned, "endpoint:www.perplexity.ai": ""})
	// A real base URL is still sent.
	inv, _ = scanTree(t, map[string]string{"app/c.py": "from openai import OpenAI\nc = OpenAI(base_url=\"https://openrouter.ai/api/v1\")\n"})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
}

// W4: embedded stores and in-process embedding models send nothing out.
func TestReport50W4LocalModes(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"cmd/vector.py": "import qdrant_client\ndef c(p):\n    return qdrant_client.QdrantClient(path=p.path)\n",
		"rag/help.py": "from llama_index.embeddings.huggingface import HuggingFaceEmbedding\n" +
			"m = HuggingFaceEmbedding(model_name=\"BAAI/bge-small-en-v1.5\")\n",
		"rag/qa.py": "from langchain.embeddings.huggingface import HuggingFaceEmbeddings\nHuggingFaceEmbeddings(model_name=\"x/y\")\n",
	})
	wantTiers(t, inv, map[string]string{"qdrant": TierMentioned, "huggingface": "", "hf-local": TierCalled})
	inv, _ = scanTree(t, map[string]string{"cmd/vector.py": "import qdrant_client\nc = qdrant_client.QdrantClient(url=\"https://x.cloud.qdrant.io\")\n"})
	wantTiers(t, inv, map[string]string{"qdrant": TierCalled})
}

// W5: the app's own class that shares a vendor SDK's name, an SDK's private
// helper and an SDK exception are not clients.
func TestReport50W5OwnNames(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"nanobot/nanobot.py": "from nanobot.sdk.clients import MemoryClient, RuntimeClient\nclass N:\n    def __init__(self, loop):\n        self.memory = MemoryClient(loop)\n",
		"src/providers/minimax.ts": "import OpenAI from './models/openai'\n" +
			"export const make = (c) => new OpenAI({ apiKey: c.key, apiHost: c.host, model: c.model })\n",
		"blocks/exa/contents.py": "from .helpers import (\n    CostDollars,\n    ExaSearchResults,\n)\nOUT = [ExaSearchResults(id=\"1\", text=\"t\")]\n",
		"models/vllm.py":         "from langchain_openai.chat_models.base import _create_usage_metadata\nu = _create_usage_metadata(t, s)\n",
	})
	wantTiers(t, inv, map[string]string{"mem0": "", "openai": TierMentioned, "exa": ""})
	// The vendor's own package is still the vendor.
	inv, _ = scanTree(t, map[string]string{"app/mem.py": "from mem0 import MemoryClient\nm = MemoryClient(api_key=k)\n"})
	wantTiers(t, inv, map[string]string{"mem0": TierCalled})
}

// W6: env names in an allowlist, a "<NAME>" placeholder or a JSON catalog do
// not switch a tracing vendor on.
func TestReport50W6EnvLists(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"terminal/policy.py":          "PASS = (\n    \"COHERE_API_KEY\", \"XAI_API_KEY\", \"HELICONE_API_KEY\",\n)\n",
		"credentials/Opik.ts":         "export const fields = [{ name: 'opikApiKey', placeholder: '<OPIK_API_KEY>' }]\n",
		"data/provider_metadata.json": "[{\"id\": \"helicone\", \"env\": [\n  \"LANGFUSE_SECRET_KEY\"\n]}]\n",
	})
	wantTiers(t, inv, map[string]string{"helicone": TierMentioned, "opik": TierMentioned, "langfuse": TierMentioned})
	// A read still counts.
	inv, _ = scanTree(t, map[string]string{"app/t.py": "import os\nkey = os.environ[\"HELICONE_API_KEY\"]\n"})
	wantTiers(t, inv, map[string]string{"helicone": TierCalled})
}

// W7: a base URL in a plugin / provider manifest configures the client; a
// front-end preset JSON stays data (TestGate4R4LocaleJSON).
func TestReport50M2ManifestJSON(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"extensions/fireworks/openclaw.plugin.json": "{\"providers\": {\"fireworks\": {\n  \"baseUrl\": \"https://api.fireworks.ai/inference/v1\",\n  \"docs\": \"https://api.together.xyz/docs\"\n}}}\n",
		"assets/provider_descriptors.json":          "{\"stepfun\": {\"base_url\": \"https://api.stepfun.ai/v1\"}}\n",
	})
	wantTiers(t, inv, map[string]string{"fireworks": TierCalled, "stepfun": TierCalled, "together": TierMentioned})
}

// M1: vendors the report found only as "Unlisted AI endpoint <host>".
func TestReport50M1NewVendors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/constant.ts": "export const STABILITY_BASE_URL = \"https://api.stability.ai\";\n" +
			"export const AI302_BASE_URL = \"https://api.302.ai\";\n" +
			"const r = await fetch(`https://fal.run/fal-ai/${model}`, { method: 'POST' });\n" +
			"const c = await fetch(`https://api.cloudflare.com/client/v4/accounts/${id}/ai/v1/chat/completions`, { method: 'POST' });\n",
		"app/providers.py": "import edge_tts\nasync def say(t):\n    await edge_tts.Communicate(t).save(\"o.mp3\")\n" +
			"P = dict(default_api_base=\"https://api.xiaomimimo.com/v1\")\n",
		"src/search.py": "import requests\nrequests.post(\"https://api.bocha.cn/v1/web-search\", json=q)\n",
	})
	wantTiers(t, inv, map[string]string{"stability": TierCalled, "ai302": TierCalled, "fal": TierCalled, "cloudflare-ai": TierCalled,
		"edge-tts": TierCalled, "xiaomi-mimo": TierCalled, "bocha": TierCalled})
	for _, p := range inv.Providers {
		if len(p.ID) > 9 && p.ID[:9] == "endpoint:" {
			t.Errorf("still unlisted: %s", p.ID)
		}
	}
}
