package scanner

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

// v0.5.2: first outside feedback on the example reports (2026-12-22).
// Made-up code only; keys are fakes.

// F1: LangChain "provider:model" ids that init_chat_model (or a
// load_chat_model helper) reads name the vendor that gets the prompt, the way
// LiteLLM routes do. chat-langchain kept its models in a config table and
// passed ModelConfig.id to init_chat_model, so Anthropic, OpenAI and Gemini
// read as mentioned only.
func TestV052F1LangChainModelStrings(t *testing.T) {
	cfg := "from dataclasses import dataclass\nfrom langchain.chat_models import init_chat_model\n\n" +
		"@dataclass\nclass ModelConfig:\n    id: str  # e.g., \"google_genai:gemini-3.5-flash-lite\"\n    name: str\n\n" +
		"MODELS = {\n" +
		"    \"claude-haiku\": ModelConfig(\n        id=\"anthropic:claude-haiku-4-5-20251001\",\n        name=\"Claude Haiku\",\n    ),\n" +
		"    \"gpt-nano\": ModelConfig(id=\"openai:gpt-5.4-nano\", name=\"GPT nano\"),\n" +
		"    \"gemini\": ModelConfig(id='google_genai:gemini-3.5-flash-lite', name=\"Gemini\"),\n}\n" +
		"DEFAULT = MODELS[\"gemini\"]\nllm = init_chat_model(model=DEFAULT.id, temperature=0)\n"
	inv, page := scanTree(t, map[string]string{"src/agent/config.py": cfg})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "openai": TierCalled, "google-gemini": TierCalled})
	if !strings.Contains(page, "`src/agent/config.py:11` model `anthropic:claude-haiku-4-5-20251001` (LangChain sends to this provider)") {
		t.Errorf("evidence should cite the model line and say why it counts:\n%s", page)
	}

	// load_chat_model helper (LangGraph templates): "provider/model" split on "/".
	inv, _ = scanTree(t, map[string]string{
		"src/agent/utils.py": "from langchain.chat_models import init_chat_model\n\ndef load_chat_model(fully_specified_name: str):\n" +
			"    provider, model = fully_specified_name.split(\"/\", maxsplit=1)\n    return init_chat_model(model, model_provider=provider)\n",
		"src/agent/context.py": "from dataclasses import dataclass, field\n\n@dataclass\nclass Context:\n" +
			"    model: str = field(default=\"anthropic/claude-sonnet-4-5-20250929\")\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled})

	// JS initChatModel naming its vendor.
	inv, _ = scanTree(t, map[string]string{"src/model.ts": "import { initChatModel } from \"langchain/chat_models/universal\";\n" +
		"export const llm = await initChatModel(\"openai:gpt-4.1\", { temperature: 0 });\n"})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})

	// model_provider= handed to a wrapper that forwards it to init_chat_model.
	inv, _ = scanTree(t, map[string]string{"src/models.py": "from langchain.chat_models import init_chat_model\n\n" +
		"def _model(name, **kwargs):\n    return init_chat_model(model=name, **kwargs)\n\n" +
		"def tuned(model_id):\n    return _model(\n        model_id,\n        model_provider=\"fireworks\",\n    )\n"})
	wantTiers(t, inv, map[string]string{"fireworks": TierCalled})
	for _, f := range inv.Findings { // the keyword names its own call, not the file's other init_chat_model calls
		if f.Provider == "fireworks" && f.Kind == "call" {
			t.Errorf("init_chat_model at line %d placed on Fireworks", f.Line)
		}
	}
	// Without init_chat_model in the repo the keyword is nobody's call.
	inv, _ = scanTree(t, map[string]string{"src/agents.py": "agent = Agent(name=\"a\", model_provider=\"fireworks\")\n"})
	wantTiers(t, inv, map[string]string{"fireworks": ""})

	// A class imported from a langchain_<vendor> package and built in product
	// code is a call; one used only in isinstance() or a type hint is not.
	inv, _ = scanTree(t, map[string]string{
		"src/llm.py": "from langchain_anthropic import ChatAnthropic as Claude\nfrom langchain_google_genai import GoogleGenerativeAIEmbeddings\n" +
			"llm = Claude(model=\"claude-sonnet-4-5\")\nemb = GoogleGenerativeAIEmbeddings(model=\"models/gemini-embedding-001\")\n",
		"src/check.py": "from langchain_mistralai import ChatMistralAI\n\ndef is_mistral(m) -> bool:\n    return isinstance(m, ChatMistralAI)\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierCalled, "google-gemini": TierCalled, "mistral": TierMentioned})
}

// F1 guards: the same strings stay mentioned when nothing shows LangChain
// reads them.
func TestV052F1LangChainGuards(t *testing.T) {
	initCall := "from langchain.chat_models import init_chat_model\nllm = init_chat_model(cfg.model)\n"
	cases := []struct {
		name  string
		files map[string]string
		tiers map[string]string
	}{
		{"no init_chat_model in the repo", map[string]string{"src/models.py": "MODELS = [\"anthropic:claude-haiku-4-5\", \"openai:gpt-5.4-nano\"]\n"},
			map[string]string{"anthropic": TierMentioned, "openai": TierMentioned}},
		{"docs list", map[string]string{"src/llm.py": initCall, "docs/models.py": "SUPPORTED = [\"anthropic:claude-haiku-4-5\"]\n"},
			map[string]string{"anthropic": TierMentioned}},
		{"test fixture", map[string]string{"src/llm.py": initCall, "tests/test_models.py": "M = \"anthropic:claude-haiku-4-5\"\n",
			"src/fixtures/models.py": "M = \"anthropic:claude-haiku-4-5\"\n"},
			map[string]string{"anthropic": ""}},
		{"prose in a prompt", map[string]string{"src/llm.py": initCall,
			"src/prompts/agent_prompt.py": "PROMPT = \"\"\"Answer questions.\nNever invent IDs (familiar examples such as `claude-3-5-sonnet-20241022`, `anthropic:claude-3-5-sonnet`); use \"openai:gpt-4o\" as written.\n\"\"\"\n"},
			map[string]string{"anthropic": TierMentioned, "openai": TierMentioned}},
		{"lookup table keys", map[string]string{"src/llm.py": initCall, "src/limits.py": "LIMITS = {\"cohere:command-r-plus\": 2, 'groq:llama-3.3-70b-versatile': 1}\n"},
			map[string]string{"cohere": TierMentioned, "groq": TierMentioned}},
		{"help text", map[string]string{"src/llm.py": initCall, "src/cli.py": "p.add_argument(\"--model\", help=\"e.g. 'anthropic:claude-haiku-4-5'\")\n"},
			map[string]string{"anthropic": ""}},
		{"slash ids without a load_chat_model helper", map[string]string{"src/llm.py": initCall, "src/router.py": "M = \"anthropic/claude-sonnet-4-5-20250929\"\n"},
			map[string]string{"anthropic": TierMentioned}},
	}
	for _, c := range cases {
		inv, _ := scanTree(t, c.files)
		for id, want := range c.tiers {
			if got := tierOf(inv, id); got != want {
				t.Errorf("%s: %s tier = %q, want %q", c.name, id, got, want)
			}
		}
	}
}

// F3: fabric listed auth.openai.com (its Codex login) as an unlisted AI
// endpoint. A host under a vendor's own domain is that vendor's: its login,
// console or docs host is mentioned at most.
func TestV052F3VendorSiteHosts(t *testing.T) {
	inv, page := scanTree(t, map[string]string{"src/codex.py": "import requests\nfrom openai import OpenAI\n\n" +
		"AUTH_BASE = \"https://auth.openai.com\"\nclient = OpenAI()\n" +
		"tok = requests.post(\"https://auth.openai.com/oauth/token\", data={\"code\": code})\n" +
		"keys = requests.get(\"https://console.anthropic.com/settings/keys\")\n" +
		"r = requests.post(\"https://api.inference.wandb.ai/v1/chat/completions\", json={\"model\": \"m\", \"messages\": p})\n"})
	// Another host under a vendor's domain may be another product (W&B
	// Inference under wandb.ai, where the table has W&B Weave): it stays an
	// unlisted endpoint for you to name. (codestral.mistral.ai, the old
	// example here, is in Mistral's row since 12-26: it is Mistral's API.)
	wantTiers(t, inv, map[string]string{"openai": TierCalled, "endpoint:auth.openai.com": "", "endpoint:console.anthropic.com": "",
		"endpoint:api.inference.wandb.ai": TierUnlisted, "wandb-weave": ""})
	if got := tierOf(inv, "anthropic"); got == TierCalled {
		t.Errorf("console.anthropic.com made Anthropic %q", got)
	}
	if !strings.Contains(page, "vendor site `console.anthropic.com` (login, console or docs, not an AI API call)") {
		t.Errorf("console host should read as a vendor site:\n%s", page)
	}
	// A big cloud's domain names no AI vendor.
	if id, _ := vendorHost("storage.googleapis.com"); id != "" {
		t.Errorf("storage.googleapis.com -> %q", id)
	}
	if id, site := vendorHost("platform.openai.com"); id != "openai" || !site {
		t.Errorf("platform.openai.com -> %q, %v", id, site)
	}
}

// F3: unlisted hosts from one catalog file share one Markdown row.
func TestV052F3CatalogGrouped(t *testing.T) {
	cat := "from openai import OpenAI\n\nPROVIDERS = [\n"
	for _, h := range []string{"api.alpha-llm.example.net", "api.beta-llm.example.net", "api.gamma-llm.example.net"} {
		cat += "    OpenAI(base_url=\"https://" + h + "/v1\", api_key=k),\n"
	}
	inv, _ := scanTree(t, map[string]string{"src/providers_config.py": cat + "]\n",
		"src/one.py": "from openai import OpenAI\nc = OpenAI(base_url=\"https://api.delta-llm.example.org/v1\", api_key=k)\n"})
	var b bytes.Buffer
	if err := WritePage(&b, inv); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	if !strings.Contains(page, "- 3 unlisted AI endpoints in `src/providers_config.py` (one file") {
		t.Errorf("catalog hosts should share one row:\n%s", page)
	}
	if strings.Contains(page, "- Unlisted AI endpoint api.alpha-llm") {
		t.Errorf("a grouped host is listed again on its own")
	}
	if !strings.Contains(page, "- Unlisted AI endpoint api.delta-llm.example.org (client call in `src/one.py`)") {
		t.Errorf("a host alone in its file keeps its own row:\n%s", page)
	}
}

// F2 + F5: every Markdown header names the scanner and rules version, and
// evidence links to the line at the scanned commit on GitHub.
func TestV052F2F5HeaderAndLinks(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/app py/llm (v2).py": "import anthropic\nc = anthropic.Anthropic()\nc.messages.create(model=\"claude-sonnet-4-5\", messages=m)\n"})
	inv.ToolVersion = "v9.9.9"
	pages := func() (string, string) {
		var a, b bytes.Buffer
		if err := WritePage(&a, inv); err != nil {
			t.Fatal(err)
		}
		if err := WriteQuestionnaire(&b, inv); err != nil {
			t.Fatal(err)
		}
		return a.String(), b.String()
	}
	page, qa := pages()
	for _, s := range []string{page, qa} {
		if !strings.Contains(s, "> Generated by `diasso-scan` v9.9.9 (rules version "+strconv.Itoa(RulesVersion)+") from source code") {
			t.Errorf("header without versions:\n%s", s[:min(len(s), 400)])
		}
		if strings.Contains(s, "](https://") {
			t.Errorf("a local scan has no links")
		}
	}

	inv.Repo, inv.Commit = "github.com/acme/notes", "0123456789abcdef0123456789abcdef01234567"
	page, qa = pages()
	want := "- [`src/app py/llm (v2).py:2`](https://github.com/acme/notes/blob/0123456789abcdef0123456789abcdef01234567/src/app%20py/llm%20%28v2%29.py#L2) `Anthropic()`"
	if !strings.Contains(page, want) || !strings.Contains(qa, "](https://github.com/acme/notes/blob/") {
		t.Errorf("evidence should link to the line at the commit, want %q in:\n%s", want, page)
	}
	for _, c := range []struct{ repo, commit string }{
		{"gitlab.com/acme/notes", inv.Commit}, // unknown host shape
		{"acme/notes", inv.Commit},            // no host
		{"github.com/acme/notes", ""},         // no commit
		{"github.com/acme/notes", "main"},     // a branch, not a sha
		{"github.com/acme/../x", inv.Commit},  // not owner/name
	} {
		inv.Repo, inv.Commit = c.repo, c.commit
		if page, _ = pages(); strings.Contains(page, "](https://") {
			t.Errorf("%s @ %q: evidence should stay plain", c.repo, c.commit)
		}
	}
}

// F3 regression (hermes-agent): a vendor's own host in a file with no AI use
// does not make that file AI-related, so its other hosts stay out.
func TestV052F3VendorHostKeepsGate(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"plugins/line/adapter.py": "import requests\n\n" +
		"LINE_PUSH_URL = \"https://api.line.me/v2/bot/message/push\"\n\n" +
		"def push(to, msgs):\n    return requests.post(LINE_PUSH_URL, json={\"to\": to, \"messages\": msgs})\n\n" +
		"def guide():\n    return requests.get(\"https://platform.nousresearch.com/guide/line\")\n"})
	for _, p := range inv.Providers {
		if strings.HasPrefix(p.ID, "endpoint:") {
			t.Errorf("non-AI file listed %s", p.Name)
		}
	}
}
