package scanner

import (
	"regexp"
	"strings"
)

// Ruby (leads QA C1). Ruby has no import that binds a vendor name, so calls
// are read from the SDK's own constants (OpenAI::Client.new,
// Aws::BedrockRuntime::Client.new: the provider table's Calls), langchainrb
// classes, RubyLLM's per-provider config keys, and HTTP requests to vendor
// hosts. ponytail: line regexes like the other languages; heredoc prompt text
// is read as code (a vendor constant written in a prompt would count).

var (
	rbRequireRe = regexp.MustCompile(`^\s*require\s*\(?\s*["']([\w/.-]+)["']`)
	// rbLangchainRe: langchainrb's LLM and vector-search classes.
	rbLangchainRe = regexp.MustCompile(`\bLangchain::(?:LLM|Vectorsearch)::(\w+)\.new\b`)
	// rbLLMKeyRe: RubyLLM / ai-agents config (config.openai_api_key = ...).
	rbLLMKeyRe   = regexp.MustCompile(`\bconfig\.(\w+?)_api_key\s*=\s*\S`)
	rbLLMFileRe  = regexp.MustCompile(`\bRubyLLM\b|\bAgents\.configure\b`)
	rbProviderRe = regexp.MustCompile(`\bprovider:\s*:(\w+)`)
	rbInterpRe   = regexp.MustCompile(`#\{\s*([A-Za-z_@][\w.@]*)[^}]*\}`)
	rbPromptRe   = regexp.MustCompile(`(?i)\b\w*(?:prompt|content|instructions?|system|query|template|message)\w*\s*(?:[:=]|=>)\s*(?:"|<<[~-]?["']?[A-Z_]+)`)
)

// rbRequire maps require names that differ from the gem name.
var rbRequire = map[string]string{"langchain": "langchain", "qdrant": "qdrant", "cohere": "cohere", "ruby/openai": "openai"}

// rubyLLMProv: RubyLLM provider names (config keys and provider: symbols).
var rubyLLMProv = map[string]string{
	"openai": "openai", "anthropic": "anthropic", "gemini": "google-gemini", "vertexai": "google-vertex", "bedrock": "bedrock",
	"openrouter": "openrouter", "deepseek": "deepseek", "mistral": "mistral", "perplexity": "perplexity", "xai": "xai",
	"ollama": "ollama", "gpustack": "local",
}

// rubyLines blanks =begin / =end comment blocks, keeping line numbers.
func rubyLines(raw []string) []string {
	out := make([]string, len(raw))
	block := false
	for i, l := range raw {
		t := strings.TrimRight(l, "\r")
		switch {
		case !block && (t == "=begin" || strings.HasPrefix(t, "=begin ")):
			block = true
		case block:
			block = !(t == "=end" || strings.HasPrefix(t, "=end "))
		default:
			out[i] = l
		}
	}
	return out
}

// rubyFindings: the Ruby-only shapes on one line (comments already removed).
func rubyFindings(line string, llmFile bool, f func(kind, prov, match string) Finding) (out []Finding) {
	if m := rbRequireRe.FindStringSubmatch(line); m != nil {
		id := gemProviders[m[1]]
		if id == "" {
			id = rbRequire[m[1]]
		}
		if id != "" {
			out = append(out, f("import", id, m[1]))
		}
	}
	if m := rbLangchainRe.FindStringSubmatch(line); m != nil {
		if id := classProvider(m[1]); id != "" {
			out = append(out, f("vendor-call", id, strings.TrimSuffix(m[0], ".new")+".new()"))
		}
	}
	if m := rbLLMKeyRe.FindStringSubmatch(line); m != nil && llmFile {
		if id := rubyLLMProv[m[1]]; id != "" {
			out = append(out, f("vendor-call", id, "RubyLLM configured with config."+m[1]+"_api_key"))
		}
	}
	return out
}
