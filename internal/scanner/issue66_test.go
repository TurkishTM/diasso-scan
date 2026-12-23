package scanner

import "testing"

// #66 (deepset-ai/haystack-rag-app@70c49c0): Haystack's vendor components
// (OpenAIGenerator, OpenAITextEmbedder, OpenAIDocumentEmbedder) send the
// prompt or the documents to the vendor. They were not mapped to it.
func TestIssue66HaystackComponents(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"backend/src/query/service.py": "from haystack import Pipeline\n" +
			"from haystack.components.embedders import OpenAITextEmbedder\n" +
			"from haystack.components.generators.openai import OpenAIGenerator\n\n" +
			"def build(config):\n    p = Pipeline()\n" +
			"    p.add_component(\"embedder\", OpenAITextEmbedder())\n" +
			"    p.add_component(\"llm\", OpenAIGenerator(model=config.llm_name))\n    return p\n",
		"backend/src/chat.py": "from haystack_integrations.components.generators.anthropic import AnthropicChatGenerator\n\n" +
			"gen = AnthropicChatGenerator(model=\"claude-sonnet-4-5\")\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "anthropic": TierCalled})

	// Local components (sentence-transformers, a local Hugging Face model) are not vendors,
	// and an OpenAIGenerator pointed at a local server is not OpenAI.
	inv, _ = scanTree(t, map[string]string{"app/local.py": "" +
		"from haystack.components.embedders import SentenceTransformersTextEmbedder\n" +
		"from haystack.components.generators import HuggingFaceLocalGenerator, OpenAIGenerator\n\n" +
		"emb = SentenceTransformersTextEmbedder(model=\"BAAI/bge-small-en-v1.5\")\n" +
		"gen = HuggingFaceLocalGenerator(model=\"google/flan-t5-large\")\n" +
		"llm = OpenAIGenerator(api_base_url=\"http://localhost:8000/v1\", model=\"mistral\")\n"})
	notCalled(t, inv, "openai", "huggingface")
}
