package scanner

import "testing"

// Scanner gap 12-24 (Metabase): Clojure was not read, so its LLM provider
// table (default base URLs) and deps.edn / project.clj coordinates were
// invisible. They now get the language-neutral line rules and the JVM
// artifact table; ; comments do not count.
func TestGapClojure(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/app/llm/provider.clj": "(ns app.llm.provider)\n(def providers\n  {:anthropic {:base-url \"https://api.anthropic.com\"}})\n" +
			";; see https://api.mistral.ai/v1 later\n",
		"deps.edn":    "{:deps {com.openai/openai-java {:mvn/version \"2.0.0\"} ; the OpenAI SDK\n        org.clojure/clojure {:mvn/version \"1.12.0\"}}}\n ; dev.langchain4j/langchain4j-mistral-ai dropped\n",
		"project.clj": "(defproject app \"0.1.0\"\n  :dependencies [[software.amazon.awssdk/bedrockruntime \"2.25.0\"]])\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierMentioned, "openai": TierMentioned, "bedrock": TierMentioned, "mistral": ""})
}
