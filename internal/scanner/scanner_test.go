package scanner

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

// TestGolden scans each fixture repo (fake keys only, no values at all) and
// compares the three outputs byte-for-byte with testdata/golden/<fixture>/.
func TestGolden(t *testing.T) {
	t.Setenv("SOURCE_DATE_EPOCH", "0") // ai-bom.cdx.json timestamp
	for _, fx := range []string{"python-app", "ts-app", "go-app", "gateway-app"} {
		t.Run(fx, func(t *testing.T) {
			inv, err := Scan(filepath.Join("testdata", fx), nil)
			if err != nil {
				t.Fatal(err)
			}
			inv.Repo = "fixture/" + fx
			for name, fn := range map[string]func(io.Writer, *Inventory) error{
				"ai-subprocessors.json":     WriteJSON,
				"AI-SUBPROCESSORS.md":       WritePage,
				"ai-questionnaire-draft.md": WriteQuestionnaire,
				CycloneDXName:               WriteCycloneDX,
			} {
				var b bytes.Buffer
				if err := fn(&b, inv); err != nil {
					t.Fatal(err)
				}
				golden := filepath.Join("testdata", "golden", fx, name)
				if *update {
					os.MkdirAll(filepath.Dir(golden), 0o755)
					if err := os.WriteFile(golden, b.Bytes(), 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatalf("%v (run go test ./internal/scanner -update)", err)
				}
				if !bytes.Equal(b.Bytes(), want) {
					t.Errorf("%s differs from golden; rerun with -update and review the diff", golden)
				}
			}
		})
	}
}

func providerIDs(inv *Inventory) map[string]bool {
	m := map[string]bool{}
	for _, p := range inv.Providers {
		if p.Subprocessor {
			m[p.ID] = true
		}
	}
	return m
}

func tierOf(inv *Inventory, id string) string {
	for _, p := range inv.Providers {
		if p.ID == id {
			return p.Tier
		}
	}
	return ""
}

// TestFixtureFacts pins the behaviour the golden files encode, so a golden
// regenerated in a hurry cannot silently drop it.
func TestFixtureFacts(t *testing.T) {
	scan := func(fx string) *Inventory {
		inv, err := Scan(filepath.Join("testdata", fx), nil)
		if err != nil {
			t.Fatal(err)
		}
		return inv
	}
	py := scan("python-app")
	for _, id := range []string{"openai", "anthropic", "bedrock", "pinecone"} {
		if !providerIDs(py)[id] {
			t.Errorf("python-app: missing provider %s", id)
		}
	}
	// LangSmith is only in .env.example and requirements.txt: mentioned, not confirmed.
	if tierOf(py, "langsmith") != TierMentioned {
		t.Errorf("python-app: langsmith tier = %q, want mentioned", tierOf(py, "langsmith"))
	}
	if providerIDs(py)["cohere"] || providerIDs(py)["mistral"] {
		t.Error("python-app: node_modules / markdown must not be scanned")
	}
	ts := scan("ts-app")
	if !providerIDs(ts)["openrouter"] {
		t.Error("ts-app: openai SDK pointed at openrouter.ai must count as OpenRouter")
	}
	for _, f := range ts.Findings {
		if f.File == "src/router.ts" && f.Provider == "openai" {
			t.Errorf("ts-app: router.ts finding attributed to OpenAI: %+v", f)
		}
		if f.Provider == "cohere" {
			t.Error("ts-app: lockfile contents must not be scanned")
		}
	}
	gofx := scan("go-app")
	ids := providerIDs(gofx)
	if !ids["azure-openai"] || !ids["google-vertex"] || ids["ollama"] {
		t.Errorf("go-app: want azure + vertex as subprocessors and ollama not, got %v", ids)
	}
	for _, p := range gofx.Providers {
		if p.ID == "google-vertex" && strings.Join(p.Regions, ",") != "europe-west4" {
			t.Errorf("vertex region = %v", p.Regions)
		}
	}
}

// TestGateway: with Vercel AI Gateway, "vendor/model" ids and AI SDK calls
// belong to the gateway; the models' makers are not subprocessors.
func TestGateway(t *testing.T) {
	inv, err := Scan(filepath.Join("testdata", "gateway-app"), nil)
	if err != nil {
		t.Fatal(err)
	}
	ids := providerIDs(inv)
	if len(ids) != 1 || !ids["vercel-ai-gateway"] {
		t.Fatalf("subprocessors = %v, want only vercel-ai-gateway", ids)
	}
	calls := 0
	for _, f := range inv.Findings {
		if f.Kind == "call" && f.Provider == "vercel-ai-gateway" {
			calls++
		}
	}
	if calls != 2 {
		t.Errorf("gateway call sites = %d, want 2 (generateText + streamText)", calls)
	}
}

func TestDiff(t *testing.T) {
	cur, err := Scan(filepath.Join("testdata", "python-app"), nil)
	if err != nil {
		t.Fatal(err)
	}
	old := *cur
	old.Providers = nil
	for _, p := range cur.Providers {
		switch p.ID {
		case "pinecone": // not in the old inventory -> added
		case "openai":
			p.Models = []string{"gpt-3.5-turbo"}
			old.Providers = append(old.Providers, p)
		default:
			old.Providers = append(old.Providers, p)
		}
	}
	old.Providers = append(old.Providers, Provider{ID: "cohere", Name: "Cohere", Subprocessor: true})
	ch := Diff(&old, cur)
	got := map[string]string{}
	for _, c := range ch {
		got[c.Provider.ID] = c.Op + " " + strings.Join(c.Models, " ")
	}
	want := map[string]string{
		"cohere":   "removed ",
		"pinecone": "added ",
		"openai":   "models +gpt-4o-mini +gpt-4o-mini-2024-07-18 +text-embedding-3-small -gpt-3.5-turbo",
	}
	if len(got) != len(want) {
		t.Fatalf("changes = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q want %q", k, got[k], v)
		}
	}
	var b bytes.Buffer
	if err := WriteChanges(&b, &old, cur, ch); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "**Added:** Pinecone") || !strings.Contains(b.String(), "**Removed:** Cohere") {
		t.Errorf("changes page:\n%s", b.String())
	}
	if len(Diff(cur, cur)) != 0 {
		t.Error("self-diff must be empty")
	}
}

