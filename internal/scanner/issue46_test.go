package scanner

import "testing"

// #46 (SillyTavern 591f1eb, windmill, Stirling-PDF): the vendor's file list
// was alphabetical, so `.github/workflows/...` or `ai_evals/...` came first
// in the JSON files and in "client call in ..." lines. Product files lead.
func TestIssue46ProductFilesFirst(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		".github/workflows/sync-openrouter-providers.yml": "jobs:\n  sync:\n    steps:\n      - run: curl -sf https://openrouter.ai/api/v1/providers -o providers.json\n",
		"ai_evals/providerConfig.ts":                      "const r = await fetch('https://openrouter.ai/api/v1/chat/completions', { method: 'POST', body })\n",
		"src/endpoints/openrouter.js":                     "const r = await fetch('https://openrouter.ai/api/v1/chat/completions', { method: 'POST', headers: { Authorization: `Bearer ${process.env.OPENROUTER_API_KEY}` }, body })\n",
	})
	p := providerOf(inv, "openrouter")
	if p == nil {
		t.Fatal("no openrouter row")
	}
	if p.Tier != TierCalled || len(p.Files) != 3 || p.Files[0] != "src/endpoints/openrouter.js" {
		t.Fatalf("tier %s files %v: want called with src/endpoints/openrouter.js first", p.Tier, p.Files)
	}
}
