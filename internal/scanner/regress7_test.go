package scanner

import (
	"strings"
	"testing"
)

// Regression fixtures from the cloud bench (team/bench/BUGS.md, 20 public
// repos): non-AI hosts, generic vector-store methods, dev config, frontend and
// notebook files, open-weights ids, Milvus.

func providerOf(inv *Inventory, id string) *Provider {
	for i := range inv.Providers {
		if inv.Providers[i].ID == id {
			return &inv.Providers[i]
		}
	}
	return nil
}

func outbound(inv *Inventory, host string) bool {
	for _, f := range outboundHosts(inv) {
		if f.Match == host {
			return true
		}
	}
	return false
}

// Bug 1: a request to a host outside the table is an unlisted AI endpoint
// only when its call site carries an AI payload or path. A weather or
// Airtable fetch inside an AI SDK tool is an outbound host, not an AI vendor.
func TestBenchUnlistedNeedsAISignal(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"lib/ai/tools/weather.ts": "import { tool } from \"ai\";\n" +
			"export const getWeather = tool({ execute: async ({ lat }) => (await fetch(`https://api.open-meteo.com/v1/forecast?latitude=${lat}`)).json() });\n",
		"lib/ai/tools/airtable.ts": "import { tool } from \"ai\";\n" +
			"export const rows = tool({\n  execute: async ({ base, table }) => {\n    const res = await fetch(`https://api.airtable.com/v0/${base}/${table}`);\n    return res.json();\n  },\n});\n",
		"app/login.py": "import openai\nimport requests\n" +
			"def login(code):\n    return requests.post(\"https://login.microsoftonline.com/common/oauth2/v2.0/token\", data={\"code\": code})\n",
	})
	for _, h := range []string{"api.open-meteo.com", "api.airtable.com", "login.microsoftonline.com"} {
		if p := providerOf(inv, "endpoint:"+h); p != nil {
			t.Errorf("%s listed as %q (%s), want no AI vendor", h, p.Name, p.Tier)
		}
	}
	if !outbound(inv, "api.open-meteo.com") {
		t.Error("open-meteo should stay listed as another host called from AI code")
	}

	// AI payload at the call site, directly or through a named URL, keeps it.
	inv, _ = scanTree(t, map[string]string{
		"src/llm/client.ts": "import { tool } from \"ai\";\n" +
			"export async function ask(model: string, messages: object[]) {\n" +
			"  const r = await fetch(\"https://llm.corp-gateway.net/v2/infer\", {\n    method: \"POST\",\n" +
			"    body: JSON.stringify({ model, messages, max_tokens: 512 }),\n  });\n  return r.json();\n}\n",
		"src/llm/qianfan.py": "import openai\nimport requests\n" +
			"QIANFAN_URL = \"https://aip.qianfan-example-cloud.net/rpc/2.0/chat\"\n\n" +
			"def chat(prompt):\n    return requests.post(QIANFAN_URL, json={\"messages\": [{\"role\": \"user\", \"content\": prompt}]})\n",
		"audio/stt.py": "import openai\nimport aiohttp\n\nasync def stt(session, audio, stt_model):\n    query = {}\n    query['model'] = stt_model\n" +
			"    return await session.post('https://api.speechco.net/v1/listen', params=query, data=audio)\n",
		"src/tracing.ts": "import { ChatOpenAI } from \"@langchain/openai\";\nconst opts: PhoenixTracerOptions = {\n  apiKey: k,\n  baseUrl: endpoint ?? \"https://app.tracehub.net\",\n};\n",
		"src/other.go": "package main\n\nimport \"net/http\"\n\n" +
			"func f() { http.Post(\"https://gw.inferhub.net/v1/chat/completions\", \"application/json\", nil) }\n",
	})
	wantTiers(t, inv, map[string]string{
		"endpoint:llm.corp-gateway.net":          TierUnlisted,
		"endpoint:aip.qianfan-example-cloud.net": TierUnlisted,
		"endpoint:gw.inferhub.net":               TierUnlisted, // a chat path counts in any file
		"endpoint:api.speechco.net":              TierUnlisted, // speech path + model param
		"endpoint:app.tracehub.net":              TierUnlisted, // LLM tracer config
	})
}

