package scanner

import "testing"

// Regression fixtures from bench run 7 (10 new repos at pinned commits,
// bugs W1-W4). A few lines copied from each real case; keys are fakes.

// W1: a vendor host set as a provider's apiHost (chatbox definitions/<vendor>.ts),
// directly or through a constant, is that vendor's address, not a mention.
func TestBenchRun7W1ApiHost(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/shared/providers/definitions/groq.ts": "import { defineProvider } from '../registry'\n" +
			"export const groqProvider = defineProvider({\n  id: ModelProviderEnum.Groq,\n  urls: {\n    website: 'https://groq.com/',\n  },\n" +
			"  defaultSettings: {\n    apiHost: 'https://api.groq.com/openai',\n  },\n})\n",
		"src/shared/providers/definitions/moonshot.ts": "export const MOONSHOT_AI_API_HOST = 'https://api.moonshot.ai/v1'\n" +
			"export const moonshotProvider = defineProvider({\n  website: 'https://www.moonshot.ai',\n  apiHost: MOONSHOT_AI_API_HOST,\n})\n",
	})
	wantTiers(t, inv, map[string]string{"groq": TierCalled, "moonshot": TierCalled})
}

// W1: a vendor host passed positionally into a same-file dataclass field or
// function parameter named for an address (deer-flow
// managed_model_providers.py; cherry-studio web-search catalog.ts). A URL in
// a field named for anything else stays a mention.
func TestBenchRun7W1PositionalEndpoint(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"backend/deerflow/config/managed_model_providers.py": "from dataclasses import dataclass\n\n_ANTHROPIC = \"deerflow.models.claude_provider:ClaudeChatModel\"\n\n" +
			"@dataclass(frozen=True)\nclass ManagedModelProvider:\n    id: str\n    display_name: str\n    endpoint: str | None\n    adapter: str = _OPENAI\n\n" +
			"PROVIDERS = (\n    ManagedModelProvider(\"anthropic\", \"Anthropic\", \"https://api.anthropic.com\", _ANTHROPIC, \"anthropic-messages\"),\n" +
			"    ManagedModelProvider(\"stepfun\", \"StepFun\", \"https://api.stepfun.com/v1\", _STEPFUN),\n)\n",
		"backend/deerflow/config/cards.py": "class Card:\n    id: str\n    homepage: str\n\nCARDS = [Card(\"mistral\", \"https://api.mistral.ai\")]\n",
		"packages/web-search/src/catalog.ts": "function capability(\n  feature: WebSearchCapability,\n  apiKey: 'required' | 'optional' | 'unused',\n  defaultApiHost?: string\n" +
			"): Cap {\n  return Object.freeze({ capability: feature, apiKey, defaultApiHost })\n}\n" +
			"export const CATALOG = {\n  tavily: provider('tavily', 'Tavily', [capability('searchKeywords', 'required', 'https://api.tavily.com')]),\n}\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "stepfun": TierCalled, "tavily": TierCalled, "mistral": TierMentioned})
}

// W2: the app's own class that subclasses a vendor's LangChain chat class
// (deer-flow gemini.py) uses that vendor. A subclass of a carrier class
// (ChatOpenAI: the base URL decides the vendor) or of an SDK error is not
// a call.
func TestBenchRun7W2VendorSubclass(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"backend/deerflow/models/gemini.py":          "from langchain_google_genai import ChatGoogleGenerativeAI\n\n\nclass GeminiChatModel(ChatGoogleGenerativeAI):\n    \"\"\"Gemini chat model.\"\"\"\n",
		"backend/deerflow/models/openai_response.py": "from langchain_openai import ChatOpenAI\n\n\nclass GuardedChatOpenAI(ChatOpenAI):\n    pass\n",
		"backend/deerflow/models/errors.py":          "from mistralai import SDKError\n\n\nclass RetryableError(SDKError):\n    pass\n",
	})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled, "openai": TierMentioned, "mistral": TierMentioned})
}

