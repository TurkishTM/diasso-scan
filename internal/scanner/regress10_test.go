package scanner

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf16"
)

// Regression fixtures from the Mac QA of 2026-12-19 (docs/QA-1219-scanner.md:
// H1, M1-M6, L3, L4, L10, L11) and bench run 4 (team/bench/BUGS.md S1).
// Made-up code only.

// nb wraps Python lines as one notebook code cell, plus optional output data.
func nb(output string, src ...string) string {
	var q []string
	for _, s := range src {
		b, _ := json.Marshal(s + "\n")
		q = append(q, "    "+string(b))
	}
	out := ""
	if output != "" {
		out = ",\n   \"outputs\": [\n    {\n     \"data\": {\n      \"image/png\": \"" + output + "\"\n     }\n    }\n   ]"
	}
	return "{\n \"cells\": [\n  {\n   \"cell_type\": \"code\",\n   \"source\": [\n" + strings.Join(q, ",\n") + "\n   ]" + out + "\n  }\n ]\n}\n"
}

// H1: the closing quotes of an assigned multi-line string (a prompt template)
// on a line of their own do not open a docstring. Code after it is read, and a
// later docstring's example is still not a call.
func TestQA1219H1TripleQuotes(t *testing.T) {
	fn := "PROMPT = \"\"\"\nAnswer briefly.\n\"\"\"\nfrom langchain_cohere import CohereEmbeddings\nemb = CohereEmbeddings()\n"
	fp := "PROMPT = \"\"\"\nAnswer briefly.\n\"\"\"\ndef f():\n    \"\"\"\n    Example: client = anthropic.Anthropic()\n    \"\"\"\n"
	prefixed := "T = rb'''\nx \"\"\" y\n'''\nS = f\"\"\"{T}\n\"\"\"\nimport cohere\nc = cohere.Client()\n"
	inline := "x = 1  # \"\"\" in a comment\ns = \"a \\\"\\\"\\\" b\"\ndef g():\n    '''\n    anthropic.Anthropic()\n    '''\n    return cohere.ClientV2()\nimport cohere\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  map[string]string
	}{
		"fn":       {map[string]string{"app/rag.py": fn}, map[string]string{"cohere": TierCalled}},
		"fp":       {map[string]string{"app/rag.py": fp}, map[string]string{"anthropic": ""}},
		"prefixed": {map[string]string{"app/rag.py": prefixed}, map[string]string{"cohere": TierCalled}},
		"inline":   {map[string]string{"app/rag.py": inline}, map[string]string{"cohere": TierCalled, "anthropic": ""}},
		"notebook": {map[string]string{"rag.ipynb": nb("", strings.Split(strings.TrimSuffix(fn, "\n"), "\n")...)}, map[string]string{"cohere": TierCalled}},
	} {
		t.Run(name, func(t *testing.T) {
			inv, _ := scanTree(t, c.files)
			wantTiers(t, inv, c.want)
		})
	}
}

// M1: the size cap applies to a notebook's code, not to its saved outputs.
func TestQA1219M1NotebookOutputs(t *testing.T) {
	big := strings.Repeat("iVBORw0KGgo", 600<<10/11)
	inv, _ := scanTree(t, map[string]string{"plot.ipynb": nb(big, "import openai", "c = openai.OpenAI()")})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
	if len(inv.Truncated) != 0 {
		t.Errorf("truncated = %v, want none", inv.Truncated)
	}
	// More than 512 KB of code is still skipped and listed.
	var code []string
	for i := 0; i < 600<<10/40; i++ {
		code = append(code, "x = 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'")
	}
	inv, _ = scanTree(t, map[string]string{"huge.ipynb": nb("", append(code, "import openai", "openai.OpenAI()")...)})
	if len(inv.Truncated) != 1 || !strings.Contains(inv.Truncated[0], "huge.ipynb") {
		t.Errorf("truncated = %v, want huge.ipynb", inv.Truncated)
	}
}

