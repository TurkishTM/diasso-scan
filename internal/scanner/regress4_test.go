package scanner

import (
	"bytes"
	"strings"
	"testing"
)

// Regression fixtures from QA review round 4 (fx/r1-r5, f4, f5) and
// its Medium / Low findings. Each test is named after its fixture.

// H1: a vendor host in a comparison or a host table is a mention, not a call.
func TestGate4R1HostComparisons(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/brand.ts": "export const providerHosts = [\n  ['api.perplexity.ai', 'perplexity'],\n  ['api.together.xyz', 'together'],\n" +
			"  ['api.fireworks.ai', 'fireworks'],\n];\nexport const isVercel = (u: string) => u.includes('ai-gateway.vercel.sh');\n",
		"src/hosts.py": "from openai import OpenAI\nclient = OpenAI()\nclient.chat.completions.create(model=\"gpt-4o\", messages=[])\n" +
			"def is_groq(url): return url.startswith(\"https://api.groq.com\")\ndef is_cerebras(url): return url == \"https://api.cerebras.ai/v1\"\n" +
			"def is_x(u): return u is not None and u.startswith(\"https://api.x.ai/v1\")\nhost = urlparse(u).hostname\nok = host == \"api.deepinfra.com\"\n",
	})
	if got := confirmed(inv); got != "openai" {
		t.Errorf("confirmed = %q, want openai only", got)
	}
	for _, id := range []string{"cerebras", "fireworks", "groq", "perplexity", "together", "vercel-ai-gateway", "xai", "deepinfra"} {
		if tierOf(inv, id) != TierMentioned {
			t.Errorf("%s tier = %q, want mentioned", id, tierOf(inv, id))
		}
	}
	// The structural shapes still count: a request, a base-URL setting, a
	// constant that reaches a request.
	inv, _ = scanTree(t, map[string]string{
		"a.py":  "import requests\nr = requests.post(\"https://api.groq.com/openai/v1/chat/completions\", json=b)\n",
		"b.ts":  "export const r = await fetch(`https://api.together.xyz/v1/chat/completions`, { method: \"POST\" });\n",
		"c.py":  "CEREBRAS_URL = \"https://api.cerebras.ai/v1/chat/completions\"\n\ndef go(b):\n    return httpx.post(CEREBRAS_URL, json=b)\n",
		"d.go":  "package x\n\nconst fwURL = \"https://api.fireworks.ai/inference/v1\"\n\nfunc f() { http.Post(fwURL, \"application/json\", nil) }\n",
		"e.ts":  "const settings = { baseURL: process.env.PPLX_URL ?? \"https://api.perplexity.ai\" };\n",
		"f.py":  "XAI_BASE_URL = \"https://api.x.ai/v1\"\n",
		"g.yml": "llm:\n  base_url: https://api.deepinfra.com/v1/openai\n",
		// mods YAML, a wrapper fetcher, a new URL( that reaches fetch(, a url key, a multi-line default.
		"h.yml": "apis:\n  mistral:\n    base-url: https://api.mistral.ai/v1\n",
		"i.ts":  "const json = await fetchJson('https://api.openai.com/v1/models', { Authorization: k });\nconst u = new URL(\n  'https://generativelanguage.googleapis.com/v1beta/models'\n);\nawait fetch(u);\n",
		"j.ts":  "export const m = createModel({\n  provider,\n  url: \"https://api.anthropic.com/v1/messages\",\n});\n",
		"k.js":  "function tts(s, voice) {\n  let url =\n    s?.url ||\n    `https://api.elevenlabs.io/v1/text-to-speech/${voice}`;\n  return [url];\n}\n",
		"m.go":  "package g\n\nfunc DefaultConfig(model string) Config {\n\treturn Config{\n\t\tBaseURL: fmt.Sprintf(\"https://generativelanguage.googleapis.com/v1beta/models/%s\", model),\n\t}\n}\n",
		// Not sent: an object argument that is not an address key.
		"l.ts": "await fetch(u, { headers: { Referer: \"https://api.cohere.com\" } });\n",
	})
	if got := confirmed(inv); got != "anthropic,cerebras,deepinfra,elevenlabs,fireworks,google-gemini,groq,mistral,openai,perplexity,together,xai" {
		t.Errorf("structural hosts: confirmed = %q", got)
	}
}

