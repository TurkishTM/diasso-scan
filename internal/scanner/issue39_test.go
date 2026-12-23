package scanner

import "testing"

// Issue 39: a package registry is not an AI endpoint. A search against
// registry.npmjs.org, in a file that does use a model, was reported as an
// unlisted AI endpoint.
func TestIssue39PackageRegistryIsNotUnlisted(t *testing.T) {
	for _, h := range []string{
		"registry.npmjs.org",
		"pypi.org",
		"files.pythonhosted.org",
		"crates.io",
		"static.crates.io",
		"proxy.golang.org",
		"sum.golang.org",
	} {
		if !nonAIHost(h) {
			t.Errorf("nonAIHost(%q) = false, want true (package registry, not an AI endpoint)", h)
		}
	}

	inv, _ := scanTree(t, map[string]string{
		"src/copilot/core.ts": "import OpenAI from 'openai';\nimport { getCurrentModel } from '$lib/aiStore';\n" +
			"export async function search(q: string) {\n  const model = getCurrentModel();\n  if (!model) throw new Error('No model selected');\n" +
			"  const r = await fetch(`https://registry.npmjs.org/-/v1/search?text=${encodeURIComponent(q)}`);\n  return r.json();\n}\n",
	})
	for _, p := range inv.Providers {
		if p.ID == "endpoint:registry.npmjs.org" {
			t.Errorf("registry.npmjs.org reported as an unlisted AI endpoint: tier=%s files=%v", p.Tier, p.Files)
		}
	}
}