// M2: a NUL byte does not hide a source file silently; UTF-16 sources are read.
func TestQA1219M2BinaryAndUTF16(t *testing.T) {
	u := utf16.Encode([]rune("import openai\nc = openai.OpenAI()\n"))
	le := []byte{0xFF, 0xFE}
	for _, r := range u {
		le = append(le, byte(r), byte(r>>8))
	}
	inv, all := scanTree(t, map[string]string{
		"app/a.py":   "import anthropic\nanthropic.Anthropic()\n# \x00\n",
		"app/w.py":   string(le),
		"logo.png":   "\x89PNG\x00\x00",
		"app/ok.txt": "x",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
	if inv.SkippedBinary != 1 {
		t.Errorf("SkippedBinary = %d, want 1 (app/a.py; a .png is skipped by type)", inv.SkippedBinary)
	}
	if !contains(inv.Truncated, "app/a.py: skipped, binary content") {
		t.Errorf("truncated = %v, want app/a.py listed", inv.Truncated)
	}
	if !strings.Contains(all, `"files_skipped_binary": 1`) || !strings.Contains(all, "1 skipped as binary") {
		t.Error("reports do not count the binary-looking source file")
	}
}

// M3: unreadable files and directories are counted and listed.
func TestQA1219M3Unreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	if runtime.GOOS == "windows" {
		t.Skip("chmod 0 only sets the read-only attribute on Windows; files stay readable")
	}
	root := t.TempDir()
	write(t, root, "app/a.py", "import openai\nopenai.OpenAI()\n")
	write(t, root, "app/b.py", "import anthropic\n")
	write(t, root, "lib/c.py", "import cohere\n")
	for _, p := range []string{"app/b.py", "lib"} {
		os.Chmod(filepath.Join(root, p), 0)
	}
	t.Cleanup(func() { os.Chmod(filepath.Join(root, "lib"), 0o755) })
	inv, err := Scan(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if inv.Unreadable != 2 || !contains(inv.Truncated, "app/b.py: unreadable (permission denied)") || !contains(inv.Truncated, "lib: unreadable (permission denied)") {
		t.Errorf("Unreadable = %d, truncated = %v", inv.Unreadable, inv.Truncated)
	}
	var w bytes.Buffer
	WritePage(&w, inv)
	if !strings.Contains(w.String(), "2 unreadable") || !strings.Contains(w.String(), "`lib`") {
		t.Errorf("header does not list unreadable paths:\n%s", w.String())
	}
}

// M4 + L10: Azure OpenAI through its v1 base URL; Ollama through an env base URL.
func TestQA1219M4AzureV1(t *testing.T) {
	for name, src := range map[string]string{
		"suffix": "import os, openai\nep = os.environ[\"AZURE_OPENAI_ENDPOINT\"]\nc = openai.AsyncOpenAI(base_url=f\"{ep.rstrip('/')}/openai/v1/\", api_key=os.environ[\"KEY\"])\n",
		"envvar": "import os\nfrom openai import OpenAI\nc = OpenAI(base_url=os.environ[\"AZURE_OPENAI_V1_URL\"])\n",
		"js":     "import OpenAI from 'openai';\nconst c = new OpenAI({ baseURL: `${process.env.AZURE_ENDPOINT}/openai/v1`, apiKey: k });\n",
	} {
		ext := ".py"
		if name == "js" {
			ext = ".ts"
		}
		inv, _ := scanTree(t, map[string]string{"app/clients" + ext: src})
		wantTiers(t, inv, map[string]string{"azure-openai": TierCalled, configEndpoint: ""})
	}
	inv, _ := scanTree(t, map[string]string{"app/local.py": "import os, openai\nc = openai.AsyncOpenAI(base_url=os.getenv(\"OLLAMA_ENDPOINT\"), api_key=\"x\")\n"})
	if tierOf(inv, "ollama") == "" || tierOf(inv, configEndpoint) != "" {
		t.Errorf("OLLAMA_ base URL: ollama %q, configured endpoint %q", tierOf(inv, "ollama"), tierOf(inv, configEndpoint))
	}
}

// M5: Maven and Gradle files declare AI SDKs; a Spring AI starter plus its
// api-key property is an auto-configured client.
func TestQA1219M5JVMDependencies(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"pom.xml": "<project>\n  <artifactId>petclinic</artifactId>\n  <dependencies>\n" +
			"    <dependency><groupId>org.springframework.ai</groupId><artifactId>spring-ai-starter-model-openai</artifactId></dependency>\n" +
			"    <dependency>\n      <groupId>org.springframework.ai</groupId>\n      <artifactId>spring-ai-starter-model-azure-openai</artifactId>\n    </dependency>\n" +
			"    <!-- <artifactId>spring-ai-starter-model-mistral-ai</artifactId> -->\n  </dependencies>\n</project>\n",
		"src/main/resources/application.properties": "spring.ai.openai.api-key=${OPENAI_API_KEY:demo}\nspring.ai.azure.openai.api-key=${AZURE_OPENAI_KEY}\n",
		"svc/build.gradle.kts":                      "dependencies {\n    implementation(\"dev.langchain4j:langchain4j-anthropic:1.0.0\")\n    // implementation(\"dev.langchain4j:langchain4j-cohere:1.0.0\")\n}\n",
		"jobs/build.gradle":                         "dependencies {\n  implementation 'com.openai:openai-java:2.0.0'\n  implementation \"software.amazon.awssdk:bedrockruntime:2.30.0\"\n  implementation 'com.google.genai:google-genai:1.0.0'\n}\n",
	})
	wantTiers(t, inv, map[string]string{
		"openai": TierCalled, "azure-openai": TierCalled,
		"anthropic": TierMentioned, "bedrock": TierMentioned, "google-gemini": TierMentioned,
		"mistral": "", "cohere": "",
	})
	deps := 0
	for _, f := range inv.Findings {
		if f.Kind == "dependency" {
			deps++
		}
	}
	if deps != 6 { // 2 pom, 1 kts, 3 gradle; the commented-out ones do not count
		t.Errorf("dependency findings = %d, want 6", deps)
	}
	// A starter alone stays Mentioned.
	inv, _ = scanTree(t, map[string]string{"pom.xml": "<artifactId>spring-ai-starter-model-anthropic</artifactId>\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierMentioned})
	// With the key in nested YAML it is a client.
	inv, _ = scanTree(t, map[string]string{"pom.xml": "<artifactId>spring-ai-starter-model-anthropic</artifactId>\n",
		"src/main/resources/application.yml": "server:\n  port: 8080\nspring:\n  ai:\n    anthropic:\n      api-key: ${ANTHROPIC_API_KEY}\n"})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})
}

