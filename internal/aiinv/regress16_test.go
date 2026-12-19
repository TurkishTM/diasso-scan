package aiinv

import (
	"strings"
	"testing"
)

// Bench run 8 (docs/ai-inventory/BENCH-RUN8-1219.md): 10 company product
// repos at pinned commits. Hosts are fakes unless a vendor's.

// X2: a base URL from the vendor's own override setting (config.OPENAI_BASE_URL,
// settings.ANTHROPIC_BASE_URL) defaults to the vendor: firecrawl's
// createOpenAI({ baseURL: config.OPENAI_BASE_URL }) calls OpenAI. A base URL
// from any other setting is still "not determined". Like process.env.OPENAI_BASE_URL,
// the configured row stays too: the setting may point elsewhere.
func TestRun8X2VendorBaseURLSetting(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"apps/api/src/lib/generic-ai.ts": "import { config } from '../config'\nimport { createOpenAI } from '@ai-sdk/openai'\n\n" +
			"const client = createOpenAI({\n  apiKey: config.OPENAI_API_KEY,\n  baseURL: config.OPENAI_BASE_URL,\n})\n",
		"server/llm.py": "from anthropic import Anthropic\nfrom app import settings\n\nclient = Anthropic(base_url=settings.ANTHROPIC_BASE_URL)\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "anthropic": TierCalled})
	inv, _ = scanTree(t, map[string]string{
		"src/ai.ts": "import { createOpenAI } from '@ai-sdk/openai'\nconst c = createOpenAI({ apiKey: config.LLM_KEY, baseURL: config.LLM_BASE_URL })\n",
	})
	wantTiers(t, inv, map[string]string{configEndpoint: TierUnlisted})
}

// X3: an MCP server URL (path /mcp) in a catalog of MCP servers the customer
// connects is MCP use, not an unlisted AI endpoint and not a call to the
// vendor's model or search API (inkeep's mcpCatalog.ts).
func TestRun8X3MCPServerURLs(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"agents-api/src/routes/mcpCatalog.ts": "import { MCPTransportType } from '@inkeep/agents-core'\n\nexport const CATALOG = [\n" +
			"  {\n    id: 'exa',\n    url: 'https://mcp.exa.ai/mcp',\n    transport: MCPTransportType.streamableHttp,\n    category: 'ai',\n  },\n" +
			"  {\n    id: 'granola',\n    url: 'https://mcp.granola.ai/mcp',\n    transport: MCPTransportType.streamableHttp,\n  },\n]\n",
	})
	for _, p := range inv.Providers {
		if p.Tier == TierUnlisted || p.Tier == TierCalled {
			t.Errorf("MCP server URL listed as %s: %s", p.Tier, p.ID)
		}
	}
	// The vendor's API host on a model path still counts.
	inv, _ = scanTree(t, map[string]string{
		"src/search.ts": "export async function search(q: string) {\n  return fetch('https://api.exa.ai/search', { method: 'POST', body: JSON.stringify({ query: q }) })\n}\n",
	})
	wantTiers(t, inv, map[string]string{"exa": TierCalled})
}

// X4: vendors missing from the table: Google Cloud Vision (roboflow's OCR
// block), Chutes and Tinfoil (NEAR AI's attested inference partners).
func TestRun8X4NewVendors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"blocks/google_vision_ocr/v1.py": "import requests\n\ndef run(api_key, body):\n    response = requests.post(\n" +
			"        \"https://vision.googleapis.com/v1/images:annotate\",\n        params={\"key\": api_key},\n        json=body,\n    )\n    return response.json()\n",
		"src/chutes.ts":  "export async function complete(body: unknown) {\n  return fetch('https://llm.chutes.ai/v1/chat/completions', { method: 'POST', body: JSON.stringify(body) })\n}\n",
		"src/tinfoil.ts": "export async function complete(body: unknown) {\n  return fetch('https://inference.tinfoil.sh/v1/chat/completions', { method: 'POST', body: JSON.stringify(body) })\n}\n",
	})
	wantTiers(t, inv, map[string]string{"google-vision": TierCalled, "chutes": TierCalled, "tinfoil": TierCalled})
}

