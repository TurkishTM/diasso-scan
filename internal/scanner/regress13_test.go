package scanner

import "testing"

// Regression fixtures from the v0.3.0 bench (23 repos at pinned commits,
// bugs V1-V10). Made-up code only; keys are fakes.

// V1: the app's own class that extends the SDK's class of the same name (or
// a LangChain base) is still that vendor's client. One that does not wrap
// the SDK stays out (TestReport50W5OwnNames).
func TestBenchV030V1OwnSubclass(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"nodes/ChatXAI/FlowiseChatXAI.ts": "import { ChatXAI as LCChatXAI, ChatXAIInput } from '@langchain/xai'\n" +
			"export class ChatXAI extends LCChatXAI {\n  constructor(id: string, f?: ChatXAIInput) { super(f) }\n}\n",
		"nodes/ChatXAI/ChatXAI.ts": "import { ChatXAI } from './FlowiseChatXAI'\n" +
			"export const build = (apiKey: string) => new ChatXAI('id', { apiKey, model: 'grok-beta' })\n",
		"nodes/ChatOpenRouter/ChatOpenRouter.ts": "import { createOpenRouter } from '@openrouter/ai-sdk-provider'\nexport const p = createOpenRouter({ apiKey: k })\n",
		"nodes/Mongo/core.ts": "import { MongoClient } from 'mongodb'\nimport { VectorStore } from '@langchain/core/vectorstores'\n" +
			"export class MongoDBAtlasVectorSearch extends VectorStore {}\n",
		"nodes/Mongo/Mongo.ts": "import { MongoDBAtlasVectorSearch } from './core'\nexport const s = (e, c) => new MongoDBAtlasVectorSearch(e, c)\n",
		// not wrappers: a zod-style model from an unknown package and an own base class
		"blocks/exa/helpers.ts":  "import { Model } from 'tiny-orm'\nexport class ExaSearchResults extends Model {}\n",
		"blocks/exa/contents.ts": "import { ExaSearchResults } from './helpers'\nexport const OUT = [new ExaSearchResults({ id: '1' })]\n",
		"src/sdk/clients.ts":     "import { BaseClient } from './base'\nexport class MemoryClient extends BaseClient {}\n",
		"src/bot.ts":             "import { MemoryClient } from './sdk/clients'\nexport const m = new MemoryClient(loop)\n",
	})
	wantTiers(t, inv, map[string]string{"xai": TierCalled, "mongodb-atlas": TierCalled, "exa": "", "mem0": ""})
	// V10: with xAI found again, its model id goes to xAI, not to OpenRouter used in another file.
	for _, p := range inv.Providers {
		if p.ID == "openrouter" && len(p.Models) > 0 {
			t.Errorf("grok-beta credited to OpenRouter: %v", p.Models)
		}
	}
}

// V2: an Azure SDK client with a base URL from config still goes to Azure:
// that URL is the customer's Azure resource.
func TestBenchV030V2AzureBaseURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/azure.ts": "import { createAzure } from '@ai-sdk/azure';\n" +
		"export const p = (c) => createAzure({\n  apiKey: c.apiKey,\n  baseURL: translate(c.baseURL),\n  apiVersion: '2025-02-01-preview',\n});\n"})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCalled, configEndpoint: ""})
}

// V3: GitHub's MCP server URL is a tool server, not the Copilot model API;
// the Copilot token exchange still is.
func TestBenchV030V3GitHubMCP(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/mcp/github.ts": "export const servers = [{ name: 'github', url: 'https://api.githubcopilot.com/mcp/' }]\n" +
		"const r = await fetch('https://api.githubcopilot.com/mcp/', { method: 'POST', body })\n"})
	wantTiers(t, inv, map[string]string{"github-copilot": "", "endpoint:api.githubcopilot.com": ""})
	inv, _ = scanTree(t, map[string]string{"src/copilot.ts": "const r = await fetch('https://api.github.com/copilot_internal/v2/token', { headers })\n" +
		"const c = await fetch('https://api.githubcopilot.com/chat/completions', { method: 'POST', body })\n"})
	wantTiers(t, inv, map[string]string{"github-copilot": TierCalled})
}