// mods google.go: a URL built with fmt.Sprintf inside BaseURL: is sent.
// fabric: a URL passed to a client constructor is sent.
func TestGate4R1ClientArgBaseURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"internal/google/google.go": "package google\n\nfunc DefaultConfig(model, tok string) Config {\n\treturn Config{\n" +
		"\t\tBaseURL: fmt.Sprintf(\"https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?key=%s\", model, tok),\n\t}\n}\n"})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled})
	// fabric perplexity.go: a client constructor that takes the base URL.
	inv, _ = scanTree(t, map[string]string{"perplexity.go": "package p\n\nfunc NewClient() *Client {\n" +
		"\treturn &Client{openai.NewClientCompatibleWithResponses(\"Perplexity\", \"https://api.perplexity.ai/v1\", true, nil)}\n}\n"})
	wantTiers(t, inv, map[string]string{"perplexity": TierCalled})
}

// H2: a function named gateway( is not Vercel AI Gateway; generated .d.ts is
// not code; the import from "ai" / @ai-sdk/gateway is what makes it one.
func TestGate4R2GatewayName(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/server.ts": "import express from \"express\";\nimport { gateway } from \"./api-gateway\";\nconst app = express();\n" +
			"const r = gateway(config);\napp.use(gateway(\"payments\"));\n",
		"worker-configuration.d.ts": "interface Ai {\n  gateway(gatewayId: string): AiGateway;\n}\n",
	})
	if len(inv.Providers) != 0 {
		t.Errorf("providers = %+v, want none", inv.Providers)
	}
	for _, src := range []string{
		"import { gateway } from \"ai\";\nexport const m = gateway(\"openai/gpt-5\");\n",
		"import { createGateway } from \"@ai-sdk/gateway\";\nconst g = createGateway({});\nexport const m = g(\"x\");\n",
	} {
		inv, _ = scanTree(t, map[string]string{"lib/ai.ts": src})
		wantTiers(t, inv, map[string]string{"vercel-ai-gateway": TierCalled})
	}
	// Other bare-name call shapes need their client in the file.
	inv, _ = scanTree(t, map[string]string{
		"package.json": `{"dependencies":{"@huggingface/inference":"2","@openrouter/ai-sdk-provider":"1"}}`,
		"client.js":    "class C {\n  async send(p) {\n    return this.chatCompletion(p);\n  }\n}\n",
		"openai.js":    "import { OpenRouter } from \"@openrouter/ai-sdk-provider\";\nfunction streamText(t) { return t; }\nstreamText(part.text);\n",
	})
	if tierOf(inv, "huggingface") == TierCalled || confirmed(inv) != "" {
		t.Errorf("bare-name call shapes confirmed %q (hf %q)", confirmed(inv), tierOf(inv, "huggingface"))
	}
}

// H3 + S-M1: the word "BYOK" anywhere changes nothing; --fail-on-added sees
// a new vendor and every customer-key change.
func TestGate4R3ByokWordAndFailOnAdded(t *testing.T) {
	r3d := map[string]string{
		"app/llm/openrouter.py": "OPEN_ROUTER_BASE_URL = \"https://openrouter.ai/api/v1\"\n",
		"app/llm/client.py": "import os\nfrom openai import OpenAI\ndef build(model):\n    # the server's own key from the environment\n" +
			"    return OpenAI(api_key=os.environ[model.api_key_env], base_url=model.base_url)\n",
		"app/models/deepseek.yaml": "provider: openai_compatible\napi_key_env: DEEPSEEK_API_KEY\nbase_url: https://api.deepseek.com/v1\n",
	}
	r3c := map[string]string{"app/notes.py": "def cost(user_api_key):\n    \"\"\"user_api_key: BYOK key, threaded for cost attribution.\"\"\"\n    return 0\n" +
		"# bring your own key\nBYOK = True\nLABEL = \"byok llm_api_keys\"\n"}
	for k, v := range r3d {
		r3c[k] = v
	}
	d, _ := scanTree(t, r3d)
	c, _ := scanTree(t, r3c)
	for _, inv := range []*Inventory{d, c} {
		wantTiers(t, inv, map[string]string{"deepseek": TierCalled, "openrouter": TierCalled})
	}
	if ch := Diff(d, c); len(ch) != 0 {
		t.Errorf("BYOK word changed the inventory: %+v", ch)
	}
	r3e := map[string]string{"app/llm/groq.py": "GROQ_BASE = \"https://api.groq.com/openai/v1\"\n"}
	for k, v := range r3c {
		r3e[k] = v
	}
	e, _ := scanTree(t, r3e)
	if ch := Diff(d, e); len(ch) != 1 || ch[0].Op != "added" || ch[0].Provider.ID != "groq" {
		t.Errorf("r3d -> r3e diff = %+v, want Groq added", ch)
	}

	// Customer key needs that vendor's client built only with a key passed
	// in, plus a key store; a move into or out of the tier is a change.
	own := map[string]string{"ai.ts": "import { createAnthropic } from \"@ai-sdk/anthropic\";\nexport const a = createAnthropic({});\n"}
	byok := map[string]string{
		"db/schema.ts": "export const llmApiKeys = pgTable(\"llm_api_keys\", { id: text(\"id\"), secret: text(\"secret\") });\n",
		"ai.ts":        "import { createAnthropic } from \"@ai-sdk/anthropic\";\nexport function build(p) {\n  return createAnthropic({ apiKey: p.apiKey });\n}\n",
	}
	o, _ := scanTree(t, own)
	b, _ := scanTree(t, byok)
	wantTiers(t, b, map[string]string{"anthropic": TierCustomerKey})
	ch := Diff(o, b)
	ops := []string{}
	for _, x := range ch {
		ops = append(ops, x.OpText()+" "+x.Provider.ID)
	}
	if strings.Join(ops, ";") != "added (customer-key) anthropic;removed anthropic" {
		t.Errorf("tier move diff = %v", ops)
	}
	var page bytes.Buffer
	WriteChanges(&page, o, b, ch)
	if !strings.Contains(page.String(), "**Added (customer-key):** Anthropic") || !strings.Contains(page.String(), clientConfirms) {
		t.Errorf("changes page:\n%s", page.String())
	}
	// Without a key store the same client is the service's own.
	delete(byok, "db/schema.ts")
	b, _ = scanTree(t, byok)
	wantTiers(t, b, map[string]string{"anthropic": TierCalled})
}