// M6: the JSON records the scanner and rules versions, and a vendor that only
// appears because a rule changed is not a new subprocessor in --diff.
func TestQA1219M6RulesVersion(t *testing.T) {
	inv, all := scanTree(t, map[string]string{"app/c.py": "from openai import OpenAI\nc = OpenAI(base_url=\"https://au.api.openai.com/v1\")\n"})
	if inv.RulesVersion != RulesVersion || !strings.Contains(all, `"rules_version": `) {
		t.Fatalf("rules_version not recorded (%d)", inv.RulesVersion)
	}
	// The older rules saw the same evidence under an unlisted endpoint.
	old := &Inventory{Schema: Schema, RulesVersion: RulesVersion - 1, Providers: []Provider{{ID: "endpoint:au.api.openai.com", Name: "au.api.openai.com", Tier: TierUnlisted}}}
	for _, f := range inv.Findings {
		f.Provider = "endpoint:au.api.openai.com"
		old.Findings = append(old.Findings, f)
	}
	ch := Diff(old, inv)
	var added *Change
	for i := range ch {
		if ch[i].Provider.ID == "openai" {
			added = &ch[i]
		}
	}
	if added == nil || !added.Reclassified || added.OpText() != "added (scanner update)" {
		t.Fatalf("changes = %+v, want openai reclassified", ch)
	}
	var w bytes.Buffer
	WriteChanges(&w, old, inv, ch)
	if !strings.Contains(w.String(), "rules version") || !strings.Contains(w.String(), "Reclassified by a scanner update") {
		t.Errorf("changes file has no version note:\n%s", w.String())
	}
	// Same rules version, or evidence the baseline never had: a real addition.
	old.RulesVersion = RulesVersion
	if ch := Diff(old, inv); len(ch) == 0 || ch[0].Reclassified {
		t.Errorf("same rules version: %+v", ch)
	}
	old.RulesVersion = RulesVersion - 1
	old.Findings = nil
	for _, c := range Diff(old, inv) {
		if c.Reclassified {
			t.Errorf("new evidence marked reclassified: %+v", c)
		}
	}
}

