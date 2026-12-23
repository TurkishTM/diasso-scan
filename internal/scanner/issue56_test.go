package scanner

import "testing"

// #56 (langchain-ai/langchain-nextjs-template@b581b94): LangChain's
// SupabaseVectorStore stores the document chunks and embeddings in Supabase.
// There was no Supabase row.
func TestIssue56SupabaseVectorStore(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"app/api/chat/retrieval/route.ts": "import { createClient } from \"@supabase/supabase-js\";\n" +
			"import { SupabaseVectorStore } from \"@langchain/community/vectorstores/supabase\";\n\n" +
			"const client = createClient(process.env.SUPABASE_URL!, process.env.SUPABASE_PRIVATE_KEY!);\n" +
			"const vectorstore = new SupabaseVectorStore(new OpenAIEmbeddings(), {\n  client,\n  tableName: \"documents\",\n  queryName: \"match_documents\",\n});\n",
		"ingest.py": "from langchain_community.vectorstores import SupabaseVectorStore\n\n" +
			"store = SupabaseVectorStore.from_documents(docs, embeddings, client=supabase, table_name=\"documents\")\n",
	})
	wantTiers(t, inv, map[string]string{"supabase": TierCalled})

	// A plain Supabase client (auth, tables) is the app's database, not an AI vendor.
	inv, _ = scanTree(t, map[string]string{"lib/db.ts": "import { createClient } from \"@supabase/supabase-js\";\n" +
		"export const supabase = createClient(process.env.SUPABASE_URL!, process.env.SUPABASE_ANON_KEY!);\n"})
	if got := tierOf(inv, "supabase"); got != "" {
		t.Errorf("plain client: supabase tier = %q, want absent", got)
	}
}
