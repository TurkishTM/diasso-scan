package scanner

import "testing"

// #61 (langchain4j-examples@5926397): AnthropicChatModelTest.java under
// src/main/java is a runnable demo compiled into the module, not a JUnit test.
// Only a main source set lifts the FooTest name rule. The watsonx and Ollama
// clients there take their base URL from config, which keeps the service.
func TestIssue61TestNamedClassInSrcMain(t *testing.T) {
	src := map[string]string{
		"anthropic-examples/src/main/java/AnthropicChatModelTest.java": "import dev.langchain4j.model.anthropic.AnthropicChatModel;\n\n" +
			"class AnthropicChatModelTest {\n  public static void main(String[] args) {\n" +
			"    ChatModel model = AnthropicChatModel.builder()\n        .apiKey(System.getenv(\"ANTHROPIC_API_KEY\"))\n        .build();\n  }\n}\n",
		"watsonx-ai-examples/src/main/java/WatsonxChatModelTest.java": "import dev.langchain4j.model.watsonx.WatsonxChatModel;\n\n" +
			"class WatsonxChatModelTest {\n  public static void main(String[] args) {\n" +
			"    ChatModel model = WatsonxChatModel.builder()\n        .baseUrl(System.getenv(\"WATSONX_URL\"))\n        .apiKey(System.getenv(\"WATSONX_API_KEY\"))\n        .build();\n  }\n}\n",
		// An Ollama client's base URL from config is still an Ollama server.
		"ollama-examples/src/main/java/OllamaChatModelTest.java": "import dev.langchain4j.model.ollama.OllamaChatModel;\n\n" +
			"class OllamaChatModelTest {\n  void simple() {\n    ChatModel chatModel = OllamaChatModel.builder()\n" +
			"        .baseUrl(ollamaBaseUrl(ollama))\n        .modelName(MODEL_NAME)\n        .build();\n  }\n}\n",
	}
	inv, _ := scanTree(t, src)
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "ibm-watsonx": TierCalled, "ollama": TierCalled})
	for _, p := range inv.Providers {
		if p.Tier == TierUnlisted {
			t.Errorf("unlisted row %s: a watsonx or Ollama base URL from config is still that service", p.ID)
		}
	}

	// The same class outside src/main (a plain module folder) is still a test.
	inv, _ = scanTree(t, map[string]string{"lib/AnthropicChatModelTest.java": src["anthropic-examples/src/main/java/AnthropicChatModelTest.java"]})
	notCalled(t, inv, "anthropic")
}
