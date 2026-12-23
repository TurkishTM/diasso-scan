package scanner

import "testing"

// #44 (Skyvern ece3382): a call-context object from the SDK's tool helpers
// (BetaToolsetCallContext from anthropic.tools.computer), a tool-definition
// decorator (@beta_async_tool) and a private helper (openapi_dumps from
// anthropic._utils) make no request, yet each was an Anthropic vendor-call.
func TestIssue44SDKHelpersAreNotCalls(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"skyvern/assist/openrouter.py": "" +
		"from anthropic import beta_async_tool\n" +
		"from anthropic.tools import ToolError\n" +
		"from anthropic.tools.computer import BetaToolsetCallContext\n" +
		"from anthropic._utils._json import openapi_dumps\n\n" +
		"@beta_async_tool\n" +
		"async def act(desk, member, member_input):\n" +
		"    size = len(openapi_dumps(member_input))\n" +
		"    return await desk.call(BetaToolsetCallContext(), member, member_input)\n"})
	notCalled(t, inv, "anthropic")

	// The client itself still counts.
	inv, _ = scanTree(t, map[string]string{"skyvern/forge/forge_app.py": "" +
		"from anthropic import Anthropic\n" +
		"client = Anthropic()\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})
}