// H1: placeholder hosts in translation files are never requests.
func TestGate4R4LocaleJSON(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"locales/en.json":     "{ \"settings\": { \"baseUrl\": \"https://api.mistral.ai/v1\", \"help\": \"e.g. https://api.together.xyz/v1\" } }\n",
		"src/i18n/fr.yml":     "base_url: https://api.groq.com/openai/v1\n",
		"frontend/model.json": "{\"baseURL\": \"https://api.deepseek.com\"}\n",
		"src/app.py":          "from openai import OpenAI\nOpenAI().chat.completions.create(model=\"gpt-4o\", messages=[])\n",
	})
	if confirmed(inv) != "openai" {
		t.Errorf("confirmed = %q, want openai", confirmed(inv))
	}
	wantTiers(t, inv, map[string]string{"mistral": TierMentioned, "together": TierMentioned, "groq": TierMentioned, "deepseek": TierMentioned})
}

// H4: an optional base-URL override keeps the SDK's own vendor.
func TestGate4R5BaseURLOverride(t *testing.T) {
	for name, src := range map[string]map[string]string{
		"ts": {"src/agent.ts": "import { createAnthropic } from \"@ai-sdk/anthropic\";\nimport { generateText } from \"ai\";\n" +
			"const anthropic = createAnthropic({ baseURL: process.env.ANTHROPIC_BASE_URL });\n" +
			"export const run = (p: string) => generateText({ model: anthropic(\"claude-sonnet-4-5\"), prompt: p });\n"},
		"py": {"src/agent2.py": "import os, anthropic\nclient = anthropic.Anthropic(base_url=os.environ.get(\"ANTHROPIC_BASE_URL\"))\n" +
			"client.messages.create(model=\"claude-sonnet-4-5\", max_tokens=10, messages=[])\n"},
		"spread": {"p.ts": "import { createAnthropic } from \"@ai-sdk/anthropic\";\nexport const f = createAnthropic({\n" +
			"  ...(configuredBaseUrl && { baseURL: configuredBaseUrl }),\n  headers: { \"User-Agent\": ua },\n});\n"},
	} {
		inv, out := scanTree(t, src)
		wantTiers(t, inv, map[string]string{"anthropic": TierCalled, configEndpoint: TierUnlisted})
		if !strings.Contains(out, "Endpoint may be overridden by config") {
			t.Errorf("%s: override note missing", name)
		}
	}
	// A required setting (os.environ["X"]) still does not name the vendor.
	inv, _ := scanTree(t, map[string]string{"a.py": "import os\nfrom openai import OpenAI\nc = OpenAI(base_url=os.environ[\"LLM_BASE_URL\"])\n"})
	wantTiers(t, inv, map[string]string{"openai": "", configEndpoint: TierUnlisted})
}

