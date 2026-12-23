package scanner

import (
	"strings"
	"testing"
)

// Regression fixtures from the Show HN dry run (gtm/marketing/launch/
// HN-DRYRUN.md, F8/F9 and the openai-cookbook header): generic calls in
// multi-vendor repos, docs rows under "Called in code", sample-heavy repos.

// callRow returns the call finding at file:line, or nil.
func callRow(inv *Inventory, file string, line int) *Finding {
	for i, f := range inv.Findings {
		if f.Kind == "call" && f.File == file && f.Line == line {
			return &inv.Findings[i]
		}
	}
	return nil
}

// F9: a generic method name (messages.create, rerank) is credited to a vendor
// only when its receiver traces to that vendor's client in the same file.
func TestDryRunGenericCallNeedsReceiver(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"agents/app.py": "import os\nfrom azure.ai.projects.aio import AIProjectClient\n" +
			"project_client = AIProjectClient(endpoint=os.environ[\"PROJECT_ENDPOINT\"], credential=cred)\n" +
			"async def send(t, x):\n    await project_client.agents.messages.create(thread_id=t, role=\"user\", content=x)\n",
		"agents/base.py": "from azure.ai.projects.aio import AIProjectClient\nclass Agent:\n" +
			"    def __init__(self, ep, cred):\n        self._client = AIProjectClient(endpoint=ep, credential=cred)\n" +
			"    async def run(self, t, x):\n        await self._client.agents.messages.create(thread_id=t, role=\"user\", content=x)\n",
		"agents/ctx.py": "from azure.ai.agents.aio import AgentsClient\nasync def go(ep, cred, t, x):\n" +
			"    async with AgentsClient(endpoint=ep, credential=cred) as agents_client:\n" +
			"        await agents_client.messages.create(thread_id=t, role=\"user\", content=x)\n",
		"llm/other.py": "from anthropic import Anthropic\nc = Anthropic()\n" +
			"r = c.messages.create(model=\"claude-sonnet-4-5\", max_tokens=10, messages=[])\n",
		"search/zero.py": "from zeroentropy import ZeroEntropy\nimport cohere\nco = cohere.ClientV2()\nzclient = ZeroEntropy()\n" +
			"def a(q, d):\n    return zclient.models.rerank(query=q, documents=d)\n" +
			"def b(q, d):\n    return co.rerank(query=q, documents=d, model=\"rerank-v3.5\")\n",
		"requirements.txt": "anthropic\ncohere\nazure-ai-projects\n",
	})
	for _, c := range []struct {
		file string
		line int
	}{{"agents/app.py", 5}, {"agents/base.py", 6}, {"agents/ctx.py", 4}, {"search/zero.py", 6}} {
		if r := callRow(inv, c.file, c.line); r != nil && r.Provider != "" && r.Provider != "azure-openai" {
			t.Errorf("%s:%d %s credited to %s", c.file, c.line, r.Match, r.Provider)
		}
	}
	if r := callRow(inv, "llm/other.py", 3); r == nil || r.Provider != "anthropic" {
		t.Errorf("traced Anthropic call lost: %+v", r)
	}
	if r := callRow(inv, "search/zero.py", 8); r == nil || r.Provider != "cohere" {
		t.Errorf("traced Cohere rerank lost: %+v", r)
	}
	// azure.ai.projects / azure.ai.agents are Azure AI Foundry.
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "cohere": TierCalled, "azure-openai": TierCalled})

	// A pydantic PrivateAttr() placeholder or a type annotation does not hide
	// the real client; a dotted vendor path (google.genai.Client) traces.
	inv, _ = scanTree(t, map[string]string{
		"emb/hf.py": "from huggingface_hub import InferenceClient\nclass E:\n    _c: InferenceClient = PrivateAttr()\n" +
			"    def __init__(self, m):\n        self._c = InferenceClient(model=m)\n    def run(self, p):\n        return self._c.chat_completion(messages=p)\n",
		"emb/gg.py": "import google.genai\nclass G:\n    _client: google.genai.Client = PrivateAttr()\n" +
			"    def __init__(self, k):\n        self._client = google.genai.Client(api_key=k)\n" +
			"    def e(self, t):\n        return self._client.models.embed_content(model=\"text-embedding-004\", contents=t)\n",
	})
	if r := callRow(inv, "emb/hf.py", 7); r == nil || r.Provider != "huggingface" {
		t.Errorf("PrivateAttr placeholder hid the HF client: %+v", r)
	}
	if r := callRow(inv, "emb/gg.py", 7); r == nil || r.Provider != "google-gemini" {
		t.Errorf("google.genai.Client not traced: %+v", r)
	}

	// No receiver in the file: a call on a client passed in from another file
	// is not credited to a vendor that is only set up elsewhere.
	inv, _ = scanTree(t, map[string]string{
		"svc/llm.py":  "from anthropic import Anthropic\nclient = Anthropic()\n",
		"svc/chat.py": "import openai\ndef ask(cl, q):\n    return cl.messages.create(max_tokens=10, messages=[{\"role\": \"user\", \"content\": q}])\n",
	})
	if r := callRow(inv, "svc/chat.py", 3); r != nil && r.Provider != "" {
		t.Errorf("untraced messages.create credited to %s", r.Provider)
	}
	// The vendor's own import in the same file still places an untraced call.
	inv, _ = scanTree(t, map[string]string{
		"svc/chat.py": "import anthropic\ndef ask(cl: anthropic.Anthropic, q):\n    return cl.messages.create(max_tokens=10, messages=[])\n",
	})
	if r := callRow(inv, "svc/chat.py", 3); r == nil || r.Provider != "anthropic" {
		t.Errorf("same-file anthropic import, call = %+v, want anthropic", r)
	}
}

