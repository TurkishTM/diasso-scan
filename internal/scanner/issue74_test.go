package scanner

import "testing"

// Issue #74 (TurkishTM): Chroma matched only CHROMA_API_KEY and its cloud
// host, so a project on the Python, JS or Go client got no row at all.
func TestIssue74ChromaClients(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"python": {
			"requirements.txt": "chromadb==1.0.12\nlangchain-chroma==0.2.0\n",
			"app.py":           "import chromadb\nfrom langchain_chroma import Chroma\n\nclient = chromadb.PersistentClient(path=\"./db\")\n",
		},
		"npm": {"package.json": `{"dependencies": {"chromadb": "^1.9.0"}}`},
		"go":  {"go.mod": "module x\n\ngo 1.24\n\nrequire github.com/amikos-tech/chroma-go v0.2.0\n"},
	} {
		inv, _ := scanTree(t, files)
		found := false
		for _, r := range inv.Providers {
			if r.ID == "chroma-cloud" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no chroma-cloud row", name)
		}
	}
}
