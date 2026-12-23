package scanner

import "testing"

// #45 (big-AGI 6ba6e59): a stub request with a placeholder key,
// 'Authorization': 'Token YOUR_API_KEY_FROM_FRONTEND', was the cited
// "called" evidence for Deepgram. A literal placeholder key makes the
// request, or a client built with it and no base URL, a mention.
func TestIssue45PlaceholderKey(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/common/components/speechrecognition/AudioRecorderEngine.ts": "" +
		"async function _transcribeFrontend(audioBlob: Blob): Promise<string> {\n" +
		"  const formData = new FormData();\n" +
		"  const response = await fetch('https://api.deepgram.com/v1/listen?model=nova-2&smart_format=true', {\n" +
		"    method: 'POST',\n" +
		"    body: formData,\n" +
		"    headers: {\n" +
		"      'Authorization': 'Token YOUR_API_KEY_FROM_FRONTEND', // omitted\n" +
		"      'Content-Type': 'audio/webm',\n" +
		"    },\n" +
		"  });\n" +
		"  return (await response.json()).text;\n" +
		"}\n"})
	notCalled(t, inv, "deepgram")

	for name, src := range map[string]string{
		"apiKey unused": "import OpenAI from 'openai'\nconst client = new OpenAI({ apiKey: \"unused\" })\n",
		"apiKey d":      "import OpenAI from 'openai'\nconst client = new OpenAI({ apiKey: 'd' })\n",
		"sk dummy":      "import Anthropic from '@anthropic-ai/sdk'\nconst client = new Anthropic({ apiKey: 'sk-...' })\n",
		"groq your key": "import Groq from 'groq-sdk'\nconst groq = new Groq({ apiKey: '<your-groq-key>' })\n",
	} {
		t.Run(name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"src/stub.ts": src})
			notCalled(t, inv, "openai", "anthropic", "groq")
		})
	}

	// A real key read, or a placeholder only as an env default, still counts;
	// a dummy key with a base URL still goes where the URL points (W1).
	inv, _ = scanTree(t, map[string]string{"src/real.ts": "" +
		"const r = await fetch('https://api.deepgram.com/v1/listen', { method: 'POST', headers: { Authorization: `Token ${process.env.DEEPGRAM_API_KEY}` }, body })\n"})
	wantTiers(t, inv, map[string]string{"deepgram": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app/llm.py": "" +
		"import os\nfrom openai import OpenAI\n" +
		"client = OpenAI(api_key=os.environ.get(\"OPENAI_API_KEY\", \"your-key\"))\n"})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
	inv, _ = scanTree(t, map[string]string{"app/llm.py": "" +
		"from openai import OpenAI\n" +
		"client = OpenAI(base_url=\"https://api.groq.com/openai/v1\", api_key=\"unused\")\n"})
	wantTiers(t, inv, map[string]string{"groq": TierCalled})
}
