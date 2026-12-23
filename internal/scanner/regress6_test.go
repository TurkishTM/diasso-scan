package scanner

import "testing"

// Regression fixtures from the pre-launch hook run on public repos (model-id
// tables, AI SDK calls and gateways, API contracts, benchmarks, sample code).

// callsTo counts product (non-dev) call sites attributed to id.
func callsTo(inv *Inventory, id string) (n int) {
	for _, f := range inv.Findings {
		if f.Kind == "call" && f.Provider == id && !f.Dev {
			n++
		}
	}
	return n
}

// A model cost table with "google/..." ids plus a gateway used only in
// examples/ must not make the gateway receive the product's AI SDK calls.
func TestHookModelTableGateway(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"examples/research/run.py": "from openai import OpenAI\nclient = OpenAI(base_url=\"https://openrouter.ai/api/v1\")\n" +
			"r = client.chat.completions.create(model=\"deepseek/deepseek-chat\", messages=[])\n",
		"apps/api/src/models.ts": "import { createOpenAI } from \"@ai-sdk/openai\";\nconst openai = createOpenAI({ apiKey: process.env.OPENAI_API_KEY });\n" +
			"export const getModel = (m: string) => openai(m);\n",
		"apps/api/src/extract.ts": "import { generateText } from \"ai\";\nimport { getModel } from \"./models\";\n" +
			"const PRICE = {\n  \"google/gemini-2.0-flash-001\": 0.1,\n  \"anthropic/claude-3-5-sonnet\": 3,\n};\n" +
			"export const run = (p: string) => generateText({ model: getModel(\"gpt-4o-mini\"), prompt: p });\n" +
			"export const run2 = (p: string) => generateText({ model: getModel(\"google/gemini-2.0-flash-001\"), prompt: p });\n",
	})
	if tierOf(inv, "openrouter") == TierCalled {
		t.Error("openrouter called from a price table + examples/, want not called")
	}
	if n := callsTo(inv, "openrouter"); n != 0 {
		t.Errorf("openrouter call sites = %d, want 0", n)
	}
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}

// The Vercel AI Gateway is one of several providers in a model factory: plain
// generateText calls elsewhere and "vendor/model" ids in a constants file are
// not the gateway's. The gateway itself stays called (it is configured).
func TestHookGatewayAmongProviders(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"packages/core/model-factory.ts": "import { createGateway } from \"@ai-sdk/gateway\";\nimport { createAnthropic } from \"@ai-sdk/anthropic\";\n" +
			"import { createOpenAI } from \"@ai-sdk/openai\";\n" +
			"export function model(id: string) {\n  if (id.startsWith(\"gateway/\")) return createGateway({ apiKey: process.env.AI_GATEWAY_API_KEY })(id);\n" +
			"  if (id.startsWith(\"anthropic/\")) return createAnthropic({ apiKey: process.env.ANTHROPIC_API_KEY })(id);\n" +
			"  return createOpenAI({ apiKey: process.env.OPENAI_API_KEY })(id);\n}\n",
		"packages/core/models.ts": "export const MODELS = [\"anthropic/claude-sonnet-4-5\", \"openai/gpt-4.1\", \"google/gemini-2.5-pro\"];\n",
		"api/generate.ts": "import { generateText, streamText } from \"ai\";\nimport { model } from \"../packages/core/model-factory\";\n" +
			"export const g = (m: string, q: string) => generateText({ model: model(m), prompt: q });\n" +
			"export const s = (m: string, q: string) => streamText({ model: model(m), prompt: q });\n",
	})
	if n := callsTo(inv, "vercel-ai-gateway"); n != 0 {
		t.Errorf("gateway call sites = %d, want 0 (the factory picks among several providers)", n)
	}
	for _, f := range inv.Findings {
		if f.File == "packages/core/models.ts" && f.Provider == "vercel-ai-gateway" {
			t.Errorf("model id %q in a constants file attributed to the gateway", f.Match)
		}
	}
	wantTiers(t, inv, map[string]string{"vercel-ai-gateway": TierCalled, "anthropic": TierCalled, "openai": TierCalled})
	// The gateway as the only LLM client still receives plain AI SDK calls,
	// next to unrelated outbound requests (vercel/ai-chatbot shape).
	inv, _ = scanTree(t, map[string]string{
		"lib/providers.ts": "import { gateway } from \"@ai-sdk/gateway\";\nexport const getModel = (id: string) => gateway.languageModel(id);\n",
		"lib/upload.ts":    "export const up = (b: Blob) => fetch(\"https://uploads.example-cdn.com/put\", { method: \"POST\", body: b });\n",
		"app/chat.ts": "import { streamText } from \"ai\";\nimport { getModel } from \"../lib/providers\";\n" +
			"export const chat = (m: string, q: string) => streamText({ model: getModel(m), prompt: q });\n",
	})
	if n := callsTo(inv, "vercel-ai-gateway"); n != 1 {
		t.Errorf("sole gateway: call sites = %d, want 1", n)
	}
}

