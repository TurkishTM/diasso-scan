package aiinv

import "testing"

// Bench run 9 (docs/ai-inventory/BENCH-RUN9-1219.md): 10 company product
// repos at pinned commits. Hosts are fakes unless a vendor's.

// X10: a code sample in a template literal whose first line is a
// destructured require (`const { generateText } = require('ai')`) is a
// snippet shown to customers (Sentry's gettingStartedDocs), not a call.
func TestRun9X10DestructuredRequireSample(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"static/app/onboarding/agentMonitoring.tsx": "export const steps = [\n  {\n    language: 'javascript',\n" +
			"    code: `const { generateText } = require('ai');\nconst { openai } = require('@ai-sdk/openai');\n\n" +
			"const result = await generateText({\n  model: openai(\"gpt-5.4\"),\n  prompt: \"Tell me a joke\",\n});`,\n  },\n]\n",
	})
	if got := tierOf(inv, "openai"); got == TierCalled {
		t.Errorf("openai tier = %q from a code sample", got)
	}
	// A plain destructured require in real code still counts.
	inv, _ = scanTree(t, map[string]string{
		"src/ai.js": "const { generateText } = require('ai');\nconst { openai } = require('@ai-sdk/openai');\n\n" +
			"async function joke() {\n  return generateText({ model: openai(\"gpt-5.4\"), prompt: \"hi\" });\n}\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}

// X11: Formbricks imports createVertex under another name and spreads an
// optional base URL (`...(baseURL ? { baseURL } : {})`); unset means the
// vendor's own host, so Vertex stays called.
func TestRun9X11ConditionalSpreadBaseURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"packages/ai/src/providers/google.ts": "import { createVertex as createGoogleCloudProvider } from \"@ai-sdk/google-vertex\";\n\n" +
			"export function model(env: Env, name: string) {\n  const baseURL = regionalURL(env.project, env.location);\n" +
			"  const provider = createGoogleCloudProvider({\n    project: env.project,\n    location: env.location,\n" +
			"    ...(baseURL ? { baseURL } : {}),\n  });\n  return provider(name);\n}\n",
	})
	wantTiers(t, inv, map[string]string{"google-vertex": TierCalled})
}

// X12: Django development settings (Zulip's zproject/dev_settings.py points
// topic summaries at Groq for local runs) are not production config.
func TestRun9X12DevSettings(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"zproject/dev_settings.py": "TOPIC_SUMMARIZATION_MODEL = \"llama-3.3-70b-versatile\"\nTOPIC_SUMMARIZATION_API_BASE = \"https://api.groq.com/openai/v1\"\n",
	})
	if got := tierOf(inv, "groq"); got == TierCalled {
		t.Errorf("groq tier = %q from dev_settings.py", got)
	}
	// The same line in production settings still counts.
	inv, _ = scanTree(t, map[string]string{
		"zproject/prod_settings.py": "TOPIC_SUMMARIZATION_MODEL = \"llama-3.3-70b-versatile\"\nTOPIC_SUMMARIZATION_API_BASE = \"https://api.groq.com/openai/v1\"\n",
	})
	wantTiers(t, inv, map[string]string{"groq": TierCalled})
}

// X17: test helper folders in camelCase (Coder's site/src/testHelpers) are
// skipped like test-helpers and testhelpers.
func TestRun9X17CamelCaseTestDirs(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"site/src/testHelpers/entities.ts": "export const MockProvider = {\n  base_url: \"https://llm.fake-vendor.ai/v1/chat/completions\",\n  enabled: true,\n}\n",
	})
	for _, p := range inv.Providers {
		t.Errorf("test helper listed a provider: %s (%s)", p.ID, p.Tier)
	}
}

