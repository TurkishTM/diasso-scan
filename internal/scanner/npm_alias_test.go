package scanner

import "testing"

// An npm alias installs a package under a different name:
// "my-openai": "npm:openai@^4.0.0". The dependency was looked up by the alias
// itself, so the provider was not reported at all.
func TestNPMDependencyAliases(t *testing.T) {
	cases := []struct {
		name     string
		manifest string
		want     map[string]string
	}{
		{
			name:     "unscoped with a version",
			manifest: `{"name":"app","dependencies":{"my-openai":"npm:openai@^4.0.0"}}`,
			want:     map[string]string{"openai": TierMentioned},
		},
		{
			name:     "scoped with a version",
			manifest: `{"name":"app","dependencies":{"my-anthropic":"npm:@anthropic-ai/sdk@^0.30.0"}}`,
			want:     map[string]string{"anthropic": TierMentioned},
		},
		{
			name:     "no version",
			manifest: `{"name":"app","dependencies":{"my-groq":"npm:@ai-sdk/groq"}}`,
			want:     map[string]string{"groq": TierMentioned},
		},
		{
			// The alias name still says who the code talks to when the package it
			// installs is a fork the table does not know.
			name:     "fork installed under a known name",
			manifest: `{"name":"app","dependencies":{"openai":"npm:@acme/openai-fork@4.1.0"}}`,
			want:     map[string]string{"openai": TierMentioned},
		},
		{
			name:     "alias of a package outside the table",
			manifest: `{"name":"app","dependencies":{"my-pad":"npm:left-pad@1.3.0"}}`,
			want:     map[string]string{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"package.json": c.manifest})
			wantTiers(t, inv, c.want)
			if len(inv.Providers) != len(c.want) {
				t.Errorf("providers = %v, want %v", providerIDs(inv), c.want)
			}
		})
	}
}

// The alias name is what the manifest declares, so that is what the finding cites.
func TestNPMDependencyAliasCitesTheAlias(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"package.json": `{"name":"app","dependencies":{"my-openai":"npm:openai@^4.0.0"}}`,
	})
	for _, f := range inv.Findings {
		if f.Kind == "dependency" && f.Match == "my-openai" {
			return
		}
	}
	t.Errorf("no dependency finding for the alias my-openai: %+v", inv.Findings)
}