// AsyncAPI / OpenAPI contracts describe an API; their servers block is not a call.
func TestHookAPIContracts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/asyncapi/agent.asyncapi.yaml": "asyncapi: 3.0.0\ninfo:\n  title: Agent events\nservers:\n  production:\n    host: api.elevenlabs.io\n" +
			"    url: wss://api.elevenlabs.io/v1/convai/conversation\n    protocol: wss\n",
		"spec/openapi.yml": "openapi: \"3.1.0\"\ninfo:\n  title: Chat\nservers:\n  - url: https://api.openai.com/v1\n",
	})
	for _, id := range []string{"elevenlabs", "openai"} {
		if tierOf(inv, id) == TierCalled {
			t.Errorf("%s called from an API contract, want mentioned", id)
		}
	}
	// An ordinary config file pointing a client at a vendor still counts.
	inv, _ = scanTree(t, map[string]string{
		"config/voice.yaml": "tts:\n  provider: elevenlabs\n  url: wss://api.elevenlabs.io/v1/text-to-speech\n",
	})
	if got := tierOf(inv, "elevenlabs"); got != TierCalled {
		t.Errorf("config url: elevenlabs tier = %q, want %q", got, TierCalled)
	}
}

// Benchmark folders are dev-only, like eval*/.
func TestHookBenchDirs(t *testing.T) {
	call := "from openai import OpenAI\nr = OpenAI().chat.completions.create(model=\"gpt-4o\", messages=[])\n"
	for _, dir := range []string{"bench", "benchmarks", "tts-bench", "benchmark"} {
		inv, _ := scanTree(t, map[string]string{dir + "/run.py": call})
		if got := tierOf(inv, "openai"); got != TierMentioned {
			t.Errorf("%s/: openai tier = %q, want %q", dir, got, TierMentioned)
		}
	}
}

// Sample code shown to users (a multi-line template literal holding an import
// line) is not a call; a multi-line prompt template next to a real call is.
func TestHookSampleCodeLiterals(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/app/dashboard/settings/code.ts": "export const python = `from openai import OpenAI\n" +
			"client = OpenAI(base_url=\"https://api.openai.com/v1\")\n" +
			"client.chat.completions.create(model=\"gpt-4o\", messages=[])\n`;\n" +
			"export const node = `import OpenAI from \"openai\";\nconst openai = new OpenAI({ apiKey: process.env.OPENAI_API_KEY });\n" +
			"await openai.chat.completions.create({ model: \"gpt-4o\", messages: [] });\n`;\n",
	})
	if got := tierOf(inv, "openai"); got == TierCalled {
		t.Errorf("sample code literal: openai tier = %q, want not called", got)
	}
	inv, all := scanTree(t, map[string]string{
		"src/chat.ts": "import OpenAI from \"openai\";\nconst openai = new OpenAI();\n" +
			"export async function ask(question: string) {\n  const prompt = `You answer support questions: ${question}\n" +
			"import statements and the like are fine.\n`;\n" +
			"  return openai.chat.completions.create({ model: \"gpt-4o\", messages: [{ role: \"user\", content: prompt }] });\n}\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
	prompt := false
	for _, f := range inv.Findings {
		prompt = prompt || f.Kind == "prompt-field" && f.Match == "question"
	}
	if !prompt || all == "" {
		t.Error("prompt template literal blanked: no prompt-field for question")
	}
}