// V4: findings inside a vendor's own SDK package built in the scanned repo
// are the SDK, not the app calling the vendor. Calls from app code outside
// that folder still count (a vendored SDK hides nothing else), and a
// monorepo's root package name does not count.
func TestBenchV030V4OwnSDK(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"sdks/nodejs-client/package.json":         "{\n  \"name\": \"dify-client\",\n  \"homepage\": \"https://dify.ai\"\n}\n",
		"sdks/nodejs-client/src/types/common.ts":  "export const DEFAULT_BASE_URL = 'https://api.dify.ai/v1'\n",
		"sdks/nodejs-client/src/client/base.ts":   "const r = await fetch(`${DEFAULT_BASE_URL}/chat-messages`, { method: 'POST', body })\n",
		"api/core/ops/langfuse_trace/langfuse.py": "from langfuse import Langfuse\nlf = Langfuse(public_key=k, secret_key=s, host=h)\n",
	})
	wantTiers(t, inv, map[string]string{"dify": "", "langfuse": TierCalled})
	// A vendored SDK package does not hide the app's own calls to that vendor.
	inv, _ = scanTree(t, map[string]string{
		"packages/openai/package.json": "{\n  \"name\": \"openai\"\n}\n",
		"packages/openai/src/client.ts": "export const BASE = 'https://api.openai.com/v1'\n" +
			"const r = await fetch(`${BASE}/chat/completions`, { method: 'POST', body })\n",
		"server/chat.ts": "import OpenAI from 'openai'\nexport const c = new OpenAI({ apiKey: process.env.OPENAI_API_KEY })\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
	for _, f := range inv.Findings {
		if f.Provider == "openai" && len(f.File) > 16 && f.File[:16] == "packages/openai/" {
			t.Errorf("finding inside the SDK package kept: %s:%d", f.File, f.Line)
		}
	}
	// A root package named for a vendor (langfuse's own monorepo) keeps the vendor.
	inv, _ = scanTree(t, map[string]string{"package.json": "{\n  \"name\": \"langfuse\"\n}\n",
		"worker/src/trace.ts": "import { Langfuse } from 'langfuse'\nexport const lf = new Langfuse({ publicKey: k })\n"})
	wantTiers(t, inv, map[string]string{"langfuse": TierCalled})
}

// V5/V6: a docs site in a provider card (modelsUrl) is a link, not an
// endpoint; a test helper module is test code.
func TestBenchV030V5DocsHosts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/modelProviders/cohere.ts": "import { ModelProviderCard } from '../types';\nconst Cohere: ModelProviderCard = {\n  checkModel: 'command-r7b-12-2024',\n" +
			"  modelsUrl: 'https://docs.cohere.com/v2/docs/models',\n  settings: { proxyUrl: { placeholder: 'https://api.cohere.ai/compatibility/v1' } },\n};\n",
		"src/modelProviders/cerebras.ts": "const Cerebras = {\n  checkModel: 'llama3.1-8b',\n  modelsUrl: 'https://inference-docs.cerebras.ai/models/overview',\n" +
			"  settings: { proxyUrl: { placeholder: 'https://api.cerebras.ai/v1' } },\n};\n",
		"src/modelProviders/aihubmix.ts": "const A = {\n  checkModel: 'gpt-6-luna',\n  modelsUrl: 'https://docs.aihubmix.com/cn/api/Model-List',\n" +
			"  settings: { proxyUrl: { placeholder: 'https://aihubmix.com/v1' } },\n};\n",
		"src/providerTestUtils.ts": "import OpenAI from 'openai';\nexport const t = async () => {\n  const r = new Runtime({ apiKey: 'test', baseURL: 'https://api.abc.com/v1' });\n" +
			"  await r.chat({ messages: [], model: 'gpt-4o' });\n};\n",
	})
	for _, p := range inv.Providers {
		if p.Tier == TierUnlisted {
			t.Errorf("docs / test host listed as an endpoint: %s", p.ID)
		}
	}
	// An unknown model API host is still an unlisted endpoint.
	inv, _ = scanTree(t, map[string]string{"src/taichu.ts": "import OpenAI from 'openai';\nexport const c = new OpenAI({ apiKey: k, baseURL: 'https://cloud.zidongtaichu.com/maas/v1' });\n"})
	wantTiers(t, inv, map[string]string{"endpoint:cloud.zidongtaichu.com": TierUnlisted})
}