// X15: vendor table gaps. Cursor's Background Agents API (Sentry's Cursor
// integration posts the issue prompt), E2B sandboxes (Lightdash runs its
// data-app and writeback agents there) and TypeSafe's own SDK package
// (@typesafe-ai/sdk, Lightdash's decision client).
func TestRun9X15NewVendors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/integrations/cursor/client.py": "class CursorAgentClient(ApiClient):\n    base_url = \"https://api.cursor.com\"\n\n" +
			"    def launch(self, payload):\n        return self.post(\"/v0/agents\", data=payload, json=True)\n",
		"src/sandbox/e2b.ts": "import { Sandbox } from 'e2b';\n\nexport async function start(template: string, apiKey: string) {\n" +
			"  return Sandbox.create(template, { apiKey });\n}\n",
		"src/ai/decisions.ts": "import { TypeSafeClient } from '@typesafe-ai/sdk';\n\nexport function client(apiKey: string) {\n" +
			"  return new TypeSafeClient({ apiKey });\n}\n",
	})
	wantTiers(t, inv, map[string]string{"cursor": TierCalled, "e2b": TierCalled, "typesafe-ai": TierCalled})
}

// X14: a GET of a vendor's public model list (Sentry's ai_agent_monitoring
// task reads https://openrouter.ai/api/v1/models for prices) sends the vendor
// no customer data: a mention, not a call. A request to the vendor's
// chat path still counts.
func TestRun9X14ModelCatalogURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/tasks/ai_agent_monitoring.py": "from http_utils import safe_urlopen\n\nOPENROUTER_MODELS_API_URL = \"https://openrouter.ai/api/v1/models\"\n\n" +
			"def fetch_prices():\n    response = safe_urlopen(OPENROUTER_MODELS_API_URL)\n    return response.json()\n",
	})
	if got := tierOf(inv, "openrouter"); got == TierCalled {
		t.Errorf("openrouter tier = %q from its public model list", got)
	}
	inv, _ = scanTree(t, map[string]string{
		"src/llm.py": "import requests\n\nURL = \"https://openrouter.ai/api/v1/chat/completions\"\n\n" +
			"def ask(body):\n    return requests.post(URL, json=body)\n",
	})
	wantTiers(t, inv, map[string]string{"openrouter": TierCalled})
	// Gemini generates under /v1beta/models/{model}:generateContent, so its
	// "/models" base is a generation base (gpt_academic bridge_all.py).
	inv, _ = scanTree(t, map[string]string{
		"request_llms/bridge_all.py": "gemini_endpoint = \"https://generativelanguage.googleapis.com/v1beta/models\"\n",
		"request_llms/com_google.py": "import requests\nfrom .bridge_all import gemini_endpoint\n\ndef ask(model, body, key):\n    return requests.post(f\"{gemini_endpoint}/{model}:generateContent?key={key}\", json=body)\n",
	})
	if got := tierOf(inv, "google-gemini"); got != TierCalled {
		t.Errorf("google-gemini tier = %q from a /v1beta/models generation base", got)
	}
}

// X13: a standalone uv / PEP 723 script (Zulip's tools/triage_bot/triage_bot.py,
// `#!/usr/bin/env -S uv run --script`, run by a GitHub workflow to triage
// issues) is repo tooling, not the product, like a file under scripts/.
func TestRun9X13StandaloneScript(t *testing.T) {
	body := "import anthropic\n\ndef card(text):\n    client = anthropic.Anthropic()\n" +
		"    return client.messages.create(model=\"claude-sonnet-4-5\", max_tokens=500, messages=[{\"role\": \"user\", \"content\": text}])\n"
	inv, _ := scanTree(t, map[string]string{
		"tools/triage_bot/triage_bot.py": "#!/usr/bin/env -S uv run --script --frozen --only-group release-tools\n" + body,
		"tools/notes.py":                 "# /// script\n# dependencies = [\"anthropic\"]\n# ///\n" + body,
	})
	if got := tierOf(inv, "anthropic"); got == TierCalled {
		t.Errorf("anthropic tier = %q from standalone scripts", got)
	}
	inv, _ = scanTree(t, map[string]string{"tools/triage_bot/triage_bot.py": "#!/usr/bin/env python3\n" + body})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})
}

