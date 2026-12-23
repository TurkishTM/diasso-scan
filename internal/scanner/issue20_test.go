package scanner

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// A single-line manifest places both tracked packages in one dependency object.
// The scanner should report each package on physical line 1.
func TestIssue20CompactPackageJSON(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"package.json": `{"name":"app","version":"1.0.0","dependencies":{"openai":"^4.0.0","@ai-sdk/openai":"^3.0.1","express":"^4.21.0"}}`,
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
	var got []string
	for _, f := range inv.Findings {
		if f.Kind == "dependency" {
			got = append(got, f.Match)
			if f.Line != 1 {
				t.Errorf("%s cited at line %d, want line 1", f.Match, f.Line)
			}
		}
	}
	sort.Strings(got)
	if want := []string{"@ai-sdk/openai", "openai"}; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("dependency findings = %q, want %q", strings.Join(got, "|"), strings.Join(want, "|"))
	}
	if !strings.Contains(all, "- OpenAI (declared dependencies only") {
		t.Errorf("OpenAI missing from the report:\n%s", all)
	}
}

func TestIssue20DependencyPairsInsideStringsAreText(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
	}{
		{
			name:     "description",
			manifest: `{"description":"wraps {\"dependencies\": {\"openai\": \"^4.0.0\"}} for local models","dependencies":{"express":"^4.21.0"}}`,
		},
		{
			name:     "postinstall script",
			manifest: `{"scripts":{"postinstall":"node -e 'console.log({\"@ai-sdk/openai\":\"^3.0.1\"})'"},"dependencies":{"express":"^4.21.0"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"package.json": tc.manifest})
			if len(inv.Providers) != 0 {
				t.Errorf("providers from text inside a %s string: %v", tc.name, inv.Providers)
			}
		})
	}
}

func TestIssue20RealDependencyBesideDescriptionTextIsScanned(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"package.json": `{"description":"uses {\"openai\": \"^4\"}","dependencies":{"openai":"^4.0.0"}}`,
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
	if n := len(inv.Findings); n != 1 {
		t.Errorf("findings = %d, want the one real declaration", n)
	}
}

// The builder creates a one-line manifest longer than the limit, with the
// tracked dependency after enough ordinary packages to cross that limit.
func TestIssue20MinifiedPackageJSON(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"name":"app","dependencies":{`)
	for i := 0; i < 130; i++ {
		fmt.Fprintf(&b, `"pkg%02d":"^1.0.0",`, i)
	}
	b.WriteString(`"openai":"^4.0.0"}}`)
	if b.Len() <= 2000 {
		t.Fatalf("fixture is %d bytes, want over the 2000-byte line cap", b.Len())
	}
	inv, _ := scanTree(t, map[string]string{"package.json": b.String()})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
}

func TestIssue20CompactCRLFLineNumbers(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"package.json": "{\r\n  \"dependencies\": {\"express\": \"^4.21.0\", \"openai\": \"^4\"}\r\n}\r\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
	for _, f := range inv.Findings {
		if f.Kind == "dependency" && f.Match == "openai" {
			if f.Line != 2 {
				t.Errorf("openai cited at line %d, want line 2", f.Line)
			}
			return
		}
	}
	t.Fatal("openai dependency was not found")
}

func TestIssue20CompactLocalFolderDependency(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"package.json": `{"dependencies":{"smart-chat-model":"file:../jsbrains/smart-chat-model","openai":"^4"}}`,
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
	want := "package.json:1 smart-chat-model (../jsbrains/smart-chat-model)"
	if got := strings.Join(inv.ExternalAI, "|"); got != want {
		t.Errorf("ExternalAI = %q, want %q", got, want)
	}
}
