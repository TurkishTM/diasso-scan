package scanner

import (
	"strings"
	"testing"
)

// #47 (AFFiNE 11cdc80, obsidian-smart-connections 21064d2): LLM requests go
// through crates.io llm_adapter or a "file:../" package outside the repo, so
// the report was silent. The header now says provider code is outside the repo.
func TestIssue47AIDependencyOutsideRepo(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"Cargo.toml": "[workspace.dependencies]\nllm_adapter = { version = \"0.4.2\", default-features = false }\nllm-local = { path = \"crates/llm-local\" }\nserde = \"1\"\n",
		"package.json": "{\n  \"dependencies\": {\n    \"smart-chat-model\": \"file:../jsbrains/smart-chat-model\",\n" +
			"    \"smart-utils\": \"file:../jsbrains/smart-utils\",\n    \"web-chat\": \"file:./packages/web-chat\"\n  }\n}\n",
	})
	want := []string{"Cargo.toml:2 llm_adapter", "package.json:3 smart-chat-model (../jsbrains/smart-chat-model)"}
	if strings.Join(inv.ExternalAI, "|") != strings.Join(want, "|") {
		t.Fatalf("ExternalAI = %q, want %q", inv.ExternalAI, want)
	}
	var b strings.Builder
	if err := WritePage(&b, inv); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "**AI code outside this repo:**") {
		t.Fatal("header note missing")
	}

	inv, _ = scanTree(t, map[string]string{"package.json": "{\"dependencies\": {\"openai\": \"^4\"}}\n"})
	if len(inv.ExternalAI) != 0 {
		t.Fatalf("ExternalAI = %q, want none", inv.ExternalAI)
	}
}