// Bug 9: the project's own hosts (package homepage, package scope, repo
// name) are never an AI endpoint or an outbound host, even with a payload.
func TestBenchOwnDomain(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"package.json":           "{\n  \"name\": \"@myappco/web\",\n  \"homepage\": \"https://www.myapp-example.dev\"\n}\n",
		"backend/pyproject.toml": "[project]\nname = \"myapp-backend\"\n[project.urls]\nHomepage = \"https://docs.otherbrand-example.io/start\"\n",
		"src/update.ts": "import OpenAI from \"openai\";\nconst openai = new OpenAI();\n" +
			"export const check = () => fetch(\"https://update.myapp-example.dev/v1/check\", { body: JSON.stringify({ model: \"gpt-4o\" }) });\n" +
			"export const share = (messages: object[]) => fetch(\"https://share.myappco.com/api/v1/share\", { method: \"POST\", body: JSON.stringify({ messages }) });\n" +
			"export const docs = (prompt: string) => fetch(\"https://api.otherbrand-example.io/v1/search\", { body: JSON.stringify({ prompt }) });\n",
	})
	for _, h := range []string{"update.myapp-example.dev", "share.myappco.com", "api.otherbrand-example.io"} {
		if providerOf(inv, "endpoint:"+h) != nil || outbound(inv, h) {
			t.Errorf("own host %s reported", h)
		}
		if strings.Contains(all, h) {
			t.Errorf("own host %s appears in the reports", h)
		}
	}
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}

// Bug 2: .upsert( / .query( / similarity_search( are credited to a vector
// store only when its client is imported or built in the same file.
func TestBenchVectorGenericNeedsClientInFile(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"store/pinecone_store.py": "from pinecone import Pinecone\npc = Pinecone(api_key=os.environ[\"PINECONE_API_KEY\"])\nindex = pc.Index(\"docs\")\n" +
			"def put(vs):\n    index.upsert(vectors=vs)\n",
		"store/qdrant_store.py": "from qdrant_client import QdrantClient\nclient = QdrantClient(url=\"http://localhost:6333\")\n" +
			"def put(points):\n    client.upsert(collection_name=\"docs\", points=points)\n",
		"store/chroma_store.py": "import chromadb\nc = chromadb.Client()\ndef put(ids):\n    col = c.get_collection(\"x\")\n    col.upsert(ids=ids)\n" +
			"def find(q):\n    return db.similarity_search(q)\n",
		"bots/telegram.js": "const { upsert } = require(\"./db\");\nasync function save(m) { await this.db.upsert({ id: m.id }); }\n",
	})
	if n := callsTo(inv, "pinecone"); n != 1 {
		t.Errorf("pinecone call sites = %d, want 1 (its own file only)", n)
	}
	for _, f := range inv.Findings {
		if f.Kind == "call" && f.Provider == "pinecone" && f.File != "store/pinecone_store.py" {
			t.Errorf("%s:%d %s credited to Pinecone", f.File, f.Line, f.Match)
		}
	}
}

// Bug 6: test runner, CI and fixture config is dev-only, like tests.
func TestBenchDevConfig(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"api/pytest.ini":                    "[pytest]\nenv =\n    FIREWORKS_API_KEY=test\n    VOYAGE_API_KEY=test\n",
		"tox.ini":                           "[testenv]\nsetenv =\n    NOMIC_API_KEY=fake\n",
		".gitlab-ci.yml":                    "variables:\n  COHERE_API_KEY: $COHERE_API_KEY\n",
		".agents/skills/x/backfills/a.json": "{\"url\": \"https://api.mistral.ai/v1\", \"env\": \"MISTRAL_API_KEY\"}\n",
		"packages/ui-docs/demo.ts":          "import { GoogleGenAI } from \"@google/genai\";\nconst ai = new GoogleGenAI({ apiKey: process.env.GEMINI_API_KEY });\n",
		"scripts/eval-fixtures/run.yaml":    "model: mistral-large-latest\n",
	})
	for _, id := range []string{"fireworks", "voyage", "nomic", "cohere", "mistral", "google-gemini"} {
		p := providerOf(inv, id)
		if p == nil {
			continue
		}
		if p.Tier != TierMentioned || p.Reason != "only in eval / example / script / CI code" {
			t.Errorf("%s: tier %q reason %q, want dev-only mention", id, p.Tier, p.Reason)
		}
	}
}