// S1: an SDK loaded with a dynamic import and built from the module object.
func TestQA1219S1LazySDK(t *testing.T) {
	src := "export class M {\n  client: any;\n  async init() {\n" +
		"    const sdk = await loadPeer(\"@mistralai/mistralai\", \"Mistral\", () => import(\"@mistralai/mistralai\"));\n" +
		"    this.client = new sdk.Mistral({ apiKey: process.env.KEY });\n  }\n" +
		"  async run(m) { return this.client.chat.complete({ model: \"mistral-small-latest\", messages: m }); }\n}\n"
	plain := "export async function mk() {\n  const { Groq } = await import('groq-sdk');\n  return new Groq();\n}\n"
	inv, _ := scanTree(t, map[string]string{"src/llms/mistral.ts": src, "src/llms/groq.ts": plain})
	wantTiers(t, inv, map[string]string{"mistral": TierCalled, "groq": TierCalled})
}

// L11: a Go module cache inside the tree is not product code.
func TestQA1219L11GoModCache(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"go/pkg/mod/github.com/x/y@v1.0.0/a.go": "package y\nimport \"github.com/anthropics/anthropic-sdk-go\"\nvar c = anthropic.NewClient()\n",
		"go/pkg/mod/cache/download/list":        "",
		"main.go":                               "package main\nfunc main() {}\n",
		// A package that happens to live at pkg/mod is product code.
		"pkg/mod/llm.go": "package mod\nimport \"github.com/openai/openai-go\"\nvar c = openai.NewClient()\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": "", "openai": TierCalled})
}

