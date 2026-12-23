package scanner

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// symlinkOK makes a symlink. On Windows that needs Developer Mode or admin
// rights; without them it returns false so the caller can skip that part.
func symlinkOK(t *testing.T, oldname, newname string) bool {
	t.Helper()
	err := os.Symlink(oldname, newname)
	if err != nil && runtime.GOOS == "windows" {
		t.Logf("no symlink (needs Developer Mode or admin on Windows): %v", err)
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	return true
}

// TestHostileRepo pins every skip rule and the no-source-text guarantee. Each
// planted vendor below must NOT appear; each mutation of a skip rule makes it
// appear and fails the test.
func TestHostileRepo(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, root, "app.py", strings.Join([]string{
		"import openai",
		"client = openai.OpenAI()",
		"r = client.chat.completions.create(model=\"gpt-4o\", zero_data_retention=False)",
		"m1 = \"meta-llama/Llama-3-8b-instruct?token=SECRETVALUE_B2\"",
		"m2 = \"Qwen/Qwen2-7B&api_key=SECRETVALUE_D4\"",
		"m3 = \"huggingface/SECRETVALUE_C3x9\"",
		"prompt = f\"{cfg['SECRETVALUE_F6']} and {user.name}\"",
		"lock = \"claude-lock.json\"",
		"# os.environ[\"MISTRAL_API_KEY\"] = x  (comment, not evidence)",
		"import voyageai  # " + strings.Repeat("x", 2100), // long line: skipped
	}, "\n"))
	write(t, root, "pyproject.toml", "[project]\nkeywords = [\"cohere\"]\ndependencies = [\n  \"openai>=1\",\n]\n") // keywords are not deps
	write(t, root, ".env", "COHERE_API_KEY=\n")                                                                     // real .env: skipped
	write(t, root, "tests/helpers.py", "import groq\n")                                                             // test dir: skipped
	write(t, root, "pkg/x_test.go", "package x\nimport \"github.com/replicate/replicate-go\"\n")                    // test file: skipped
	write(t, outside, "evil.py", "import together\n")
	write(t, outside, "evil_dir/e.py", "import fireworks\n")
	if symlinkOK(t, filepath.Join(outside, "evil.py"), filepath.Join(root, "linked.py")) {
		symlinkOK(t, filepath.Join(outside, "evil_dir"), filepath.Join(root, "linked_dir"))
	}
	// Two other vendors in one file: the anthropic import must stay Anthropic.
	write(t, root, "multi.py", "import anthropic\nb = anthropic.AnthropicBedrock()\nv = anthropic.AnthropicVertex()\n")
	if runtime.GOOS != "windows" { // NTFS refuses newlines in names
		write(t, root, "evil`\n# Injected heading\n.py", "import anthropic\n")
	}

	inv, err := Scan(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := providerIDs(inv)
	for _, bad := range []string{"mistral", "voyage", "cohere", "groq", "replicate", "together", "fireworks", "huggingface"} {
		if ids[bad] {
			t.Errorf("%s detected: a skip rule is broken", bad)
		}
	}
	// anthropic is only imported (multi.py's clients are Bedrock and Vertex).
	if !ids["openai"] || ids["anthropic"] || tierOf(inv, "anthropic") != TierMentioned {
		t.Fatalf("want openai confirmed and anthropic mentioned, got %v", ids)
	}
	kept := false
	for _, f := range inv.Findings {
		kept = kept || (f.File == "multi.py" && f.Kind == "import" && f.Provider == "anthropic")
	}
	if !kept {
		t.Error("multi.py: anthropic import re-attributed despite two other vendors")
	}
	for _, p := range inv.Providers {
		if contains(p.Flags, "zdr-requested") {
			t.Errorf("%s: zero_data_retention=False reported as ZDR requested", p.ID)
		}
		for _, m := range p.Models {
			if m == "claude-lock.json" {
				t.Error("file name reported as a model")
			}
		}
	}
	var all bytes.Buffer
	WriteJSON(&all, inv)
	WritePage(&all, inv)
	WriteQuestionnaire(&all, inv)
	out := all.String()
	for _, leak := range []string{"SECRETVALUE", "?token=", "&api_key=", "\n# Injected heading"} {
		if strings.Contains(out, leak) {
			t.Errorf("output contains %q", leak)
		}
	}
}

// TestZDRValue: only a true value counts as a ZDR request.
func TestZDRValue(t *testing.T) {
	for line, want := range map[string]bool{
		`zero_data_retention=True`:     true,
		`zeroDataRetention: true`:      true,
		`provider: { zdr: true }`:      true,
		`data_collection: "deny"`:      true,
		`zero_data_retention=False`:    false,
		`"zeroDataRetention": false`:   false,
		`zero_data_retention = 0`:      false,
		`# TODO zeroDataRetention`:     false,
		`zero_data_retention: "false"`: false,
	} {
		if got := zdrRe.MatchString(line); got != want {
			t.Errorf("%q: got %v want %v", line, got, want)
		}
	}
}

// TestSymlinkOutput: report writes never follow a symlink.
func TestSymlinkOutput(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	victim := filepath.Join(outside, "victim.txt")
	os.WriteFile(victim, []byte("keep"), 0o644)
	inv := &Inventory{Schema: Schema}

	// Symlinked output directory inside the repo.
	if !symlinkOK(t, outside, filepath.Join(root, "ai-inventory")) {
		t.Skip("symlinks not allowed for this user")
	}
	if err := WriteAll(root, filepath.Join(root, "ai-inventory"), inv); err == nil {
		t.Fatal("wrote through a symlinked output dir")
	}
	// Symlinked report file in a real output dir.
	dir := filepath.Join(root, "out")
	os.MkdirAll(dir, 0o755)
	symlinkOK(t, victim, filepath.Join(dir, "AI-SUBPROCESSORS.md"))
	if err := WriteAll(root, dir, inv); err == nil {
		t.Fatal("wrote through a symlinked report file")
	}
	if b, _ := os.ReadFile(victim); string(b) != "keep" {
		t.Fatal("victim file overwritten")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 1 {
		t.Fatalf("files written outside the repo: %d", len(entries))
	}
}