// H5: docstrings and inline /* */ blocks are not code.
func TestGate4F4CommentsAndDocstrings(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/c.ts": "// import Groq from \"groq-sdk\";\n/*\nconst c = new Anthropic();\nawait fetch(\"https://api.mistral.ai/v1/chat\");\n*/\n" +
			"/** @example new Together().chat.completions.create({model: \"x\"}) */\n" +
			"export const x = 1; /* new Anthropic() */ // fetch(\"https://api.deepseek.com/v1/chat/completions\")\n" +
			"export const u = \"/* not a comment */\";\n",
		"src/c.py": "# from openai import OpenAI\n\"\"\"\nExample:\n    import anthropic\n    client = anthropic.Anthropic()\n" +
			"    client.messages.create(model=\"claude-sonnet-4-5\")\n\"\"\"\ndef f():\n" +
			"    '''from mistralai import Mistral; Mistral().chat.complete(model=\"mistral-large-latest\")'''\n    return 1  # cohere.Client()\n" +
			"class K:\n    r\"\"\"Uses ChatGroq(model=\"llama-3.3-70b-versatile\")\n    and requests.post(\"https://api.groq.com/x\").\"\"\"\n",
		"src/c.go": "package main\n/* resp, _ := client.Chat.Completions.New(ctx, ...) to https://api.openai.com/v1 */\nfunc main() {}\n",
	})
	if len(inv.Providers) != 0 {
		t.Errorf("providers from comments / docstrings: %+v", inv.Providers)
	}
	// Code after a closing docstring or comment is still read.
	inv, _ = scanTree(t, map[string]string{"a.py": "\"\"\"Module doc.\"\"\"\nimport anthropic\nanthropic.Anthropic().messages.create(model=\"claude-sonnet-4-5\", messages=m)\n",
		"b.ts": "/* setup */ import Groq from \"groq-sdk\";\n/* x */ export const g = new Groq(); /* y */\n"})
	if confirmed(inv) != "anthropic,groq" {
		t.Errorf("code after a comment lost: %q", confirmed(inv))
	}
}

// L5: testutil/ and testing/ hold test helpers, not product code.
func TestGate4F5TestHelpers(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/testutil/fake_llm.go":   "package testutil\nimport \"github.com/cohere-ai/cohere-go/v2/client\"\nvar c = client.NewClient()\n",
		"testing/mistral_harness.py": "from mistralai import Mistral\nMistral(api_key=\"x\").chat.complete(model=\"mistral-large-latest\", messages=[])\n",
		"pkg/testutils/anthropic.py": "import anthropic\nanthropic.Anthropic().messages.create(model=\"claude-sonnet-4-5\", messages=[])\n",
		"src/test-utils/groq.ts":     "import Groq from \"groq-sdk\";\nexport const g = new Groq();\n",
		"src/app.py":                 "from openai import OpenAI\nOpenAI().chat.completions.create(model=\"gpt-4o\", messages=[])\n",
	})
	if confirmed(inv) != "openai" || tierOf(inv, "cohere") != "" || tierOf(inv, "mistral") != "" || tierOf(inv, "groq") != "" {
		t.Errorf("confirmed = %q", confirmed(inv))
	}
}

// M1: go-openai DefaultAzureConfig is Azure OpenAI, not OpenAI.
func TestGate4M1GoOpenAIAzure(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"pkg/ai/azureopenai.go": "package ai\n\nimport (\n\t\"github.com/sashabaranov/go-openai\"\n)\n\n" +
		"func (c *AzureAIClient) Configure(token, baseURL string) {\n\tdefaultConfig := openai.DefaultAzureConfig(token, baseURL)\n" +
		"\tclient := openai.NewClientWithConfig(defaultConfig)\n\tclient.CreateChatCompletion(ctx, req)\n}\n"})
	if confirmed(inv) != "azure-openai" {
		t.Errorf("confirmed = %q, want azure-openai", confirmed(inv))
	}
}

// M2: a client class returned by a factory; Gemini SDK pointed at Vertex.
func TestGate4M2FactoryAndVertexConfig(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"chats.py": "class LCAnthropicChat:\n    def _get_lc_class(self):\n        try:\n" +
		"            from langchain_anthropic import ChatAnthropic\n        except ImportError:\n            raise ImportError(\"x\")\n\n        return ChatAnthropic\n\n" +
		"class LCGeminiChat:\n    def _get_lc_class(self):\n        from langchain_google_genai import ChatGoogleGenerativeAI\n        return ChatGoogleGenerativeAI\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "google-gemini": TierCalled})
	inv, _ = scanTree(t, map[string]string{"resolver.py": "from llama_index.llms.google_genai import GoogleGenAI\n" +
		"from llama_index.llms.google_genai.base import VertexAIConfig\n" +
		"def build(model, creds, project, location):\n    return GoogleGenAI(\n        model=model,\n" +
		"        vertexai_config=VertexAIConfig(credentials=creds, project=project, location=location),\n    )\n"})
	wantTiers(t, inv, map[string]string{"google-vertex": TierCalled})
	if tierOf(inv, "google-gemini") == TierCalled {
		t.Error("Vertex-configured client counted as the Gemini API")
	}
}