// W3: a hosted base URL in a provider-registry file (cherry-studio
// provider-registry/src/providers/<name>.ts, chatbox definitions/longcat.ts)
// is an unlisted AI endpoint even though the file imports no AI library:
// the base-URL setting sits next to an LLM client name. A base URL with no
// AI name near it stays out.
func TestBenchRun7W3RegistryBaseURL(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"packages/provider-registry/src/providers/qiniu.ts": "import { openaiCompatible } from './types'\n\nexport default openaiCompatible({\n  id: 'qiniu',\n" +
			"  name: 'Qiniu',\n  baseUrl: 'https://api.qnaigc.com',\n  anthropic: 'https://api.qnaigc.com',\n})\n",
		"src/shared/providers/definitions/longcat.ts": "import { defineProvider } from '../registry'\n\nconst LONGCAT_API_HOST = 'https://api.longcat.chat/openai/v1'\n\n" +
			"export const longCatProvider = defineProvider({\n  name: 'LongCat',\n  type: ModelProviderType.OpenAI,\n  defaultSettings: {\n    apiHost: LONGCAT_API_HOST,\n  },\n})\n",
		"src/billing/client.ts": "import axios from 'axios'\nexport const billing = axios.create({ baseURL: 'https://api.billing-vendor.com/v1' })\n",
		// lobe-chat chatGPT.ts: an OAuth token endpoint next to sdkType: 'openai' is a login, not an AI request
		"packages/model-bank/src/modelProviders/chatGPT.ts": "const ChatGPT = {\n  settings: {\n    oauthDeviceFlow: {\n" +
			"      deviceCodeEndpoint: 'https://auth.openai.com/api/accounts/deviceauth/usercode',\n      tokenEndpoint: 'https://auth.openai.com/oauth/token',\n" +
			"    },\n    sdkType: 'openai',\n  },\n};\n",
		// lobe-chat bailianCodingPlan: a DashScope subdomain is DashScope
		"packages/model-runtime/src/providers/bailianCodingPlan/index.ts": "import { createOpenAICompatibleRuntime } from '../../core/openaiCompatibleFactory';\n" +
			"export const LobeBailianCodingPlanAI = createOpenAICompatibleRuntime({\n  baseURL: 'https://coding.dashscope.aliyuncs.com/v1',\n});\n",
	})
	wantTiers(t, inv, map[string]string{"endpoint:api.qnaigc.com": TierUnlisted, "endpoint:api.longcat.chat": TierUnlisted, "endpoint:api.billing-vendor.com": "",
		"endpoint:auth.openai.com": "", "endpoint:coding.dashscope.aliyuncs.com": "", "dashscope": TierCalled})
}

// W4: non-AI hosts are not AI vendors or endpoints: a vendor's site root as
// a mini-app link (cherry-studio miniApps.ts), a WeCom chat-channel request
// and a LinkedIn OAuth URL (postiz linkedin.provider.ts) in AI-related files.
// Metaso's search API on the same domain is still a call.
func TestBenchRun7W4NonAIHosts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/shared/data/presets/miniApps.ts": "export const MINI_APPS = [\n  {\n    id: 'metaso',\n    name: 'Metaso',\n    logo: 'metaso',\n" +
			"    url: 'https://metaso.cn/',\n    supportedRegions: ['CN', 'Global']\n  },\n]\n",
		"src/main/ai/channels/ChannelRegistration.ts": "import { generateText } from 'ai'\nimport { createOpenAI } from '@ai-sdk/openai'\n" +
			"const result = wecomBegin.parse(\n  await this.request(\n    `https://work.weixin.qq.com/ai/qc/generate?source=cherry-studio&plat=${plat}`,\n    controller.signal\n  )\n).data\n",
		"libraries/integrations/social/linkedin.provider.ts": "import { fetchLinkPreview } from '@gitroom/nestjs-libraries/openai/extract.content.service';\n" +
			"export class LinkedinProvider {\n  async generateAuthUrl() {\n    const state = makeSecureId(6);\n" +
			"    const url = `https://www.linkedin.com/oauth/v2/authorization?response_type=code&client_id=${\n      process.env.LINKEDIN_CLIENT_ID\n" +
			"    }&prompt=none&redirect_uri=${encodeURIComponent(r)}&state=${state}`;\n    return {\n      url,\n      state,\n    };\n  }\n}\n",
	})
	for _, p := range inv.Providers {
		if p.Tier != TierMentioned {
			t.Errorf("non-AI host listed: %s (%s)", p.ID, p.Tier)
		}
	}
	inv, _ = scanTree(t, map[string]string{"src/search/metaso.ts": "export const search = (q: string) =>\n" +
		"  fetch('https://metaso.cn/api/v1/search', { method: 'POST', body: JSON.stringify({ q }) })\n"})
	wantTiers(t, inv, map[string]string{"metaso": TierCalled})
}
