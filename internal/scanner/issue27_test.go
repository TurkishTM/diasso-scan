package scanner

import "testing"

// #27: Deno code (Supabase Edge Functions) imports npm packages as
// "npm:<name>@<version>". The specifier was read as a package called
// "npm:ai@4", so a file like the one below reported nothing.
func TestIssue27DenoNpmSpecifiers(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"supabase/functions/chat/index.ts": "" +
		"import { generateText } from \"npm:ai@4\";\n" +
		"import { groq } from \"npm:@ai-sdk/groq@1\";\n\n" +
		"const { text } = await generateText({ model: groq(\"llama-3.3-70b-versatile\"), prompt: \"hi\" });\n" +
		"console.log(text);\n"})
	wantTiers(t, inv, map[string]string{"groq": TierCalled, "vercel-ai-sdk": TierMentioned})

	inv, _ = scanTree(t, map[string]string{"supabase/functions/ask/index.ts": "" +
		"import OpenAI from \"npm:openai@4\";\n" +
		"const client = new OpenAI({ apiKey: Deno.env.get(\"OPENAI_API_KEY\") });\n" +
		"const r = await client.chat.completions.create({ model: \"gpt-4o-mini\", messages });\n"})
	if callRow(inv, "supabase/functions/ask/index.ts", 3) == nil {
		t.Error("chat.completions.create on an npm:openai@4 client: no call row")
	}
	wantTiers(t, inv, map[string]string{"openai": TierCalled})

	// A package outside the table stays nothing, and a jsr: specifier is not read.
	inv, _ = scanTree(t, map[string]string{"supabase/functions/pad/index.ts": "" +
		"import leftPad from \"npm:left-pad@1\";\n" +
		"import { serve } from \"jsr:@std/http@1\";\n" +
		"serve(() => new Response(leftPad(\"x\", 3)));\n"})
	if len(inv.Providers) != 0 {
		t.Errorf("npm:left-pad@1 gave providers %v, want none", providerIDs(inv))
	}

	for spec, want := range map[string]string{
		"npm:@ai-sdk/groq@1": "@ai-sdk/groq", "npm:openai@^5.12.2": "openai", "npm:openai@4/resources": "openai",
		"npm:@ai-sdk/groq": "@ai-sdk/groq", "@ai-sdk/groq": "@ai-sdk/groq", "ai/rsc": "ai", "jsr:@std/http@1": "jsr:@std",
	} {
		if got := npmPkg(spec); got != want {
			t.Errorf("npmPkg(%q) = %q, want %q", spec, got, want)
		}
	}
}
