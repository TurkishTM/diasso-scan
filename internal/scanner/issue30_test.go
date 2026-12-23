package scanner

import "testing"

// #30: Ollama runs models on its own servers too (https://ollama.com/api/chat
// with an OLLAMA_API_KEY; the Python client's web_search / web_fetch always
// call ollama.com). That is a vendor that receives the prompt, not the
// self-hosted Ollama entry.
func TestIssue30OllamaCloud(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app/cloud.py": "" +
		"import os, requests\n\n" +
		"def chat(prompt):\n" +
		"    r = requests.post(\"https://ollama.com/api/chat\", headers={\"Authorization\": f\"Bearer {os.environ['OLLAMA_API_KEY']}\"},\n" +
		"                      json={\"model\": \"gpt-oss:120b\", \"messages\": [{\"role\": \"user\", \"content\": prompt}]})\n" +
		"    return r.json()\n"})
	wantTiers(t, inv, map[string]string{"ollama-cloud": TierCalled, "ollama": ""})

	inv, _ = scanTree(t, map[string]string{"app/search.py": "" +
		"import ollama\n\n" +
		"def search(q):\n" +
		"    return ollama.web_search(q)\n"})
	wantTiers(t, inv, map[string]string{"ollama-cloud": TierCalled, "ollama": TierMentioned}) // the import only

	// The self-hosted server stays self-hosted Ollama, and docs.ollama.com is not the cloud.
	inv, _ = scanTree(t, map[string]string{"app/local.py": "" +
		"import ollama\n\n" +
		"client = ollama.Client(host=\"http://localhost:11434\")\n" +
		"def chat(m):\n" +
		"    return ollama.chat(model=\"llama3.1\", messages=m)\n" +
		"DOCS = requests.get(\"https://docs.ollama.com/api\")\n"})
	wantTiers(t, inv, map[string]string{"ollama": TierCalled, "ollama-cloud": ""})
}
