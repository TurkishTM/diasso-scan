package scanner

import (
	"strings"
	"testing"
)

// Regression fixtures from the cloud bench (team/bench/BUGS.md: run 2 N2, N3,
// N5; run 3 Q1, Q2, Q6; older items 4 and 7). Made-up code only.

// draftRow returns one question's section of ai-questionnaire-draft.md.
func draftRow(all, id string) string {
	i := strings.Index(all, "## "+id+". ")
	if i < 0 {
		return ""
	}
	s := all[i:]
	if j := strings.Index(s[3:], "\n## "); j >= 0 {
		s = s[:j+3]
	}
	return s
}

// Item 7: components and notebooks are read; the header says how many files
// were not read because of their type.
func TestBench9FileTypes(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"web/Chat.svelte": "<script>\n  const url = 'https://api.openai.com/v1';\n" +
			"  fetch(url + '/chat/completions', { method: 'POST', body: JSON.stringify({ model: 'gpt-4o', messages }) });\n</script>\n<div>hi</div>\n",
		"web/Box.vue":    "<template><p/></template>\n<script setup>\nimport Anthropic from '@anthropic-ai/sdk';\nconst c = new Anthropic();\n</script>\n",
		"web/page.astro": "---\nimport Groq from 'groq-sdk';\nconst g = new Groq();\n---\n<h1>x</h1>\n",
		"nb/run.ipynb": "{\n \"cells\": [\n  {\n   \"cell_type\": \"code\",\n   \"source\": [\n    \"from mistralai import Mistral\\n\",\n" +
			"    \"c = Mistral(api_key=k)\\n\"\n   ]\n  }\n ]\n}\n",
		"README.md": "# app\n",
		"logo.png":  "x",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "anthropic": TierCalled, "groq": TierCalled, "mistral": TierCalled})
	if inv.SkippedByType != 2 {
		t.Errorf("SkippedByType = %d, want 2 (README.md, logo.png)", inv.SkippedByType)
	}
	if !strings.Contains(all, "4 files scanned, 2 skipped by type") || !strings.Contains(all, `"files_skipped_by_type": 2`) {
		t.Error("reports do not say how many files were skipped by type")
	}
}

// N3: coding-agent, editor and CI folders are dev-only evidence.
func TestBench9DotFoldersDevOnly(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		".agents/skills/x/backfills/a.json": `{"model": "claude-sonnet-4-5", "env": "ANTHROPIC_API_KEY"}` + "\n",
		".claude/hillclimb/run.py":          "from anthropic import Anthropic\nc = Anthropic()\nc.messages.create(model=\"claude-sonnet-4-5\", max_tokens=1, messages=[])\n",
		".cursor/x.py":                      "import os\nk = os.environ[\"ANTHROPIC_API_KEY\"]\n",
		".github/workflows/ci.lock.yml":     "env:\n  ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierMentioned})
	for _, f := range inv.Findings {
		if f.Provider == "anthropic" && !f.Dev {
			t.Errorf("%s:%d not dev-only", f.File, f.Line)
		}
	}
}

// Q2 + item 4: pgvector and Milvus are vector stores. pgvector runs inside
// your own Postgres: AI-18 names it, but it is not a subprocessor.
func TestBench9VectorStores(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"app/models.py": "from pgvector.django import VectorField\nfrom django.db import models\n" +
			"class Entry(models.Model):\n    embeddings = VectorField(dimensions=None)\n",
		"app/migrations/0001_initial.py": "from pgvector.django import VectorExtension\nfrom django.db import migrations\n" +
			"class Migration(migrations.Migration):\n    operations = [VectorExtension()]\n",
		"store/milvus.ts": "import { MilvusClient } from '@zilliz/milvus2-sdk-node';\nconst client = new MilvusClient({ address: process.env.MILVUS_URI });\n",
		"store/zilliz.py": "import os\nfrom pymilvus import MilvusClient\nclient = MilvusClient(uri=os.environ[\"ZILLIZ_URI\"], token=os.environ[\"ZILLIZ_TOKEN\"])\n",
	})
	wantTiers(t, inv, map[string]string{"pgvector": TierCalled, "milvus": TierCalled})
	if p := providerOf(inv, "pgvector"); p == nil || p.Subprocessor {
		t.Errorf("pgvector = %+v, want called, not a subprocessor", p)
	}
	if r := draftRow(all, "AI-18"); !strings.Contains(r, "pgvector") || !strings.Contains(r, "Milvus") {
		t.Errorf("AI-18 lacks the vector stores:\n%s", r)
	}
}

