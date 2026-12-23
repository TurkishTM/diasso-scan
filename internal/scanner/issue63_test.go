package scanner

import "testing"

// #63 (BerriAI/liteLLM-proxy@1ef69ae): def completion(...) was read as a
// LiteLLM call, and litellm.completion(**kwargs), whose model comes with each
// request, took its vendor from `import openai.error` in the same file.
func TestIssue63LiteLLMDefAndModellessCall(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"llm.py": "import openai.error\n\nimport litellm\n\n\n" +
			"def completion(**kwargs) -> litellm.ModelResponse:\n" +
			"    return litellm.completion(**kwargs)\n",
		"main.py": "import litellm\nfrom fastapi import Request\n\n\n" +
			"async def completion(request: Request):\n    data = await request.json()\n    return llm.completion(**data)\n",
	})
	notCalled(t, inv, "openai")
	for _, f := range inv.Findings {
		if f.Kind == "call" && f.Provider != "" {
			t.Errorf("call %s:%d %q placed on %s", f.File, f.Line, f.Match, f.Provider)
		}
		if f.Kind == "call" && (f.Line == 6 && f.File == "llm.py" || f.File == "main.py" && f.Line == 5) {
			t.Errorf("definition read as a call: %s:%d %q", f.File, f.Line, f.Match)
		}
	}

	// A call that names its model still goes to that vendor.
	inv, _ = scanTree(t, map[string]string{"app.py": "import litellm\n\n" +
		"resp = litellm.completion(model=\"anthropic/claude-sonnet-4-5\", messages=msgs)\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})
}