// L3: reports are written through a temp file and renamed; nothing is left
// behind, and a symlink at a report path is still refused.
func TestQA1219L3AtomicWrite(t *testing.T) {
	dir := t.TempDir()
	inv := &Inventory{Schema: Schema, Providers: []Provider{}}
	if err := WriteAll("", dir, inv); err != nil {
		t.Fatal(err)
	}
	if err := WriteAll("", dir, inv); err != nil { // over existing files
		t.Fatal(err)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 3 {
		var n []string
		for _, e := range ents {
			n = append(n, e.Name())
		}
		t.Errorf("files = %v, want the 3 reports only", n)
	}
	os.Remove(filepath.Join(dir, "AI-SUBPROCESSORS.md"))
	if !symlinkOK(t, filepath.Join(dir, "elsewhere"), filepath.Join(dir, "AI-SUBPROCESSORS.md")) {
		return
	}
	if err := WriteAll("", dir, inv); err == nil {
		t.Error("wrote through a symlink")
	}
}

// L4: the Action's step summary keeps the CLI's lines (a text fence), and each
// added vendor gets an ::error:: annotation.
func TestQA1219L4ActionSummary(t *testing.T) {
	summary := filepath.Join(t.TempDir(), "summary")
	out, _, err := runActionStep(t, map[string]string{"GITHUB_STEP_SUMMARY": summary,
		"diasso": "#!/bin/sh\necho 'Anthropic   2 refs  -'\necho 'added: Anthropic claude-sonnet-4-5'\necho 'added (scanner update): OpenAI '\nexit 3\n"})
	if err == nil || !strings.Contains(out, "::error::New AI subprocessor: Anthropic claude-sonnet-4-5") || strings.Contains(out, "::error::New AI subprocessor: OpenAI") {
		t.Errorf("err=%v out=%q", err, out)
	}
	s, _ := os.ReadFile(summary)
	if !strings.HasPrefix(string(s), "```text\n") || !strings.HasSuffix(string(s), "```\n") || !strings.Contains(string(s), "added: Anthropic") {
		t.Errorf("summary = %q", s)
	}
}

// Demo repo gaps (diasso-dev/notes-ai-demo at ad7edaa), made-up fixtures.
func TestDemoGaps(t *testing.T) {
	files := map[string]string{
		// (1) a model id after a known prefix, with a word the table does not list.
		"lib/ai/client.ts": "import OpenAI from \"openai\";\n" +
			"export const CHAT_MODEL = process.env.CHAT_MODEL ?? \"gpt-6-luna\";\n" +
			"export async function clientFor(id: string): Promise<OpenAI> {\n" +
			"  const own = await keyFor(id);\n  return new OpenAI({ apiKey: own ?? process.env.OPENAI_API_KEY });\n}\n",
		// (2) the client is built in another file and imported.
		"app/api/ask/route.ts": "import { CHAT_MODEL, clientFor } from \"@/lib/ai/client\";\n" +
			"export async function POST(req) {\n  const { workspaceId, question } = await req.json();\n" +
			"  const client = await clientFor(workspaceId);\n" +
			"  const r = await client.responses.create({\n    model: CHAT_MODEL,\n    input: question,\n    store: false,\n  });\n  return r.output_text;\n}\n",
		// (3) a pgvector similarity query filtered by workspace, and one that is not.
		"lib/search.ts": "import { db } from \"./db\";\nexport async function search(workspaceId, vector) {\n" +
			"  const { rows } = await db.query(\n    `SELECT c.chunk FROM note_chunks c\n     WHERE c.workspace_id = $1 ORDER BY c.embedding <=> $2::vector LIMIT 5`,\n    [workspaceId, vector],\n  );\n" +
			"  const all = await db.query(\"SELECT chunk FROM note_chunks ORDER BY embedding <-> $1 LIMIT 5\", [vector]);\n  return [rows, all];\n}\n",
		// (4) a provider key column in plain SQL DDL; the extension makes pgvector known.
		"db/schema.sql": "CREATE EXTENSION IF NOT EXISTS vector;\nCREATE TABLE workspaces (\n  id uuid PRIMARY KEY,\n" +
			"  -- workspace-owned key, encrypted\n  workspace_openai_api_key bytea,\n  name text NOT NULL\n);\n",
	}
	inv, all := scanTree(t, files)
	if !contains(modelsOf(inv, "openai"), "gpt-6-luna") {
		t.Errorf("(1) openai models = %v, want gpt-6-luna", modelsOf(inv, "openai"))
	}
	var call, scoped, unscoped bool
	for _, f := range inv.Findings {
		switch {
		case f.File == "app/api/ask/route.ts" && f.Kind == "call" && f.Provider == "openai":
			call = contains(f.Flags, "store:false")
		case f.File == "lib/search.ts" && f.Kind == "call" && f.Purpose == "retrieval" && f.Provider == "pgvector":
			if contains(f.Flags, "tenant-scoped") {
				scoped = true
			} else {
				unscoped = true
			}
		}
	}
	if !call {
		t.Error("(2) the responses.create call with store: false is not credited to OpenAI")
	}
	if !scoped || !unscoped {
		t.Errorf("(3) pgvector retrieval: scoped %v, unscoped %v; want both", scoped, unscoped)
	}
	if !strings.Contains(all, "2 retrieval calls found; 1 pass no tenant") {
		t.Error("(3) AI-17 does not count the pgvector searches")
	}
	if !strings.Contains(draftRow(all, "AI-32"), "workspace_openai_api_key") {
		t.Errorf("(4) AI-32 does not list the SQL key column:\n%s", draftRow(all, "AI-32"))
	}
	// The unknown word is one plain word: a secret-looking tail is still not a model id.
	inv, _ = scanTree(t, map[string]string{"a.py": "import openai\nopenai.OpenAI()\nM = \"gpt-4o-hunter2-db-password\"\n"})
	if len(modelsOf(inv, "openai")) != 0 {
		t.Errorf("models = %v", modelsOf(inv, "openai"))
	}
}

// Lead-repo gaps (docs/QA-1219-leads-scanner.md, trigger.dev at 33ff850),
// made-up fixtures.
func TestLeadsF1SampleWebhookBodies(t *testing.T) {
	sample := "export const samples = [\n  {\n    provider: \"langfuse\",\n    body: {\n      event: {\n" +
		"        url: \"https://cloud.langfuse.com/project/p1/evals/e1\",\n      },\n    },\n  },\n];\n"
	inv, _ := scanTree(t, map[string]string{
		"internal-packages/webhook-sources/src/handAuthored/langfuse.ts": sample,
		"packages/hooks/src/samples.ts":                                  sample,
		"app/ai.ts":                                                      "import OpenAI from \"openai\";\nconst c = new OpenAI();\n",
	})
	wantTiers(t, inv, map[string]string{"langfuse": TierMentioned, "openai": TierCalled})
}

func TestLeadsF2BedrockSignedFetch(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/services/aiGateway/bedrock.server.ts": "import { AwsClient } from \"aws4fetch\";\nconst region = env.AI_GATEWAY_BEDROCK_REGION;\n" +
			"export async function invokeBedrock(body) {\n  const signer = new AwsClient({ region, service: \"bedrock\" });\n" +
			"  const request = await signer.sign(\n    `https://bedrock-runtime.${region}.amazonaws.com/openai/v1/chat/completions`,\n" +
			"    { method: \"POST\", body: JSON.stringify(body) }\n  );\n  return fetch(request);\n}\n",
		"app/services/aiGateway/models.ts": "export const models = new Map([\n  [\"trigger/glm-4.7-flash\", { bedrockId: \"zai.glm-4.7-flash\", maxOutputTokens: 16_384 }],\n]);\n",
		"app/env.server.ts":                "const Env = z.object({\n  AI_GATEWAY_BEDROCK_REGION: z.string().default(\"us-east-1\"),\n});\n",
	})
	wantTiers(t, inv, map[string]string{"bedrock": TierCalled})
	if !contains(modelsOf(inv, "bedrock"), "zai.glm-4.7-flash") {
		t.Errorf("bedrock models = %v", modelsOf(inv, "bedrock"))
	}
	var regions []string
	for _, p := range inv.Providers {
		if p.ID == "bedrock" {
			regions = p.Regions
		}
	}
	if !contains(regions, "us-east-1") {
		t.Errorf("bedrock regions = %v", regions)
	}
	// Module paths and words with a vendor prefix are not Bedrock ids.
	for _, s := range []string{"openai.types", "meta.description", "amazon.com"} {
		if _, ok := classifyModel(s); ok && bedrockModel.MatchString(s) {
			t.Errorf("%q read as a Bedrock model", s)
		}
	}
}