// M3: LangChain JS .bindTools( is tool use.
func TestGate4M3BindTools(t *testing.T) {
	_, out := scanTree(t, map[string]string{"src/generate-posts.ts": "import { ChatAnthropic } from \"@langchain/anthropic\";\n" +
		"const model = new ChatAnthropic({\n  model: \"claude-sonnet-4-5\",\n}).bindTools([{ name: \"write_post\", schema }]);\n"})
	if !strings.Contains(out, "Yes: the code defines tools") {
		t.Error(".bindTools( not reported as tool use")
	}
}

// M4: a client or HTTP call to a host outside the table, from AI-related
// code, is an unlisted AI endpoint (the README promise).
func TestGate4M4UnlistedEndpoints(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"api/tools/FluxAPI.js": "const axios = require('axios');\nconst { Tool } = require('@librechat/agents/langchain/tools');\n" +
			"class FluxAPI extends Tool {\n  constructor() {\n    super();\n    this.baseUrl = process.env.FLUX_API_BASE_URL || 'https://api.bfl.ai';\n  }\n" +
			"  async run(p) {\n    return axios.post(`${this.baseUrl}/v1/flux`, p);\n  }\n}\n",
		"docsgpt/llm/docsgpt_provider.py": "from docsgpt.llm.openai import OpenAILLM\n\nDOCSGPT_BASE_URL = \"https://oai.arc53.com\"\n\n" +
			"class DocsGPTAPILLM(OpenAILLM):\n    def __init__(self, *args, **kwargs):\n        super().__init__(\n            base_url=DOCSGPT_BASE_URL,\n            **kwargs,\n        )\n",
		"lib/braintrust.ts": "import { initLogger } from \"braintrust\";\nexport const logger = initLogger({ projectName: \"x\" });\n",
		"billing/pay.py":    "import requests\nrequests.post(\"https://api.payments-example.com/v1/charge\", json=b)\n",
		// Web pages in provider metadata are not endpoints; an API-shaped url is.
		"app/rag/provider.py": "from llama_index.llms.openai import OpenAI\nP = dict(\n    provider_url=\"https://platform.openai.com\",\n" +
			"    docs_url=\"https://docs.vendor-x.com/llm\",\n    url=\"https://api.decide-x.com/v1/systemone\",\n)\n",
	})
	// api.bfl.ai is in the table since the report-50 hand check (Black Forest Labs).
	wantTiers(t, inv, map[string]string{"bfl": TierCalled, "endpoint:oai.arc53.com": TierUnlisted,
		"braintrust": TierCalled, "endpoint:api.payments-example.com": "", "endpoint:platform.openai.com": "",
		"endpoint:docs.vendor-x.com": "", "endpoint:api.decide-x.com": TierUnlisted})
}

// L1: a file name keeps its "|" and a backtick cannot close the code span.
func TestGate4L1PathsKept(t *testing.T) {
	if got := mdCode("src/a|b/x.py"); got != "`src/a|b/x.py`" {
		t.Errorf("mdCode = %s", got)
	}
	if got := mdCode("src/`$(touch PWNED)`|x.py"); got != "`` src/`$(touch PWNED)`|x.py ``" {
		t.Errorf("mdCode = %s", got)
	}
}

// Wording: the top tier is "Called in code" and every report says the client
// confirms the list.
func TestGate4Wording(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"a.py": "import anthropic\nanthropic.Anthropic().messages.create(model=\"claude-sonnet-4-5\", messages=m)\n"})
	if tierOf(inv, "anthropic") != "called-in-code" {
		t.Errorf("tier = %q", tierOf(inv, "anthropic"))
	}
	var page, q bytes.Buffer
	WritePage(&page, inv)
	WriteQuestionnaire(&q, inv)
	for name, s := range map[string]string{"page": page.String(), "questionnaire": q.String(), "json": inv.Disclaimer} {
		if !strings.Contains(s, clientConfirms) {
			t.Errorf("%s lacks the client-confirms line", name)
		}
	}
	if !strings.Contains(page.String(), "### Anthropic (Called in code)") || strings.Contains(page.String()+q.String(), "(confirmed)") {
		t.Error("tier label not renamed")
	}
}
