package scanner

import (
	"regexp"
	"strings"
)

// Rust (leads QA W1): Cargo.toml crates, `use` imports, base-URL constants
// and requests (shared host rules), rig and async-openai clients.
// ponytail: line regexes; a lifetime ('a) can confuse the per-line quote
// tracking of comments, which only loses evidence on that line.

var crateProviders = map[string]string{
	"async-openai": "openai", "openai-api-rs": "openai", "async-anthropic": "anthropic", "anthropic-sdk": "anthropic",
	"misanthropic": "anthropic", "aws-sdk-bedrockruntime": "bedrock", "aws-sdk-bedrockagentruntime": "bedrock",
	"gemini-rust": "google-gemini", "google-generative-ai-rs": "google-gemini", "mistralai-client": "mistral",
	"ollama-rs": "ollama", "qdrant-client": "qdrant", "pinecone-sdk": "pinecone", "rig-core": "rig", "rig": "rig",
	"langchain-rust": "langchain", "genai": "rust-genai",
}

var (
	cargoDepRe = regexp.MustCompile(`^\s*([A-Za-z][\w-]*)\s*=`)
	rsUseRe    = regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))?\s+)?use\s+(\w+)`)
	// rsRigRe: rig provider clients (rig::providers::openai::Client::from_env()).
	rsRigRe = regexp.MustCompile(`\b(\w+)::Client::(?:new|from_env|builder|from_url)\b`)
	// rsOpenAIRe: async-openai's client; its base URL comes from with_api_base.
	rsOpenAIRe  = regexp.MustCompile(`\bClient::(?:new|with_config)\(`)
	rsAPIBaseRe = regexp.MustCompile(`with_api_base\(\s*`)
)

// rigProv: rig's provider modules.
var rigProv = map[string]string{
	"openai": "openai", "anthropic": "anthropic", "gemini": "google-gemini", "cohere": "cohere", "perplexity": "perplexity",
	"xai": "xai", "deepseek": "deepseek", "groq": "groq", "mistral": "mistral", "ollama": "ollama", "openrouter": "openrouter",
	"together": "together", "azure": "azure-openai", "huggingface": "huggingface", "voyageai": "voyage", "moonshot": "moonshot",
}

func crateID(name string) string { return crateProviders[strings.ReplaceAll(name, "_", "-")] }

// cargoNames keeps line numbers and returns the crate declared on each line
// of a [dependencies] / [workspace.dependencies] table (dev and build
// dependencies are not the product).
func cargoNames(raw []string) []string {
	out := make([]string, len(raw))
	deps := false
	for i, l := range raw {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			deps = strings.HasSuffix(strings.Trim(t, "[]"), "dependencies") && !strings.Contains(t, "dev-") && !strings.Contains(t, "build-")
			continue
		}
		if m := cargoDepRe.FindStringSubmatch(l); deps && m != nil {
			out[i] = m[1]
		}
	}
	return out
}

// rustLines blanks #[cfg(test)] items (inline unit-test modules), keeping
// line numbers. ponytail: brace counting without string awareness; a brace
// inside a string in a test module can end the blanking early.
func rustLines(raw []string) []string {
	out := stripBlockComments(raw)
	for i := 0; i < len(out); i++ {
		if strings.TrimSpace(out[i]) != "#[cfg(test)]" {
			continue
		}
		depth, opened := 0, false
		for ; i < len(out); i++ {
			depth += strings.Count(out[i], "{") - strings.Count(out[i], "}")
			opened = opened || strings.Contains(out[i], "{")
			done := opened && depth <= 0 || !opened && strings.HasSuffix(strings.TrimSpace(out[i]), ";")
			out[i] = ""
			if done {
				break
			}
		}
	}
	return out
}

// rustFindings: the Rust-only shapes on one line.
func rustFindings(line string, lines []string, i int, uses map[string]bool, f func(kind, prov, match string) Finding) (out []Finding) {
	if m := rsUseRe.FindStringSubmatch(line); m != nil {
		if id := crateID(m[1]); id != "" {
			out = append(out, f("import", id, m[1]))
		}
	}
	if m := rsRigRe.FindStringSubmatch(line); m != nil && uses["rig"] && rigProv[m[1]] != "" {
		out = append(out, f("vendor-call", rigProv[m[1]], m[0]+"() (rig)"))
	}
	if loc := rsOpenAIRe.FindStringIndex(line); loc != nil && uses["async_openai"] {
		host, set := "", false
		w := window(lines, i, loc[1]-1)
		if l := rsAPIBaseRe.FindStringIndex(w); l != nil {
			set = true
			if m := hostPortRe.FindStringSubmatch(argValue(w[l[1]:])); m != nil {
				host = strings.ToLower(m[1])
			}
		}
		out = append(out, carrierCall(f, "async_openai::Client", host, "", set))
	}
	return out
}

// rustUses: the crates a Rust file imports (use x::..., or x::path in code).
func rustUses(lines []string) map[string]bool {
	u := map[string]bool{}
	for _, l := range lines {
		if m := rsUseRe.FindStringSubmatch(l); m != nil {
			u[m[1]] = true
		}
		for _, c := range []string{"rig", "async_openai"} {
			if strings.Contains(l, c+"::") {
				u[c] = true
			}
		}
	}
	return u
}
