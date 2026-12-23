package scanner

import "testing"

// #40 (Stirling-PDF cb1274f): Pydantic AI's per-vendor provider and model
// classes (pydantic_ai.providers.anthropic.AnthropicProvider,
// pydantic_ai.models.openai.OpenAIChatModel) and its "provider:model" ids
// were not read, so Anthropic and OpenAI were only mentioned.
func TestIssue40PydanticAI(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"engine/src/stirling/services/runtime.py": "" +
		"import os\n" +
		"from pydantic_ai.models.anthropic import AnthropicModel\n" +
		"from pydantic_ai.models.openai import OpenAIChatModel\n" +
		"from pydantic_ai.providers.anthropic import AnthropicProvider\n" +
		"from pydantic_ai.providers.openai import OpenAIProvider\n\n" +
		"def build(model_name, provider_name, key=None):\n" +
		"    if provider_name == \"anthropic\":\n" +
		"        return AnthropicModel(model_name, provider=AnthropicProvider(api_key=key or os.environ.get(\"ANTHROPIC_API_KEY\")))\n" +
		"    openai_provider = OpenAIProvider(api_key=key) if key else OpenAIProvider()\n" +
		"    return OpenAIChatModel(model_name, provider=openai_provider)\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "openai": TierCalled})

	// Agent("provider:model") in a repo that imports pydantic_ai.
	inv, _ = scanTree(t, map[string]string{"app/agent.py": "" +
		"from pydantic_ai import Agent\n\n" +
		"agent = Agent(\"google-gla:gemini-2.5-flash\", system_prompt=\"Be brief.\")\n" +
		"fallback = Agent(\"grok:grok-4\")\n"})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled, "xai": TierCalled})

	// OpenAIProvider pointed at another vendor is that vendor's, like OpenAI(base_url=...).
	inv, _ = scanTree(t, map[string]string{"app/voyage.py": "" +
		"from pydantic_ai.providers.openai import OpenAIProvider\n" +
		"provider = OpenAIProvider(base_url=\"https://api.voyageai.com/v1\", api_key=key)\n"})
	wantTiers(t, inv, map[string]string{"voyage": TierCalled})
	notCalled(t, inv, "openai")
}

// The rule needs Pydantic AI: a repo's own OpenAIProvider class, and a
// "provider:model" string without a pydantic_ai import, stay out.
func TestIssue40Guards(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/providers.ts": "" +
		"class OpenAIProvider { constructor(cfg) { this.cfg = cfg } }\n" +
		"export const p = new OpenAIProvider({ apiKey: k })\n"})
	notCalled(t, inv, "openai")

	inv, _ = scanTree(t, map[string]string{"app/models.py": "" +
		"MODELS = [\"google-gla:gemini-2.5-flash\", \"grok:grok-4\"]\n"})
	notCalled(t, inv, "google-gemini", "xai")
}
