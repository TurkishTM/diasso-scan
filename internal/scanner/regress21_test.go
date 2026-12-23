package scanner

import "testing"

// #20: a static method on a vector store's class builds the same client its
// constructor does. Flowise builds Astra DB with
// AstraDBVectorStore.fromExistingIndex(...) and .fromDocuments(...), and Milvus
// with Milvus.fromExistingCollection(...), and both were reported as "to
// confirm" with no client call, because the call rule stopped at the class name
// followed by "(" and never allowed ".method(" after it.
func TestStaticMethodOnVectorStoreClass(t *testing.T) {
	cases := map[string]struct {
		id, file, src string
	}{
		"astra fromExistingIndex": {"astra", "packages/components/nodes/vectorstores/Astra/Astra.ts",
			"import { AstraDBVectorStore } from '@langchain/community/vectorstores/astradb'\n" +
				"const store = await AstraDBVectorStore.fromExistingIndex(embeddings, astraConfig)\n"},
		"astra fromDocuments": {"astra", "src/store.ts",
			"import { AstraDBVectorStore } from '@langchain/community/vectorstores/astradb'\n" +
				"await AstraDBVectorStore.fromDocuments(docs, embeddings, config)\n"},
		"astra constructor": {"astra", "src/store.ts",
			"import { AstraDBVectorStore } from '@langchain/community/vectorstores/astradb'\n" +
				"const store = new AstraDBVectorStore(embeddings, config)\n"},
		"astra python classmethod": {"astra", "store.py",
			"from langchain_astradb import AstraDBVectorStore\n" +
				"store = AstraDBVectorStore.from_existing_index(embedding=e, collection_name='c')\n"},
		"milvus fromExistingCollection": {"milvus", "packages/components/nodes/vectorstores/Milvus/Milvus.ts",
			"import { Milvus } from 'langchain/vectorstores/milvus'\n" +
				"const store = await Milvus.fromExistingCollection(embeddings, milvusConfig)\n"},
		"milvus constructor": {"milvus", "src/store.ts",
			"import { Milvus } from 'langchain/vectorstores/milvus'\n" +
				"const store = new Milvus(embeddings, config)\n"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{tc.file: tc.src})
			wantTiers(t, inv, map[string]string{tc.id: TierCalled})
		})
	}
}

// The same rule must not turn a mention into a call: an import on its own, and
// a call written inside a comment, stay out of the subprocessor list.
func TestStaticCallRuleStaysOutOfText(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"src/store.ts": "" +
		"import { AstraDBVectorStore } from '@langchain/community/vectorstores/astradb'\n" +
		"const token = process.env.ASTRA_DB_APPLICATION_TOKEN\n" +
		"// const store = await AstraDBVectorStore.fromExistingIndex(embeddings, config)\n"})
	if got := tierOf(inv, "astra"); got != TierMentioned {
		t.Errorf("astra tier = %q for an import and a commented-out call, want %q", got, TierMentioned)
	}

	inv, _ = scanTree(t, map[string]string{"src/notes.ts": "" +
		"// Milvus.fromExistingCollection(embeddings, config)\n"})
	if got := tierOf(inv, "milvus"); got != "" {
		t.Errorf("milvus tier = %q for a comment alone, want no row", got)
	}
}

// PostHog (v0.5.5/v0.5.6): a sent URL ending the line with short templates
// (`${h}` -> x0tmpl) made window start past the end of the line and panic
// with "slice bounds out of range".
func TestWindowTemplatedURLAtLineEnd(t *testing.T) {
	for _, src := range []string{
		"fetch(`https://${h}.openai.azure.com/${p}`",
		"r = requests.post(\"https://api.acme-llm.ai/%s/%s\"",
	} {
		scanFile("a.js", "js", []string{src})
		scanFile("a.py", "py", []string{src})
	}
	if w := window([]string{"ab"}, 0, 5); w != "\n" {
		t.Errorf("window past the line end = %q", w)
	}
}