// X6: an ETL source connector (Airbyte's airbyte-integrations/connectors/source-*,
// Estuary's top-level source-*) reads from the customer's own vendor account
// (usage reports, transcripts, datasets): it sends no customer data to the
// vendor, so it is not a call. Destination connectors still count.
func TestRun8X6SourceConnectors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"airbyte-integrations/connectors/source-openai/manifest.yaml": "definitions:\n  requester:\n    type: HttpRequester\n" +
			"    url: https://api.openai.com/v1/organization/usage/completions\n    http_method: GET\n",
		"source-anthropic/source_anthropic/api.py": "API = \"https://api.anthropic.com\"\n\nasync def fetch_usage(http, key):\n" +
			"    return await http.request(f\"{API}/v1/organizations/usage_report\", headers={\"x-api-key\": key})\n",
		// PostHog's data warehouse import sources: products/warehouse_sources/sources/<vendor>.
		"products/warehouse_sources/sources/groq/source.py": "import requests\n\ndef usage(key):\n" +
			"    return requests.get(\"https://api.groq.com/openai/v1/usage\", headers={\"Authorization\": key})\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned, "anthropic": TierMentioned, "groq": TierMentioned})
	inv, _ = scanTree(t, map[string]string{
		"materialize-pinecone/client/client.go": "package client\n\nimport \"net/http\"\n\nfunc embed() (*http.Request, error) {\n" +
			"\treturn http.NewRequest(\"POST\", \"https://api.openai.com/v1/embeddings\", nil)\n}\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}

// Run 8 X9: comment lines between fetch( and its URL argument (PostHog's
// desktop speech service) hid the request: the call context is the 3 lines
// above, and here those were all comments.
func TestRun8X9CommentBeforeURLArg(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/main/services/speech/service.ts": "export async function speak(voice: string, key: string) {\n" +
			"  const res = await fetch(\n" +
			"    // Encode the voice so it stays one path segment. An unencoded value\n" +
			"    // could add segments or a query string and move this authenticated\n" +
			"    // request to a different route.\n" +
			"    `https://api.elevenlabs.io/v1/text-to-speech/${encodeURIComponent(voice)}`,\n" +
			"    { method: \"POST\", headers: { \"xi-api-key\": key } },\n" +
			"  );\n  return res;\n}\n",
	})
	wantTiers(t, inv, map[string]string{"elevenlabs": TierCalled})
}

// X6 review: a top-level source-* folder is a connector only when it names a
// vendor (Estuary's source-anthropic). A product folder like source-app or
// source-code still calls the vendor.
func TestRun8X6TopLevelProductSourceDir(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"source-app/src/ai.ts": "import OpenAI from 'openai'\n\nconst client = new OpenAI()\n\nexport async function ask(q: string) {\n" +
			"  return client.chat.completions.create({ model: 'gpt-4o', messages: [{ role: 'user', content: q }] })\n}\n",
		"source-code/server/llm.py": "import requests\n\ndef ask(key, body):\n" +
			"    return requests.post(\"https://api.anthropic.com/v1/messages\", headers={\"x-api-key\": key}, json=body)\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "anthropic": TierCalled})
}

// X3 review: a dropped /mcp URL must still show as MCP use, also with a path
// below /mcp and in a template string, or the server vanishes from the report.
func TestRun8X3MCPURLStillMCPUse(t *testing.T) {
	for _, src := range []string{
		"export const servers = [{ id: 'exa', url: 'https://mcp.exa.ai/mcp' }]\n",
		"export const servers = [{ id: 'x', url: 'https://mcp.example.com/mcp/sse' }]\n",
		"export const servers = [{ id: 'gh', url: `https://api.githubcopilot.com/mcp/x/${toolset}` }]\n",
	} {
		_, out := scanTree(t, map[string]string{"src/mcpCatalog.ts": src})
		if !strings.Contains(out, "MCP use was found") {
			t.Errorf("MCP server URL not reported as MCP use: %s", src)
		}
	}
}
