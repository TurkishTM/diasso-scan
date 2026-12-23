package scanner

import "testing"

// #32 (NextChat 1d3dc33): Azure OpenAI ships as a provider whose request path
// is `deployments/${deployName}/chat/completions?api-version=...` appended to
// AZURE_URL (which carries the /openai part), and it never showed up. And
// sharegpt.com, a POST that returns a share link, was an unlisted AI endpoint.
func TestIssue32NextChatAzureAndShareGPT(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/constant.ts": "" +
			"export const Azure = {\n" +
			"  ChatPath: (deployName: string, apiVersion: string) =>\n" +
			"    `deployments/${deployName}/chat/completions?api-version=${apiVersion}`,\n" +
			"};\n",
		"app/client/api.ts": "" +
			"import { ChatGPTApi } from \"./platforms/openai\";\n" +
			"export async function share(messages, avatarUrl) {\n" +
			"  const msgs = messages.map((m) => ({ from: m.role, value: m.content }));\n" +
			"  console.log(\"[Share]\", messages, msgs);\n" +
			"  const rawUrl = \"https://sharegpt.com/api/conversations\";\n" +
			"  const res = await fetch(rawUrl, {\n" +
			"    body: JSON.stringify({ avatarUrl, items: msgs }),\n" +
			"    method: \"POST\",\n" +
			"  });\n" +
			"  return res.json();\n" +
			"}\n",
	})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCalled, "endpoint:sharegpt.com": ""})
	if !outbound(inv, "sharegpt.com") {
		t.Error("sharegpt.com: want an outbound host")
	}

	// A deployments path without Azure's api-version query names no vendor.
	inv, _ = scanTree(t, map[string]string{"src/deploy.ts": "" +
		"const p = `deployments/${id}/chat/completions`;\n" +
		"const q = `deployments/${id}/status?api-version=${v}`;\n"})
	notCalled(t, inv, "azure-openai")
}