// X16: Bifrost (github.com/maximhq/bifrost, a Go LLM gateway library) names the
// provider with a schemas constant; Mattermost Agents maps each service type
// the admin picks to one (bifrost/config.go). Each constant is a provider the
// product sends prompts to.
func TestRun9X16BifrostProviders(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"bifrost/config.go": "package bifrost\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/maximhq/bifrost/core/schemas\"\n)\n\n" +
			"func MapServiceTypeToProvider(serviceType string) (schemas.ModelProvider, error) {\n\tswitch serviceType {\n" +
			"\tcase \"anthropic\":\n\t\treturn schemas.Anthropic, nil\n\tcase \"azure\":\n\t\treturn schemas.Azure, nil\n" +
			"\tcase \"bedrock\":\n\t\treturn schemas.Bedrock, nil\n\tcase \"gemini\":\n\t\treturn schemas.Gemini, nil\n" +
			"\tcase \"vertex\":\n\t\treturn schemas.Vertex, nil\n\t}\n\treturn \"\", fmt.Errorf(\"unsupported: %s\", serviceType)\n}\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "azure-openai": TierCalled, "bedrock": TierCalled,
		"google-gemini": TierCalled, "google-vertex": TierCalled})
	// The same names from another package are not Bifrost's.
	inv, _ = scanTree(t, map[string]string{
		"api/types.go": "package api\n\nimport \"example.com/app/schemas\"\n\nvar Default = schemas.Anthropic\n",
	})
	if got := tierOf(inv, "anthropic"); got == TierCalled {
		t.Errorf("anthropic tier = %q without Bifrost", got)
	}
}

// X18: a Camunda element template for the REST connector (task type
// io.camunda:http-json) is a request the process engine sends: its url input
// (the Hugging Face, OpenAI and ElevenLabs connectors in camunda/connectors) is
// a call, with the customer's key.
func TestRun9X18CamundaRESTTemplate(t *testing.T) {
	tmpl := func(url string) string {
		return "{\n  \"name\": \"Connector\",\n  \"properties\": [\n    {\n      \"type\": \"Hidden\",\n      \"value\": \"io.camunda:http-json:1\",\n" +
			"      \"binding\": {\n        \"type\": \"zeebe:taskDefinition\",\n        \"property\": \"type\"\n      }\n    },\n" +
			"    {\n      \"type\": \"Hidden\",\n      \"value\": " + url + ",\n      \"binding\": {\n        \"type\": \"zeebe:input\",\n        \"name\": \"url\"\n      }\n    }\n  ]\n}\n"
	}
	inv, _ := scanTree(t, map[string]string{
		"connectors/hugging-face/element-templates/hugging-face-connector.json": tmpl(`"=\"https://router.huggingface.co/v1/chat/completions\""`),
		"connectors/openai/element-templates/openai-connector.json":             tmpl(`"https://api.openai.com/v1/chat/completions"`),
	})
	wantTiers(t, inv, map[string]string{"huggingface": TierCalled, "openai": TierCalled})
	// Any other JSON with the same URL stays a mention.
	inv, _ = scanTree(t, map[string]string{
		"web/catalog.json": "{\n  \"providers\": [\n    {\n      \"value\": \"https://api.openai.com/v1/chat/completions\"\n    }\n  ]\n}\n",
	})
	if got := tierOf(inv, "openai"); got == TierCalled {
		t.Errorf("openai tier = %q from a plain JSON catalog", got)
	}
}

// X15 follow-up: Cursor's web app (cursor.com/codebase links in Sentry's
// cursor_origin integration) is Cursor's site, not an unlisted AI endpoint.
func TestRun9X15CursorWebHost(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/integrations/cursor_origin/constants.py": "CURSOR_ORIGIN_API_BASE_URL = \"https://api.cursor.com/v1/origin\"\nCURSOR_ORIGIN_WEB_BASE_URL = \"https://cursor.com/codebase\"\n",
	})
	if got := tierOf(inv, "endpoint:cursor.com"); got != "" {
		t.Errorf("cursor.com listed as %q", got)
	}
}