// TestKeyNeverPrinted: a hard-coded provider key is reported by type only.
// The key is assembled at runtime so no key-shaped literal is committed.
func TestKeyNeverPrinted(t *testing.T) {
	key := "sk-" + "ant-" + strings.Repeat("Ab3", 14)
	dir := t.TempDir()
	src := "import anthropic\nclient = anthropic.Anthropic(api_key=\"" + key + "\")\n"
	if err := os.WriteFile(filepath.Join(dir, "a.py"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	inv, err := Scan(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	var all bytes.Buffer
	WriteJSON(&all, inv)
	WritePage(&all, inv)
	WriteQuestionnaire(&all, inv)
	if strings.Contains(all.String(), key[8:]) {
		t.Fatal("key material leaked into the report")
	}
	if !strings.Contains(all.String(), "Anthropic API key literal") {
		t.Error("hard-coded key not reported")
	}
}

func TestIgnoreGlob(t *testing.T) {
	inv, err := Scan(filepath.Join("testdata", "python-app"), []string{"app"})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range inv.Findings {
		if strings.HasPrefix(f.File, "app/") {
			t.Fatalf("ignored dir scanned: %s", f.File)
		}
	}
}

func TestClassifyModel(t *testing.T) {
	cases := map[string]string{ // literal -> provider ("" = family only / none)
		"anthropic.claude-3-5-sonnet-20240620-v1:0": "bedrock",
		"vertex_ai/gemini-1.5-pro":                  "google-vertex",
		"openrouter/anthropic/claude-3.5-sonnet":    "openrouter",
		"accounts/fireworks/models/llama-v3-70b":    "fireworks",
		"gpt-4o":                                    "",
		"hello-world":                               "none",
		"o3":                                        "none",
	}
	for lit, want := range cases {
		f, ok := classifyModel(lit)
		switch {
		case want == "none" && ok:
			t.Errorf("%s: should not be a model", lit)
		case want != "none" && !ok:
			t.Errorf("%s: not recognized", lit)
		case ok && f.Provider != want:
			t.Errorf("%s: provider %q want %q", lit, f.Provider, want)
		}
	}
}

// TestNoAIRepo: a repo with no AI claims no API-called models, has no empty
// Evidence heading, and ScanProgress counts the files it visits.
func TestNoAIRepo(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "app.py"), []byte("print('hi')\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "README.md"), []byte("# x\n"), 0o644)
	var files atomic.Int64
	inv, err := ScanProgress(dir, nil, &files)
	if err != nil {
		t.Fatal(err)
	}
	if files.Load() != 2 {
		t.Fatalf("files visited = %d, want 2", files.Load())
	}
	var page, q bytes.Buffer
	if err := WritePage(&page, inv); err != nil {
		t.Fatal(err)
	}
	if err := WriteQuestionnaire(&q, inv); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(page.String(), "## Evidence") {
		t.Fatal("empty Evidence heading on a no-AI repo")
	}
	if strings.Contains(q.String(), "called through APIs") {
		t.Fatal("AI-03 claims API-called models on a no-AI repo")
	}
}

// A directory named build is build output only at the repository root. Deeper
// down it can be a package (internal/build), and skipping it drops real code
// from the inventory: the report then says the repo calls no vendor at all.
func TestBuildNamedPackageDirIsScanned(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("build/generated.py", "import openai\n")
	write("internal/build/handler.py", "import openai\n")
	write("dist/bundle.js", "import openai from 'openai'\n")
	write("packages/app/package.json", "{\"name\": \"app\"}\n")
	write("packages/app/dist/index.js", "import openai from 'openai'\n")

	inv, err := Scan(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range inv.Findings {
		seen[f.File] = true
	}
	if !seen["internal/build/handler.py"] {
		t.Error("internal/build/handler.py must be scanned: it is a package, not build output")
	}
	if seen["packages/app/dist/index.js"] {
		t.Error("packages/app/dist sits next to package.json: it is that package's build output and must be skipped")
	}
	if seen["build/generated.py"] || seen["dist/bundle.js"] {
		t.Errorf("root build/ and dist/ are build output and must be skipped: %v", seen)
	}
}