func TestLeadsF3SeedStorybookCatalog(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"apps/webapp/app/ai.server.ts":                               "import OpenAI from \"openai\";\nconst c = new OpenAI();\nc.chat.completions.create({ model: \"gpt-4o-mini\", messages });\n",
		"apps/webapp/app/bedrock.ts":                                 "import { BedrockRuntimeClient } from \"@aws-sdk/client-bedrock-runtime\";\nconst b = new BedrockRuntimeClient({});\n",
		"apps/webapp/seed-ai-spans.mts":                              "const spans = [{ model: \"mistral-large-latest\" }, { model: \"gpt-4.1\" }];\n",
		"apps/webapp/app/routes/storybook.detail-pages/route.tsx":    "const demo = { model: \"gpt-5-mini\" };\n",
		"internal-packages/llm-model-catalog/src/defaultPrices.ts":   "export const prices = { \"gpt-4.5-preview\": 75, \"claude-3-opus-20240229\": 15 };\n",
		"internal-packages/llm-model-catalog/src/modelCatalog.ts":    "export const catalog = [\"o1-pro\", \"gpt-4-turbo\"];\n",
		"internal-packages/llm-model-catalog/src/model-catalog.json": "{\"models\": [\"gpt-3.5-turbo\"]}\n",
	})
	if m := modelsOf(inv, "openai"); len(m) != 1 || m[0] != "gpt-4o-mini" {
		t.Errorf("openai models = %v, want [gpt-4o-mini]", m)
	}
	if m := modelsOf(inv, "bedrock"); contains(m, "mistral-large-latest") {
		t.Errorf("bedrock models = %v", m)
	}
	// A bare Mistral id is Mistral's own API: Bedrock ids carry a "mistral." prefix.
	inv, _ = scanTree(t, map[string]string{"app/b.ts": "import { BedrockRuntimeClient } from \"@aws-sdk/client-bedrock-runtime\";\nconst b = new BedrockRuntimeClient({});\nconst m = \"mistral-large-latest\";\n"})
	if m := modelsOf(inv, "bedrock"); contains(m, "mistral-large-latest") {
		t.Errorf("product file: bedrock models = %v", m)
	}
}

