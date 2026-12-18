package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestAIInventoryCLI: writes the three reports, then --diff against a previous
// inventory that lacked a provider trips --fail-on-added.
func TestAIInventoryCLI(t *testing.T) {
	fx := filepath.Join("internal", "aiinv", "testdata", "python-app")
	out := t.TempDir()
	var stdout bytes.Buffer
	if err := runAIInventory([]string{fx, "--out", out, "--commit", "abc123"}, &stdout); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"ai-subprocessors.json", "AI-SUBPROCESSORS.md", "ai-questionnaire-draft.md"} {
		if _, err := os.Stat(filepath.Join(out, n)); err != nil {
			t.Fatal(err)
		}
	}
	// Previous inventory without Pinecone.
	raw, _ := os.ReadFile(filepath.Join(out, "ai-subprocessors.json"))
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	var kept []any
	for _, p := range m["providers"].([]any) {
		if p.(map[string]any)["id"] != "pinecone" {
			kept = append(kept, p)
		}
	}
	m["providers"] = kept
	prev := filepath.Join(t.TempDir(), "prev.json")
	b, _ := json.Marshal(m)
	os.WriteFile(prev, b, 0o644)

	err := runAIInventory([]string{"--out", out, "--diff", prev, "--fail-on-added", fx}, &stdout)
	if !errors.Is(err, errNewSubprocessor) {
		t.Fatalf("want errNewSubprocessor, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "ai-subprocessors-changes.md")); err != nil {
		t.Fatal(err)
	}
	// Same inventory: no change, no error.
	if err := runAIInventory([]string{"--out", t.TempDir(), "--diff", filepath.Join(out, "ai-subprocessors.json"), "--fail-on-added", fx}, &stdout); err != nil {
		t.Fatal(err)
	}
}

// TestAIInventoryOutDirExcluded: a previous report directory inside the repo
// is never scanned, and a symlinked --out is refused.
func TestAIInventoryOutDirExcluded(t *testing.T) {
	repo := t.TempDir()
	os.WriteFile(filepath.Join(repo, "app.py"), []byte("import openai\nopenai.OpenAI()\n"), 0o644)
	os.MkdirAll(filepath.Join(repo, "reports"), 0o755)
	os.WriteFile(filepath.Join(repo, "reports", "old.py"), []byte("import xai_sdk\n"), 0o644)
	var stdout bytes.Buffer
	if err := runAIInventory([]string{repo, "--out", filepath.Join(repo, "reports")}, &stdout); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stdout.Bytes(), []byte("xAI")) {
		t.Fatalf("output dir was scanned:\n%s", stdout.String())
	}
	if !bytes.Contains(stdout.Bytes(), []byte("OpenAI")) {
		t.Fatalf("missing OpenAI:\n%s", stdout.String())
	}

	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(repo, "linked")); err != nil {
		t.Fatal(err)
	}
	err := runAIInventory([]string{repo, "--out", filepath.Join(repo, "linked", "sub")}, &stdout)
	if err == nil {
		t.Fatal("wrote through a symlinked output path")
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatal("files written outside the repo")
	}
}