// F8: docs/, doc/ and documentation/ are sample code; in a "Called in code"
// section product rows come first and dev-only rows are tagged.
func TestDryRunDocsRowsTagged(t *testing.T) {
	inv, all := scanTree(t, map[string]string{
		"docs/examples/cookbooks/groq_cookbook.py": "from groq import Groq\nc = Groq()\nc.chat.completions.create(model=\"llama3-70b-8192\", messages=[])\n",
		"documentation/guide/run.py":               "from groq import Groq\nGroq().chat.completions.create(model=\"llama3-8b-8192\", messages=[])\n",
		"integrations/groq/base.py":                "from groq import Groq\nclient = Groq()\ndef ask(m):\n    return client.chat.completions.create(model=\"llama3-70b-8192\", messages=m)\n",
	})
	wantTiers(t, inv, map[string]string{"groq": TierCalled})
	for _, f := range inv.Findings {
		if strings.HasPrefix(f.File, "documentation/") && !f.Dev {
			t.Errorf("%s:%d not dev-only", f.File, f.Line)
		}
	}
	sec := all[strings.Index(all, "### Groq (Called in code)"):]
	sec = sec[:strings.Index(sec[4:], "\n#")+4]
	first := strings.SplitN(strings.TrimSpace(strings.TrimPrefix(sec, "### Groq (Called in code)")), "\n", 2)[0]
	if !strings.Contains(first, "integrations/groq/base.py") {
		t.Errorf("first Groq row is %q, want product code", first)
	}
	for _, l := range strings.Split(sec, "\n") {
		if (strings.Contains(l, "`docs/") || strings.Contains(l, "`documentation/")) && !strings.HasSuffix(l, "(dev-only)") {
			t.Errorf("docs row not tagged: %q", l)
		}
	}
}

// openai-cookbook: when most references are in sample / dev paths, the
// header says so and names the sample-only vendors with their counts.
func TestDryRunSampleHeavyHeader(t *testing.T) {
	files := map[string]string{
		"articles/fact_check.py": "from cerebras.cloud.sdk import Cerebras\nc = Cerebras()\nc.chat.completions.create(model=\"llama-3.3-70b\", messages=[])\n",
	}
	for _, d := range []string{"a", "b", "c", "d"} {
		files["examples/"+d+"/run.py"] = "from openai import OpenAI\nclient = OpenAI()\nclient.chat.completions.create(model=\"gpt-4o\", messages=[])\n"
	}
	inv, all := scanTree(t, files)
	wantTiers(t, inv, map[string]string{"cerebras": TierCalled, "openai": TierMentioned})
	for _, want := range []string{"Most references", "Product code calls: Cerebras.", "Mentioned in samples: OpenAI ("} {
		if !strings.Contains(all, want) {
			t.Errorf("header lacks %q", want)
		}
	}
	if commas(1710) != "1,710" || commas(999) != "999" || commas(1234567) != "1,234,567" {
		t.Error("commas")
	}
	// A product repo gets no such note.
	_, all = scanTree(t, map[string]string{"app/a.py": files["examples/a/run.py"], "examples/x.py": files["examples/a/run.py"]})
	if strings.Contains(all, "Most references") {
		t.Error("sample note on a product repo")
	}
}