func TestLeadsF6KillSwitches(t *testing.T) {
	_, all := scanTree(t, map[string]string{
		"app/env.server.ts":     "const Env = z.object({\n  DASHBOARD_AGENT_ENABLED: z.string().default(\"0\"),\n  AI_GATEWAY_ENABLED: z.string().default(\"0\"),\n});\n",
		"app/gateway.server.ts": "import OpenAI from \"openai\";\nexport async function gate(org) {\n  if (!org.aiGatewayEnabled) return false;\n  return new OpenAI();\n}\n",
		"app/routes/gen.tsx":    "import OpenAI from \"openai\";\nexport async function action() {\n  if (!env.OPENAI_API_KEY) {\n    return json({ error: \"off\" });\n  }\n  return new OpenAI().chat.completions.create({ model: \"gpt-4o-mini\", messages });\n}\n",
		"app/mail.ts":           "const EMAIL_ENABLED = true;\nconst detailEnabled = false;\n",
	})
	row := draftRow(all, "AI-61")
	if strings.Contains(row, "Not detected") || !strings.Contains(row, "aiGatewayEnabled") || !strings.Contains(row, "OPENAI_API_KEY") {
		t.Errorf("AI-61:\n%s", row)
	}
	if strings.Contains(row, "EMAIL_ENABLED") || strings.Contains(row, "detailEnabled") {
		t.Errorf("AI-61 lists a non-AI flag:\n%s", row)
	}
}

func TestLeadsF7ResponsesStoreDefault(t *testing.T) {
	_, all := scanTree(t, map[string]string{
		"package.json":   "{\n  \"dependencies\": {\n    \"@ai-sdk/openai\": \"^3.0.1\",\n    \"ai\": \"^6.0.0\"\n  }\n}\n",
		"app/payload.ts": "import { openai } from \"@ai-sdk/openai\";\nimport { generateText } from \"ai\";\nconst r = await generateText({ model: openai(\"gpt-4o-mini\"), prompt });\n",
		"app/ask.py":     "from openai import OpenAI\nc = OpenAI()\nr = c.responses.create(model=\"gpt-4o-mini\", input=q)\n",
	})
	if row := draftRow(all, "AI-25"); !strings.Contains(row, "Responses API") || !strings.Contains(row, "payload.ts") || !strings.Contains(row, "ask.py") {
		t.Errorf("AI-25:\n%s", row)
	}
	// store: false, and the older AI SDK (Chat Completions by default), are not flagged.
	_, all = scanTree(t, map[string]string{
		"package.json":   "{\n  \"dependencies\": {\n    \"@ai-sdk/openai\": \"^1.3.0\"\n  }\n}\n",
		"app/payload.ts": "import { openai } from \"@ai-sdk/openai\";\nconst m = openai(\"gpt-4o-mini\");\n",
		"app/ask.py":     "from openai import OpenAI\nc = OpenAI()\nr = c.responses.create(model=\"gpt-4o-mini\", input=q, store=False)\n",
	})
	if row := draftRow(all, "AI-25"); strings.Contains(row, "Responses API") {
		t.Errorf("AI-25 flags store:false / old SDK:\n%s", row)
	}
}

// A key column in an ORM schema and in the SQL migration made from it is one row.
func TestLeadsKeyColumnOnce(t *testing.T) {
	_, all := scanTree(t, map[string]string{
		"app/ai.ts":                            "import OpenAI from \"openai\";\nconst c = new OpenAI();\n",
		"db/prisma/schema.prisma":              "model Env {\n  id     String @id\n  apiKey String @unique\n}\n",
		"db/prisma/migrations/1/migration.sql": "CREATE TABLE \"Env\" (\n    \"id\" TEXT NOT NULL,\n    \"apiKey\" TEXT NOT NULL\n);\n",
	})
	row := draftRow(all, "AI-32")
	if !strings.Contains(row, "1 column(s): `db/prisma/schema.prisma:3` apiKey") {
		t.Errorf("AI-32:\n%s", row)
	}
}