// Z1 (cloud run 9): a file that builds only Milvus Lite (a local .db file)
// sends nothing to Zilliz Cloud, so its generic retriever calls are not
// Milvus calls. A cloud URI in the same shape stays called.
func TestRun9Z1MilvusLiteGenericCall(t *testing.T) {
	src := func(uri string) map[string]string {
		return map[string]string{"rag.py": "import os\nfrom llama_index.vector_stores.milvus import MilvusVectorStore\nvs = MilvusVectorStore(uri=" + uri + ", dim=1536)\nidx = vs_index.as_retriever().retrieve(\"q\")\n"}
	}
	inv, _ := scanTree(t, src(`os.path.join("data", "milvus_demo.db")`))
	if got := tierOf(inv, "milvus"); got == TierCalled {
		t.Errorf("milvus tier = %q for Milvus Lite", got)
	}
	inv, _ = scanTree(t, src(`os.environ["ZILLIZ_URI"]`))
	wantTiers(t, inv, map[string]string{"milvus": TierCalled})
}

// Z4 (cloud run 9): hosted search, OCR and model APIs called with a plain
// requests.post were missed or listed only by host name. Search APIs are
// never unlisted AI endpoints (nonAIHostRe), so each one is a named vendor.
func TestRun9Z4NamedVendors(t *testing.T) {
	post := func(url string) string {
		return "import requests\ndef run(q, key):\n    return requests.post(\"" + url + "\", json={\"query\": q}, headers={\"Authorization\": key})\n"
	}
	inv, _ := scanTree(t, map[string]string{
		"agent/tools/a.py": post("https://api.anysearch.com/v1/search"),
		"agent/tools/b.py": post("https://api.context.dev/v1/web/search"),
		"agent/tools/c.py": post("https://api.outcrawl.ai/v1/search"),
		"agent/tools/d.py": post("https://api.specstream.ai/v1/web-search"),
		"agent/tools/e.py": post("https://api.search.tinyfish.ai"),
		"tools/latex.py":   post("https://api.mathpix.com/v3/pdf"),
		"llms/taichu.py":   "import requests\nclass Taichu:\n    def chat(self, params):\n        api = 'https://ai-maas.wair.ac.cn/maas/v1/model_api/invoke'\n        return requests.post(api, json=params, stream=True)\n",
	})
	wantTiers(t, inv, map[string]string{"anysearch": TierCalled, "context-dev": TierCalled, "outcrawl": TierCalled, "specstream": TierCalled, "tinyfish": TierCalled, "mathpix": TierCalled, "taichu": TierCalled})
}

// Z3 (cloud run 9): a consumer search engine scraped as HTML (www.baidu.com/s
// next to Tavily and Bing) is not an AI endpoint.
func TestRun9Z3ConsumerSearchHosts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/web_search.rs": "const TAVILY_ENDPOINT: &str = \"https://api.tavily.com/search\";\nconst BING_ENDPOINT: &str = \"https://www.bing.com/search\";\nconst BAIDU_HTML_ENDPOINT: &str = \"https://www.baidu.com/s\";\nconst SOGOU: &str = \"https://www.sogou.com/web\";\nconst YANDEX: &str = \"https://yandex.com/search/\";\n",
	})
	for _, id := range []string{"endpoint:www.baidu.com", "endpoint:www.sogou.com", "endpoint:yandex.com"} {
		if got := tierOf(inv, id); got != "" {
			t.Errorf("%s listed as %q", id, got)
		}
	}
}