// Bug 7: Svelte, Vue and Astro script blocks and notebook code cells are read;
// markup and markdown cells are not.
func TestBenchFrontendAndNotebooks(t *testing.T) {
	nb := `{
 "cells": [
  {
   "cell_type": "markdown",
   "metadata": {},
   "source": [
    "Call https://api.anthropic.com with ` + "`from groq import Groq`" + `\n"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": 1,
   "metadata": {},
   "outputs": [],
   "source": [
    "!pip install openai\n",
    "from openai import OpenAI\n",
    "client = OpenAI()\n",
    "r = client.chat.completions.create(model=\"gpt-4o\", messages=[{\"role\": \"user\", \"content\": \"hi\"}])"
   ]
  }
 ],
 "metadata": {"kernelspec": {"language": "python"}},
 "nbformat": 4
}
`
	inv, _ := scanTree(t, map[string]string{
		"src/lib/Settings.svelte": "<script lang=\"ts\">\n  import Anthropic from \"@anthropic-ai/sdk\";\n  const client = new Anthropic();\n" +
			"  const r = client.messages.create({ model: \"claude-sonnet-4-5\", max_tokens: 10, messages: [] });\n</script>\n" +
			"<p>Powered by https://api.mistral.ai and import Groq from \"groq-sdk\"</p>\n",
		"src/components/Chat.vue": "<template><div>{{ msg }}</div></template>\n<script setup>\n" +
			"const url = 'https://api.deepseek.com/v1';\nconst r = await fetch(url, { body: JSON.stringify({ model: 'deepseek-chat', messages }) });\n</script>\n",
		"src/pages/index.astro": "---\nimport Cohere from \"cohere-ai\";\nconst co = new Cohere.CohereClient();\n---\n<html>api.groq.com</html>\n",
		"app/notebook.ipynb":    nb,
	})
	if inv.FilesScanned < 4 {
		t.Errorf("files scanned = %d, want 4", inv.FilesScanned)
	}
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "openai": TierCalled, "deepseek": TierCalled})
	for _, id := range []string{"mistral", "groq"} {
		if p := providerOf(inv, id); p != nil {
			t.Errorf("%s found in markup or a markdown cell (%s)", id, p.Tier)
		}
	}
	if providerOf(inv, "cohere") == nil {
		t.Error("astro frontmatter not read: no cohere")
	}
	for _, f := range inv.Findings {
		if f.File == "app/notebook.ipynb" && f.Kind == "import" && f.Line != 17 {
			t.Errorf("notebook import at line %d, want the JSON line 17", f.Line)
		}
	}
}

// Bug 8: google/... open-weights ids (Gemma, T5, BERT) are not the Gemini API.
func TestBenchOpenWeightsGoogleIds(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"search/embed.py": "from sentence_transformers import SentenceTransformer\n" +
			"MODEL = 'google/embeddinggemma-300m'\nm = SentenceTransformer(MODEL)\n" +
			"OTHER = ['google/gemma-3-27b-it', 'google/flan-t5-large', 'google/bert-base-uncased']\n",
	})
	if p := providerOf(inv, "google-gemini"); p != nil {
		t.Errorf("open-weights ids read as %s (%s)", p.Name, p.Tier)
	}
	// A Gemini id behind the same prefix still names Gemini.
	inv, _ = scanTree(t, map[string]string{"cfg.py": "MODEL = 'google/gemini-2.5-pro'\n"})
	if providerOf(inv, "google-gemini") == nil {
		t.Error("google/gemini-2.5-pro no longer read as Gemini")
	}
}

// Bug 4: Milvus / Zilliz Cloud.
func TestBenchMilvus(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"store/milvus.py": "import os\nfrom pymilvus import MilvusClient\n" +
			"client = MilvusClient(uri=os.environ[\"ZILLIZ_URI\"], token=os.environ[\"ZILLIZ_TOKEN\"])\n" +
			"def put(rows):\n    client.upsert(collection_name=\"docs\", data=rows)\n",
		"store/milvus.ts": "import { MilvusClient } from \"@zilliz/milvus2-sdk-node\";\n" +
			"const c = new MilvusClient({ address: \"https://in03-abc123.serverless.gcp-us-west1.cloud.zilliz.com\" });\n",
		"requirements.txt": "pymilvus>=2.4\n",
	})
	wantTiers(t, inv, map[string]string{"milvus": TierCalled})
	if n := callsTo(inv, "milvus"); n != 1 {
		t.Errorf("milvus upsert call sites = %d, want 1", n)
	}
	if p := providerOf(inv, "milvus"); p != nil && p.Kind != "vector-db" {
		t.Errorf("milvus kind = %q", p.Kind)
	}
}

// Bug 10: a provider picker (8+ LLM vendors called) gets a header note that
// the list is what the code can call, not what one deployment uses.
func TestBenchSelectableNote(t *testing.T) {
	files := map[string]string{}
	for _, v := range []string{"openai", "@anthropic-ai/sdk", "@mistralai/mistralai", "groq-sdk", "cohere-ai", "together-ai", "replicate", "@huggingface/inference"} {
		files["providers/"+strings.NewReplacer("@", "", "/", "_").Replace(v)+".ts"] = "import X from \"" + v + "\";\nexport const c = new X({ apiKey: process.env.KEY });\nexport const r = (m: string) => c.chat.completions.create({ model: m, messages: [] });\n"
	}
	inv, all := scanTree(t, files)
	if n := llmSubprocessors(inv); n < selectableAt {
		t.Fatalf("fixture gives %d LLM subprocessors, want %d+", n, selectableAt)
	}
	if !strings.Contains(all, "LLM vendors are called in code") {
		t.Error("no provider-picker note")
	}
	_, all = scanTree(t, map[string]string{"a.py": "import anthropic\nanthropic.Anthropic().messages.create(model=\"claude-sonnet-4-5\", messages=m)\n"})
	if strings.Contains(all, "LLM vendors are called in code") {
		t.Error("note shown for one vendor")
	}
}
