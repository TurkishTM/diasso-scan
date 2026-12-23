package scanner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestExamplesCurrent: the example reports in examples/ come from the current
// rules, and in the release workflow from the version being tagged. Regenerate
// them with scripts/regen_examples.sh vX.Y.Z before every release (outside
// feedback 12-22: the examples were from v0.1.0 and said so nowhere).
func TestExamplesCurrent(t *testing.T) {
	if os.Getenv("DIASSO_REGEN_EXAMPLES") != "" {
		t.Skip("scripts/regen_examples.sh is rewriting them")
	}
	var dirs []string
	for _, root := range []string{"../../examples", "../../public/diasso-scan/examples"} { // public repo, private repo
		if m, _ := filepath.Glob(filepath.Join(root, "*", "ai-subprocessors.json")); len(m) > 0 {
			dirs = m
			break
		}
	}
	if len(dirs) == 0 {
		t.Skip("no examples/ next to this package")
	}
	tag := os.Getenv("GITHUB_REF_NAME") // set on the tag push that runs release.yml
	if os.Getenv("GITHUB_REF_TYPE") != "tag" {
		tag = ""
	}
	for _, p := range dirs {
		raw, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var inv Inventory
		if err := json.Unmarshal(raw, &inv); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if inv.RulesVersion != RulesVersion || inv.ToolVersion == "" || tag != "" && inv.ToolVersion != tag {
			t.Errorf("%s: tool %q rules %d; want rules %d%s: run scripts/regen_examples.sh", p, inv.ToolVersion, inv.RulesVersion, RulesVersion, map[bool]string{true: " and tool " + tag}[tag != ""])
		}
		for _, md := range []string{"AI-SUBPROCESSORS.md", "ai-questionnaire-draft.md"} {
			b, err := os.ReadFile(filepath.Join(filepath.Dir(p), md))
			if err != nil {
				t.Fatal(err)
			}
			if want := inv.ToolVersion + " (rules version " + strconv.Itoa(RulesVersion) + ")"; !strings.Contains(string(b), want) {
				t.Errorf("%s/%s: header lacks %q", filepath.Dir(p), md, want)
			}
		}
	}
}
