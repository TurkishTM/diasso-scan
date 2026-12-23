package scanner

import (
	"strings"
	"testing"
)

// v0.5.7: Java, Kotlin, C#, PHP and Swift files get the language-neutral line
// rules (hosts, base URLs, env names, model ids, vendor calls), plus the Java
// SDK client builders. One fixture per language; keys are fakes.
func TestV057JavaBuilders(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/main/java/app/llm/AnthropicFactory.java": "package app.llm;\n\nimport com.anthropic.client.okhttp.AnthropicOkHttpClient;\n\n" +
			"class AnthropicFactory {\n  AnthropicClient build(String key) {\n    final var builder = AnthropicOkHttpClient.builder();\n    builder.apiKey(key);\n    return builder.build();\n  }\n}\n",
		"src/main/java/app/llm/BedrockFactory.java": "package app.llm;\n\nimport software.amazon.awssdk.services.bedrockruntime.BedrockRuntimeClient;\n\n" +
			"class BedrockFactory {\n  BedrockRuntimeClient c = BedrockRuntimeClient.builder().region(Region.of(r)).build();\n}\n",
		"src/main/java/app/llm/AzureClient.java": "package app.llm;\n\nimport dev.langchain4j.model.azure.AzureOpenAiChatModel;\n\n" +
			"class AzureClient {\n  ChatModel m = AzureOpenAiChatModel.builder()\n      .endpoint(endpoint)\n      .apiKey(key)\n      .build();\n}\n",
		// An OpenAI SDK client built for Mistral's OpenAI-compatible API is Mistral, not OpenAI.
		"src/main/java/app/llm/MistralFactory.java": "package app.llm;\n\nimport com.openai.client.okhttp.OpenAIOkHttpClient;\n\n" +
			"class MistralFactory {\n  static final String DEFAULT_MISTRAL_API_ENDPOINT = \"https://api.mistral.ai/v1\";\n  OpenAIClient build() {\n    final var builder = OpenAIOkHttpClient.builder();\n    builder.baseUrl(DEFAULT_MISTRAL_API_ENDPOINT);\n    return builder.build();\n  }\n}\n",
		// LangChain4j's OpenAI model with a base URL from config: not OpenAI.
		"src/main/java/app/llm/CompatClient.java": "package app.llm;\n\nimport dev.langchain4j.model.openai.OpenAiChatModel;\n\n" +
			"class CompatClient {\n  ChatModel m = OpenAiChatModel.builder()\n      .baseUrl(endpoint)\n      .modelName(model)\n      .build();\n}\n",
		// The app's own record named like a LangChain vector store is a declaration, not a call.
		"src/main/java/app/store/ElasticsearchVectorStore.java": "package app.store;\n\npublic record ElasticsearchVectorStore(Configuration elasticsearch) {}\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "bedrock": TierCalled, "azure-openai": TierCalled, "mistral": TierCalled,
		"openai": "", "elasticsearch": ""})
}

func TestV057Kotlin(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/commonMain/kotlin/llm/DashscopeClient.kt": "package llm\n\nclass DashscopeClient(\n    private val apiKey: String,\n    baseUrl: String = \"https://dashscope-intl.aliyuncs.com/\",\n) {\n    suspend fun chat(body: String) = http.post(baseUrl + \"compatible-mode/v1/chat/completions\") { setBody(body) }\n}\n"})
	wantTiers(t, inv, map[string]string{"dashscope": TierCalled})
}

func TestV057CSharp(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/Api/Llm.cs":        "namespace Api;\n\npublic class Llm\n{\n    private const string Endpoint = \"https://api.openai.com/v1/chat/completions\";\n    public Task<HttpResponseMessage> Ask(HttpClient h, string body) => h.PostAsync(Endpoint, new StringContent(body));\n}\n",
		"src/Api/LlmTests.cs":   "public class LlmTests { const string U = \"https://api.anthropic.com/v1/messages\"; }\n", // xUnit test class
		"src/Api/LatestFeed.cs": "public class LatestFeed { }\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "anthropic": ""})
	if len(inv.Unanalysed) != 0 {
		t.Errorf("C# counted as unanalysed: %v", inv.Unanalysed)
	}
}

func TestV057PHP(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"lib/AppInfo/Application.php": "<?php\nnamespace OCA\\Ai\\AppInfo;\n\nclass Application {\n\tpublic const OPENAI_API_BASE_URL = 'https://api.openai.com/v1';\n}\n"})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}

func TestV057Swift(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"macapp/Configuration/AppConstants.swift": "struct AppConstants {\n    static let services = [\n        Service(name: \"xAI\", url: \"https://api.x.ai/v1/chat/completions\", defaultModel: \"grok-4\"),\n    ]\n}\n",
		"macappTests/ChatTests.swift": "let u = \"https://api.deepseek.com/chat/completions\"\n"})
	wantTiers(t, inv, map[string]string{"xai": TierCalled, "deepseek": ""})
}

// Test classes are named FooTest / FooTests; Latest.java and Contest.php are not tests.
func TestV057ClassTestNames(t *testing.T) {
	for name, want := range map[string]bool{"ClientTest.java": true, "ClientTests.kt": true, "ClientTests.cs": true, "ClientTest.php": true, "ChatTests.swift": true, "ModelSignInFixture.swift": true, "apps/ios/UITests/SnapshotUITests+Chat.swift": true, "src/Api.UnitTests/Helpers.cs": true, "macaiTests/Mock.swift": true, "src/Tests/x.py": false, "Demo+LaunchFixtures.swift": true,
		"Latest.java": false, "Contest.php": false, "latest.kt": false, "Client.java": false} {
		if got := isTestFile(name); got != want {
			t.Errorf("isTestFile(%q) = %v, want %v", name, got, want)
		}
	}
}

// The models.dev catalog names an unlisted endpoint and never changes its tier.
func TestV057CatalogNamesOnly(t *testing.T) {
	inv, out := scanTree(t, map[string]string{"app/llm.ts": "import OpenAI from \"openai\";\nconst c = new OpenAI({ baseURL: \"https://api.regolo.ai/v1\", apiKey: process.env.REGOLO_KEY });\n"})
	wantTiers(t, inv, map[string]string{"endpoint:api.regolo.ai": TierUnlisted, "openai": ""})
	if c, ok := catalogHosts["api.regolo.ai"]; !ok || !strings.Contains(out, c.Name+" (api.regolo.ai, named from the models.dev catalog)") {
		t.Errorf("catalog name missing for api.regolo.ai (%v)", c)
	}
}
