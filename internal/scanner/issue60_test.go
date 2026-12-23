package scanner

import "testing"

// #60 (langchain4j-examples@5926397): a Java package folder named example
// (src/main/java/dev/langchain4j/example/gemini) made product code dev-only.
// Below src/main/java the folders are package names.
func TestIssue60JavaPackageNamedExample(t *testing.T) {
	lc4j := "package dev.langchain4j.example.gemini;\n\nimport dev.langchain4j.model.googleai.GoogleAiGeminiChatModel;\n\n" +
		"public class Example01_SimpleChat {\n  public static void main(String[] args) {\n" +
		"    ChatModel model = GoogleAiGeminiChatModel.builder()\n        .apiKey(System.getenv(\"GEMINI_AI_KEY\"))\n        .build();\n  }\n}\n"
	inv, _ := scanTree(t, map[string]string{"google-ai-gemini-examples/src/main/java/dev/langchain4j/example/gemini/Example01_SimpleChat.java": lc4j})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled})

	// A top-level examples/ module is still sample code.
	inv, _ = scanTree(t, map[string]string{"examples/gemini/src/main/java/dev/acme/Chat.java": lc4j})
	notCalled(t, inv, "google-gemini")
}
