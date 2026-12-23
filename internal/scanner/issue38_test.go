package scanner

import "testing"

// #38 (mealie 210623e): 43 translation files hold the help text
// "localhost:11434"; each was a vendor-call and Ollama was "called in code".
// Locale / i18n files are text: at most a mention.
func TestIssue38TranslationStrings(t *testing.T) {
	files := map[string]string{}
	for _, f := range []string{"frontend/app/lang/messages/en-US.json", "frontend/app/lang/messages/de-DE.json", "web/locales/fr.json", "src/i18n/es.ts"} {
		files[f] = "{\n  \"ollama-help\": \"Ollama runs at http://localhost:11434 by default\",\n  \"other\": \"Use ChatOllama(...) to chat\"\n}\n"
	}
	inv, _ := scanTree(t, files)
	notCalled(t, inv, "ollama")

	// The same address in product code is still the self-hosted runtime.
	inv, _ = scanTree(t, map[string]string{"app/llm.py": "import requests\n" +
		"r = requests.post(\"http://localhost:11434/api/chat\", json={\"model\": \"llama3\", \"messages\": m})\n"})
	wantTiers(t, inv, map[string]string{"ollama": TierCalled})
}
