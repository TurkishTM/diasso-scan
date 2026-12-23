package scanner

import "testing"

// Issue #25: a requirements/ folder and pip-tools .in files are pip
// requirements too; a plain .txt elsewhere is not.
func TestRequirementsLayouts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"requirements/base.txt": "django==5.0\nopenai==1.40.0\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})

	inv, _ = scanTree(t, map[string]string{
		"backend/requirements/default.txt": "cohere==7.0.5\n",
		"requirements/requirements.in":     "voyageai==0.2.3\n",
		"requirements.in":                  "anthropic\n",
	})
	wantTiers(t, inv, map[string]string{
		"cohere": TierMentioned, "voyage": TierMentioned, "anthropic": TierMentioned,
	})

	inv, _ = scanTree(t, map[string]string{
		"notes/base.txt":               "openai==1.40.0\n",
		"requirements/constraints.txt": "anthropic==0.1\n",
		"constraints.txt":              "cohere==7.0.5\n",
	})
	if len(inv.Findings) != 0 {
		t.Errorf("notes/ and constraints files gave findings: %+v", inv.Findings)
	}
}
