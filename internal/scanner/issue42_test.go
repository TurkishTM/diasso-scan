package scanner

import "testing"

// #42 (khoj-ai/khoj@df727c9): Olostep's default host in khoj is
// agent.olostep.com, which the host table did not know, so the scraper that
// posts every URL to it read as a mention from OLOSTEP_API_KEY alone.
func TestIssue42OlostepAgentHost(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/khoj/database/adapters/__init__.py": "import os\n\n" +
		"def scrapers():\n    if os.getenv(\"OLOSTEP_API_KEY\"):\n" +
		"        api_url = os.getenv(\"OLOSTEP_API_URL\", \"https://agent.olostep.com/olostep-p2p-incomingAPI\")\n" +
		"        return [WebScraper(api_key=os.getenv(\"OLOSTEP_API_KEY\"), api_url=api_url)]\n"})
	wantTiers(t, inv, map[string]string{"olostep": TierCalled})
}