// Z7 (cloud run 9): Azure OpenAI's deployment path, appended to an endpoint
// from config, is Azure OpenAI whatever the host (gpt_academic bridge_all.py).
// The same path in a comment or a docs string sends nothing.
func TestRun9Z7AzureDeploymentPath(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"request_llms/bridge_all.py": "from toolbox import get_conf\nAZURE_ENDPOINT, AZURE_ENGINE = get_conf(\"AZURE_ENDPOINT\", \"AZURE_ENGINE\")\nazure_endpoint = AZURE_ENDPOINT + f\"openai/deployments/{AZURE_ENGINE}/chat/completions?api-version=2023-05-15\"\n",
	})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCalled})
	inv, _ = scanTree(t, map[string]string{
		"app/notes.py": "# POST {endpoint}/openai/deployments/{name}/chat/completions\nx = 1\n",
	})
	if got := tierOf(inv, "azure-openai"); got == TierCalled {
		t.Errorf("azure-openai tier = %q from a comment", got)
	}
}

// Z2 (cloud run 9): Rust test_cases_NN.rs files, pulled into a #[cfg(test)]
// module with include!, are tests like test_*.py (Codewhale client/test_cases_09.rs).
func TestRun9Z2RustTestCasesFile(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"crates/engine/src/client/test_cases_09.rs": "#[tokio::test]\nasync fn go_client() {\n    let config: Config = toml::from_str(\n        r#\"\n        [providers.opencode_go]\n        base_url = \"https://opencode.ai/inference/go/v1\"\n        \"#,\n    ).unwrap();\n    let client = reqwest::Client::new().post(\"https://opencode.ai/inference/go/v1/chat/completions\").send().await;\n}\n",
	})
	if got := tierOf(inv, "endpoint:opencode.ai"); got != "" {
		t.Errorf("endpoint:opencode.ai listed as %q from a test file", got)
	} // The real 385-line file reached the URL scan; the synthetic one above
	// does not, so pin the file rule itself.
	if !isTestFile("test_cases_09.rs") || isTestFile("test_runner.go") {
		t.Errorf("isTestFile(test_cases_09.rs) = %v", isTestFile("test_cases_09.rs"))
	}
}

// X15 follow-up (lightdash AiDecisionClient.ts): a named import split over
// several lines, as prettier writes it, binds its names like a one-line import.
func TestRun9X15MultiLineNamedImport(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/ai/AiDecisionClient.ts": "import {\n    APIError as TypeSafeApiError,\n    TypeSafeClient,\n} from '@typesafe-ai/sdk';\n\nconst make = (config) => {\n    const sdk = new TypeSafeClient({\n        apiKey: config.apiKey ?? '',\n    });\n    return sdk;\n};\n",
	})
	wantTiers(t, inv, map[string]string{"typesafe-ai": TierCalled})
}

// Regression guard (bench run 9, coder): Bedrock through anthropic-sdk-go's
// bedrock package, and a Go fmt.Sprintf region in the Bedrock host. v0.3.3
// had Coder's Bedrock row only from a test fixture, which X17 now skips.
func TestRun9GoAnthropicBedrock(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"aibridge/intercept/messages/base.go": "package messages\n\nimport (\n\t\"github.com/anthropics/anthropic-sdk-go/bedrock\"\n\t\"github.com/anthropics/anthropic-sdk-go/option\"\n)\n\nfunc opts(awsCfg aws.Config) []option.RequestOption {\n\treturn []option.RequestOption{bedrock.WithConfig(awsCfg)}\n}\n",
	})
	wantTiers(t, inv, map[string]string{"bedrock": TierCalled})
	inv, _ = scanTree(t, map[string]string{
		"aibridge/intercept/messages/invoke.go": "package messages\n\nimport \"fmt\"\n\nfunc base(region string) []option.RequestOption {\n\tbaseURL := fmt.Sprintf(\"https://bedrock-runtime.%s.amazonaws.com\", region)\n\treturn []option.RequestOption{option.WithBaseURL(baseURL)}\n}\n",
	})
	if got := tierOf(inv, "bedrock"); got == "" {
		t.Errorf("bedrock not found from a Sprintf host")
	}
}

