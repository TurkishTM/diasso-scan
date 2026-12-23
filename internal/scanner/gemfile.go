package scanner

import (
	"regexp"
	"strings"
)

var gemProviders = map[string]string{
	"ruby-openai": "openai", "openai": "openai", "anthropic": "anthropic",
	"langchainrb": "langchain", "cohere-ruby": "cohere", "aws-sdk-bedrockruntime": "bedrock",
	"pinecone": "pinecone", "qdrant-ruby": "qdrant",
	"ruby_llm": "ruby-llm", "ruby-anthropic": "anthropic", "aws-sdk-bedrockagentruntime": "bedrock", "gemini-ai": "google-gemini",
	"mistral-ai": "mistral", "groq": "groq", "replicate-ruby": "replicate", "weaviate-ruby": "weaviate", "milvus": "milvus",
	"ollama-ai": "ollama", "voyageai": "voyage", "firecrawl": "firecrawl", "firecrawl-sdk": "firecrawl", "langfuse": "langfuse",
	"langfuse-ruby": "langfuse", "neighbor": "pgvector", "pgvector": "pgvector", "omniai-openai": "openai", "omniai-anthropic": "anthropic",
}

var gemDeclaration = regexp.MustCompile(`^\s*gem\s+(?:"([\w.-]+)"|'([\w.-]+)')\s*(?:,|#|$)`)
var lockedGem = regexp.MustCompile(`^  ([\w.-]+)(?:!|\s+\([^)]*\)!?)?\s*$`)

// gemNames keeps line numbers aligned with the input. Bundler's specs also
// contain transitive dependencies, so read only the direct DEPENDENCIES list.
func gemNames(lines []string, lock bool) []string {
	names := make([]string, len(lines))
	var dependencies, comment bool
	for i, line := range lines {
		line = strings.TrimRight(line, "\r") // CRLF checkouts
		if lock {
			if line != "" && !strings.HasPrefix(line, " ") {
				dependencies = line == "DEPENDENCIES"
			}
			if dependencies {
				if m := lockedGem.FindStringSubmatch(line); m != nil {
					names[i] = m[1]
				}
			}
			continue
		}
		if line == "=begin" || strings.HasPrefix(line, "=begin ") {
			comment = true
		}
		if comment {
			if line == "=end" || strings.HasPrefix(line, "=end ") {
				comment = false
			}
			continue
		}
		if m := gemDeclaration.FindStringSubmatch(line); m != nil {
			names[i] = m[1] + m[2]
		}
	}
	return names
}
