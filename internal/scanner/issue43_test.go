package scanner

import "testing"

// #43 (gptme/gptme@409885a): OpenCode Go's endpoint opencode.ai/inference/go
// read as an unlisted host. It is OpenCode's gateway, same vendor and key as Zen.
func TestIssue43OpenCodeGoEndpoint(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"gptme/llm/llm_openai.py": "from openai import OpenAI\n\n" +
		"def init(provider, api_key):\n    if provider == \"opencode-go\":\n" +
		"        return OpenAI(\n            api_key=api_key,\n            base_url=\"https://opencode.ai/inference/go/openai/v1\",\n        )\n"})
	wantTiers(t, inv, map[string]string{"opencode-zen": TierCalled})
	for _, p := range inv.Providers {
		if p.Tier == TierUnlisted {
			t.Errorf("unlisted row %s", p.ID)
		}
	}
	// The site itself (docs pages) is not the gateway.
	inv, _ = scanTree(t, map[string]string{"README.py": "DOCS = \"https://opencode.ai/docs/providers\"\n"})
	notCalled(t, inv, "opencode-zen")
}
