package scanner

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"
	"testing"
)

// TestReadmeVendorTable keeps the docs/vendors.md table equal to
// the rule table. To refresh it after adding a vendor:
//
//	SCANNER_UPDATE_README=1 go test ./internal/scanner -run TestReadmeVendorTable
func TestReadmeVendorTable(t *testing.T) {
	const start, end = "<!-- vendors:start -->\n", "<!-- vendors:end -->"
	path := "../../public/diasso-scan/docs/vendors.md" // private tree
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		path = "../../docs/vendors.md" // public repo
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	readme := string(raw)
	i, j := strings.Index(readme, start), strings.Index(readme, end)
	if i < 0 || j < i {
		t.Fatalf("%s: no %q ... %q block", path, start, end)
	}
	want := vendorTable()
	if got := readme[i+len(start) : j]; got != want {
		if os.Getenv("SCANNER_UPDATE_README") != "" {
			if err := os.WriteFile(path, []byte(readme[:i+len(start)]+want+readme[j:]), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		t.Fatalf("%s vendor table is out of date with rules.go; run\n  SCANNER_UPDATE_README=1 go test ./internal/scanner -run TestReadmeVendorTable\nwant:\n%s", path, want)
	}
}

// vendorTable renders one row per provider kind, names sorted.
func vendorTable() string {
	kinds := []struct{ kind, label string }{
		{"llm", "Model, speech and document APIs"},
		{"web", "Web search and scraping APIs"},
		{"sandbox", "Agent sandboxes and hosting"},
		{"vector-db", "Vector stores"},
		{"observability", "Tracing and LLM observability"},
		{"framework", "Libraries (listed, not subprocessors)"},
		{"self-hosted", "Self-hosted runtimes (listed, not subprocessors)"},
	}
	names := map[string][]string{}
	for _, p := range providers {
		names[p.Kind] = append(names[p.Kind], p.Name)
	}
	var b strings.Builder
	b.WriteString("| Category | Count | Vendors |\n|---|--:|---|\n")
	for _, k := range kinds {
		n := names[k.kind]
		sort.Slice(n, func(a, c int) bool { return strings.ToLower(n[a]) < strings.ToLower(n[c]) })
		fmt.Fprintf(&b, "| %s | %d | %s |\n", k.label, len(n), strings.Join(n, ", "))
		delete(names, k.kind)
	}
	for k := range names { // a new Kind needs a row above
		fmt.Fprintf(&b, "| UNKNOWN KIND %q | | |\n", k)
	}
	return b.String()
}