// Guard for the X15 rules edit: TypeSafe's API host and env name still map
// to TypeSafe (a comment once swallowed them; found by the Codewhale rerun).
func TestRun9TypeSafeHost(t *testing.T) {
	if id, _ := matchHost("api.typesafe.ai"); id != "typesafe-ai" {
		t.Errorf("api.typesafe.ai -> %q", id)
	}
}

// Release-gate negatives for the run 9 rules: each broad rule must leave a
// real product call alone.
func TestRun9Negatives(t *testing.T) {
	ts := "import OpenAI from 'openai';\n\nexport async function ask(text: string) {\n  const client = new OpenAI();\n" +
		"  return client.chat.completions.create({ model: 'gpt-4o', messages: [{ role: 'user', content: text }] });\n}\n"
	// X17: only test-named folders match in any case; a PascalCase product
	// folder (a React component named Build or Coverage) is still scanned.
	for _, d := range []string{"Build", "Target", "Spec", "Coverage", "Out"} {
		inv, _ := scanTree(t, map[string]string{"src/components/" + d + "/agent.ts": ts})
		if got := tierOf(inv, "openai"); got != TierCalled {
			t.Errorf("X17 product folder %s: openai tier = %q", d, got)
		}
	}
	// X13: a uv script at the repo root is the product (a single-file MCP server).
	inv, _ := scanTree(t, map[string]string{
		"server.py": "#!/usr/bin/env -S uv run --script\n# /// script\n# dependencies = [\"mcp\", \"openai\"]\n# ///\nfrom openai import OpenAI\n\n" +
			"def summarize(text):\n    client = OpenAI()\n    return client.chat.completions.create(model=\"gpt-4o\", messages=[{\"role\": \"user\", \"content\": text}])\n",
	})
	if got := tierOf(inv, "openai"); got != TierCalled {
		t.Errorf("X13 root uv script: openai tier = %q", got)
	}
	// X14: Replicate runs models under /v1/models/{owner}/{name}/predictions,
	// so its /v1/models base is a generation base, like Gemini's.
	inv, _ = scanTree(t, map[string]string{
		"app/replicate.py": "import requests\n\nREPLICATE_MODELS_URL = \"https://api.replicate.com/v1/models\"\n\n" +
			"def run(owner, name, body, key):\n    return requests.post(f\"{REPLICATE_MODELS_URL}/{owner}/{name}/predictions\", json=body, headers={\"Authorization\": f\"Bearer {key}\"})\n",
	})
	if got := tierOf(inv, "replicate"); got != TierCalled {
		t.Errorf("X14 replicate /v1/models base: tier = %q", got)
	}
	// Z3: only the consumer search pages; Baidu AI Studio's LLM API
	// (aistudio.baidu.com/llm/lmapi/v3) stays an unlisted AI endpoint.
	inv, _ = scanTree(t, map[string]string{
		"app/ernie.py": "import requests\n\nURL = \"https://aistudio.baidu.com/llm/lmapi/v3/chat/completions\"\n\n" +
			"def ask(body, key):\n    return requests.post(URL, json=body, headers={\"Authorization\": key})\n",
	})
	if got := tierOf(inv, "endpoint:aistudio.baidu.com"); got == "" {
		t.Errorf("Z3 aistudio.baidu.com LLM API dropped")
	}
	// Z1: a URI read from the environment with a Milvus Lite default may be
	// Zilliz Cloud in production, so generic calls stay Milvus calls.
	inv, _ = scanTree(t, map[string]string{
		"rag.py": "import os\nfrom llama_index.vector_stores.milvus import MilvusVectorStore\n" +
			"vs = MilvusVectorStore(uri=os.getenv(\"MILVUS_URI\", \"./milvus.db\"), token=os.getenv(\"MILVUS_TOKEN\"), dim=1536)\nidx = vs_index.as_retriever().retrieve(\"q\")\n",
	})
	if got := tierOf(inv, "milvus"); got != TierCalled {
		t.Errorf("Z1 env URI with a Lite default: milvus tier = %q", got)
	}
}
