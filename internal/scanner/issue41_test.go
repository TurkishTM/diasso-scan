package scanner

import "testing"

// #41 (zammad a425863): lib/ai/provider/azure.rb posts to
// config[:url_completions] (Azure was not reported at all), and
// lib/ai/provider/zammad_ai.rb sends to the project's own hosted AI service
// ai.zammad.com, which was dropped as the project's own domain.
func TestIssue41ZammadProviders(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"lib/ai/provider/azure.rb": "" +
			"class AI::Provider::Azure < AI::Provider\n" +
			"  def chat(prompt)\n" +
			"    UserAgent.post(config[:url_completions], { messages: [{ role: 'user', content: prompt }] }, { bearer_token: config[:token] })\n" +
			"  end\n" +
			"end\n",
		"lib/ai/provider/zammad_ai.rb": "" +
			"class AI::Provider::ZammadAI < AI::Provider\n" +
			"  ZAMMAD_AI_API_BASE_URL = 'https://ai.zammad.com'.freeze\n\n" +
			"  def self.base_url(config)\n" +
			"    ENV['ZAMMAD_AI_API_URL'] || config[:url] || ZAMMAD_AI_API_BASE_URL\n" +
			"  end\n" +
			"end\n",
		"package.json": "{\n  \"name\": \"zammad\",\n  \"private\": true\n}\n",
	})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCustomerKey, "endpoint:ai.zammad.com": TierUnlisted})

	// The project's own non-AI host (an update or help service) is still dropped.
	inv, _ = scanTree(t, map[string]string{
		"lib/ai/provider/zammad_ai.rb": "" +
			"class AI::Provider::ZammadAI < AI::Provider\n" +
			"  UPDATE_BASE_URL = 'https://updates.zammad.com'.freeze\n" +
			"end\n",
		"package.json": "{\n  \"name\": \"zammad\",\n  \"private\": true\n}\n",
	})
	if tierOf(inv, "endpoint:updates.zammad.com") != "" {
		t.Error("updates.zammad.com: the project's own host, want no row")
	}
}

// A vendor-named class outside an AI provider folder (an OmniAuth strategy, a
// payments provider) is not an AI client.
func TestIssue41ClassNeedsAIProviderDir(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"lib/omniauth/providers/azure.rb": "class Azure < OmniAuth::Strategies::OAuth2\nend\n",
		"app/models/providers/cohere.rb":  "class Cohere < ApplicationRecord\nend\n",
	})
	notCalled(t, inv, "azure-openai", "cohere")
}