// Q6: the Custom Search JSON API is Google Programmable Search.
func TestBench9GoogleProgrammableSearch(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"search/google.py": "import requests\ndef search(q, key, cx):\n" +
			"    return requests.get(f\"https://www.googleapis.com/customsearch/v1?key={key}&cx={cx}&q={q}\").json()\n",
	})
	wantTiers(t, inv, map[string]string{"google-pse": TierCalled})
	if p := providerOf(inv, "google-pse"); p == nil || p.Kind != "web" || !strings.Contains(p.Name, "Google Programmable Search") {
		t.Errorf("google-pse = %+v", p)
	}
	for _, p := range inv.Providers {
		if strings.HasPrefix(p.ID, "endpoint:") {
			t.Errorf("unnamed endpoint %s", p.ID)
		}
	}
}

// N5: a regional host of a known vendor is that vendor.
func TestBench9RegionalHosts(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"gw/upstream.py": "from openai import OpenAI\nclient = OpenAI(base_url=\"https://au.api.openai.com/v1\")\n" +
			"r = client.chat.completions.create(model=\"gpt-4o\", messages=[])\n" +
			"jp = OpenAI(base_url=\"https://jp.api.openai.com/v1\")\n" +
			"az = OpenAI(base_url=\"https://myres.openai.azure.com/openai/v1\")\n",
	})
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "azure-openai": TierCalled})
	for _, p := range inv.Providers {
		if strings.HasPrefix(p.ID, "endpoint:") {
			t.Errorf("regional host left unnamed: %s", p.ID)
		}
	}
	if p := providerOf(inv, "openai"); p == nil || !contains(p.Endpoints, "au.api.openai.com") || !contains(p.Regions, "au") {
		t.Errorf("openai = %+v, want au.api.openai.com endpoint, region au", p)
	}
	if p := providerOf(inv, "azure-openai"); p == nil || !contains(p.Endpoints, "myres.openai.azure.com") {
		t.Errorf("azure = %+v", p)
	}
}

// N2: a variable passed as the base URL is a configured endpoint, never a
// host called "config".
func TestBench9ConfiguredBaseURL(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"app.ts": "import { createOpenAICompatible } from '@ai-sdk/openai-compatible';\nconst OPENAI_COMPAT = process.env.CUSTOM_BASE_URL;\n" +
			"const client = createOpenAICompatible({ baseURL: OPENAI_COMPAT });\n",
	})
	if len(inv.Providers) != 1 || inv.Providers[0].Name != "OpenAI-compatible endpoint set by configuration" || inv.Providers[0].Tier != TierUnlisted {
		t.Fatalf("providers = %+v", inv.Providers)
	}
	if strings.Contains(all, "endpoint:config") || strings.Contains(all, "from config") {
		t.Error(`reports still name a host "config"`)
	}
	// A baseline written by v0.1.5 does not show it as added.
	old := &Inventory{Providers: []Provider{{ID: "endpoint:config", Tier: TierUnlisted}}}
	if ch := Diff(old, inv); len(ch) != 0 {
		t.Errorf("old baseline id not carried over: %+v", ch)
	}
}

// Q1: provider keys kept in database columns are reported under AI-32.
func TestBench9KeysInDatabaseColumns(t *testing.T) {
	llm := "from openai import OpenAI\nclient = OpenAI()\nclient.chat.completions.create(model=\"gpt-4o\", messages=[])\n"
	_, all := scanTree(t, map[string]string{
		"app/models.py": "from django.db import models\nclass AiModelApi(models.Model):\n    name = models.CharField(max_length=200)\n" +
			"    api_key = models.CharField(max_length=4000)\n    max_tokens = models.IntegerField(default=1)\n    token_count = models.TextField()\n" +
			"    token = models.CharField(max_length=50)\n    client_secret = models.CharField(max_length=200)\n",
		"app/db.py":            "from sqlalchemy import Column, String\nclass Conn(Base):\n    openai_secret_key = Column(String)\n    label = Column(String)\n",
		"prisma/schema.prisma": "model Provider {\n  id     String @id\n  apiKey String\n  name   String\n}\n",
		"app/views.py":         "from django.db import models\napi_key = models.CharField(max_length=10)\n", // not a models file
		"app/llm.py":           llm,
	})
	r := draftRow(all, "AI-32")
	for _, want := range []string{"provider key stored in a database column", "`app/models.py:4`", "`app/db.py:3`", "`prisma/schema.prisma:3`"} {
		if !strings.Contains(r, want) {
			t.Errorf("AI-32 lacks %q:\n%s", want, r)
		}
	}
	for _, bad := range []string{"app/models.py:3", "app/models.py:5", "app/models.py:6", "app/models.py:7", "app/models.py:8", "app/db.py:4", "schema.prisma:4", "app/views.py"} {
		if strings.Contains(r, bad) {
			t.Errorf("AI-32 lists %s", bad)
		}
	}
	// No AI vendor in the repo: a key column is not an AI provider key.
	_, all = scanTree(t, map[string]string{"app/models.py": "from django.db import models\nclass S(models.Model):\n    api_key = models.CharField(max_length=40)\n"})
	if strings.Contains(draftRow(all, "AI-32"), "database column") {
		t.Error("key column reported in a repo with no AI vendor")
	}
}
