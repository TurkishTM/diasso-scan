package scanner

import "testing"

// Release review of the v0.3.2 fixes (bench run 7 W1-W4): inputs that made
// the new rules list a wrong row. Hosts are fakes unless a vendor's.

// W3: a base URL next to a word that merely contains an LLM name (a declared
// constant, a function or component name, an icon-map key, an OTel tracer)
// is not an unlisted AI endpoint; one next to an LLM client in use is.
func TestReleaseW3NotAIEndpoints(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/telemetry.py": "from opentelemetry.sdk.trace import TracerProvider\n\nprovider = TracerProvider()\n" +
			"exporter = OTLPSpanExporter(endpoint=\"https://api.honeycomb.io/v1/traces\")\n",
		"src/config.ts":                  "export const API_BASE_URL = 'https://api.acme-app.io'\nexport const OPENAI_MODEL = 'gpt-4o'\n",
		"src/components/ProviderIcon.ts": "const ICON_BASE_URL = 'https://registry.npmmirror.com/@lobehub/icons-static-png/1.0/files/dark/'\nexport const ICONS = {\n  OpenAI: 'openai.png',\n}\n",
		"src/analytics.ts": "import posthog from 'posthog-js'\nposthog.init(KEY, { api_host: 'https://us.i.posthog.com' })\n" +
			"export function trackOpenAIUsage(n: number) {\n  posthog.capture('openai_usage', { n })\n}\n",
		"src/auth/gemini.ts":              "export const geminiCliOAuth = {\n  userinfoEndpoint: 'https://openidconnect.googleapis.com/v1/userinfo',\n}\n",
		"src/settings/OpenAISettings.tsx": "const HELP_BASE_URL = 'https://help.acme-app.io/articles'\nexport function OpenAISettings() {\n  return null\n}\n",
		"server/llm_settings.py":          "SEARCH_API_BASE = \"https://api.weather-search.com\"\nLLM_TIMEOUT = 30\n",
		"src/billing.ts": "async function apiFetch(endpoint: string) {\n  return fetch(endpoint)\n}\n" +
			"export const charge = () => apiFetch('https://api.stripe-like.com/v1/charges')\nexport const openaiCost = 1\n",
	})
	for _, p := range inv.Providers {
		if p.Tier == TierUnlisted {
			t.Errorf("not an AI endpoint: %s", p.ID)
		}
	}
	inv, _ = scanTree(t, map[string]string{
		"packages/provider-registry/src/providers/poe.ts": "import { defineProvider } from './types'\n\nexport default defineProvider({\n  id: 'poe',\n" +
			"  endpointConfigs: {\n    'openai-responses': {\n      adapterFamily: 'openai',\n      baseUrl: 'https://api.poe.com/v1/'\n    }\n  }\n})\n",
		"astrbot/core/config/default.py": "PROVIDERS = {\n    \"Acme\": {\n        \"id\": \"acme\",\n        \"type\": \"openai_chat_completion\",\n" +
			"        \"api_base\": \"https://router.acme-llm.com/api/v1\",\n    },\n}\n",
	})
	inv2, _ := scanTree(t, map[string]string{ // lobe-chat qiniu: the base URL names its API
		"packages/model-runtime/src/providers/qiniu/index.ts": "export const params = {\n  apiKey: 'placeholder',\n  baseURL: 'https://openai.qiniu.com/v1',\n};\n",
	})
	wantTiers(t, inv, map[string]string{"endpoint:api.poe.com": TierUnlisted, "endpoint:router.acme-llm.com": TierUnlisted})
	wantTiers(t, inv2, map[string]string{"endpoint:openai.qiniu.com": TierUnlisted})
}

// W2: subclassing an SDK data type, pydantic model or warning is not a call.
func TestReleaseW2DataTypes(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/g.py": "from google.genai import types\n\nclass MyPart(types.Part):\n    pass\n",
		"app/m.py": "from openai import BaseModel\n\nclass Cfg(BaseModel):\n    x: int\n",
		"app/w.py": "import anthropic\n\nclass MyWarn(anthropic.AnthropicWarning):\n    pass\n",
	})
	wantTiers(t, inv, map[string]string{"google-gemini": TierMentioned, "openai": TierMentioned, "anthropic": TierMentioned})
}

// Search and crawl APIs from cherry-studio's web-search catalog are named
// vendors, like Tavily, not unlisted AI endpoints.
func TestReleaseSearchVendors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"packages/web-search/src/catalog.ts": "function capability(feature: string, apiKey: string, defaultApiHost?: string) {\n  return { feature, apiKey, defaultApiHost }\n}\n" +
			"export const CATALOG = {\n  yuanbao: [capability('searchKeywords', 'required', 'https://api.wsa.cloud.tencent.com')],\n" +
			"  crawl4ai: [capability('fetchUrls', 'optional', 'https://api.crawl4ai.com')],\n" +
			"  desearch: [capability('searchKeywords', 'required', 'https://api.desearch.ai')],\n" +
			"  serpkite: [capability('searchKeywords', 'required', 'https://api.serpkite.com')],\n}\n",
	})
	wantTiers(t, inv, map[string]string{"tencent-wsa": TierCalled, "crawl4ai": TierCalled, "desearch": TierCalled, "serpkite": TierCalled,
		"endpoint:api.crawl4ai.com": ""})
}
