package scanner

import "testing"

// Scanner gap 12-24 (OpenHands): a LiteLLM "provider/model" id routes to its
// provider when the repo declares or pins LiteLLM, not only when it imports
// it. OpenHands' UI picks "openai/..." and its launcher pins litellm in
// config/python-constraints.txt. Without any LiteLLM the id stays a mention.
func TestGapLiteLLMDependency(t *testing.T) {
	ui := map[string]string{"src/settings.ts": "export const DEFAULT = { llm_model: \"anthropic/claude-sonnet-4-5\" };\n"}
	with := func(rel, body string) map[string]string {
		m := map[string]string{rel: body}
		for k, v := range ui {
			m[k] = v
		}
		return m
	}
	for name, files := range map[string]map[string]string{
		"requirements": with("requirements.txt", "litellm==1.50.0\n"),
		"pyproject":    with("pyproject.toml", "[project]\nname = \"x\"\ndependencies = [\"litellm>=1.40\"]\n"),
		"constraints":  with("config/python-constraints.txt", "aiohttp==3.9\nlitellm==1.108.32\n"),
	} {
		inv, _ := scanTree(t, files)
		if got := tierOf(inv, "anthropic"); got != TierCalled {
			t.Errorf("%s: anthropic tier = %q, want %q", name, got, TierCalled)
		}
	}
	for name, files := range map[string]map[string]string{
		"no litellm":    ui,
		"other pin":     with("constraints.txt", "litellm-proxy-extras==0.1\nopenai==1.0\n"),
		"commented pin": with("constraints.txt", "# litellm==1.0\n"),
	} {
		inv, _ := scanTree(t, files)
		if got := tierOf(inv, "anthropic"); got == TierCalled {
			t.Errorf("%s: anthropic tier = %q, want a mention", name, got)
		}
	}
}
