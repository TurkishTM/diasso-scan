package scanner

import "testing"

// #58 (run-llama/create-llama@97a7d9b): LlamaIndex.TS per-vendor packages
// (@llamaindex/mistral) were not tied to their vendor, so new MistralAI(...)
// was only a mention from the env var.
func TestIssue58LlamaIndexTSPackages(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"templates/providers/typescript/mistral/settings.ts": "" +
		"import { Settings } from \"llamaindex\";\n" +
		"import {\n  ALL_AVAILABLE_MISTRAL_MODELS,\n  MistralAI,\n  MistralAIEmbedding,\n} from \"@llamaindex/mistral\";\n\n" +
		"export function setupProvider() {\n" +
		"  Settings.llm = new MistralAI({\n    model: process.env.MODEL as keyof typeof ALL_AVAILABLE_MISTRAL_MODELS,\n  });\n}\n"})
	wantTiers(t, inv, map[string]string{"mistral": TierCalled})

	// The package name alone, in a dependency list, is a mention.
	inv, _ = scanTree(t, map[string]string{"package.json": "{\n  \"dependencies\": {\n    \"@llamaindex/groq\": \"^0.0.61\"\n  }\n}\n"})
	wantTiers(t, inv, map[string]string{"groq": TierMentioned})
}
