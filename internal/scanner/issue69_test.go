package scanner

import "testing"

// #69 (pydantic/pydantic-ai@7ab1a8a): Pydantic AI's google: prefix
// (Agent('google:gemini-...')) was not a known provider prefix, so the call
// was dropped and Gemini read as a mention from GEMINI_API_KEY.
func TestIssue69PydanticAIGooglePrefix(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app/sql_gen.py": "" +
		"from pydantic_ai import Agent\n\n" +
		"agent = Agent[Deps, Response](\n    'google:gemini-3-flash-preview',\n    output_type=Response,\n)\n"})
	wantTiers(t, inv, map[string]string{"google-gemini": TierCalled})
}
