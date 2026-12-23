package scanner

import "testing"

// #62 (langchain4j-examples@5926397): LangChain4j embedding store and web
// search engine builders send data to the service, like the model builders.
// Only always-hosted services count; a self-hostable store (Qdrant) does not.
func TestIssue62LangChain4jStoresAndSearch(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"pinecone-example/src/main/java/PineconeEmbeddingStoreExample.java": "import dev.langchain4j.store.embedding.pinecone.PineconeEmbeddingStore;\n\n" +
			"class PineconeEmbeddingStoreExample {\n  public static void main(String[] args) {\n" +
			"    EmbeddingStore<TextSegment> embeddingStore = PineconeEmbeddingStore.builder()\n" +
			"        .apiKey(System.getenv(\"PINECONE_API_KEY\"))\n        .build();\n  }\n}\n",
		"rag-examples/src/main/java/WebSearch.java": "import dev.langchain4j.web.search.tavily.TavilyWebSearchEngine;\n\n" +
			"class WebSearch {\n  WebSearchEngine webSearchEngine = TavilyWebSearchEngine.builder()\n" +
			"      .apiKey(System.getenv(\"TAVILY_API_KEY\"))\n      .build();\n}\n",
		"azure-example/src/main/java/AzureSearch.java": "import dev.langchain4j.store.embedding.azure.search.AzureAiSearchEmbeddingStore;\n" +
			"import dev.langchain4j.web.search.searchapi.SearchApiWebSearchEngine;\n\n" +
			"class AzureSearch {\n  EmbeddingStore<TextSegment> s = AzureAiSearchEmbeddingStore.builder()\n      .endpoint(System.getenv(\"AZURE_SEARCH_ENDPOINT\"))\n      .build();\n" +
			"  WebSearchEngine w = SearchApiWebSearchEngine.builder()\n      .apiKey(System.getenv(\"SEARCHAPI_API_KEY\"))\n      .build();\n}\n",
		"qdrant-example/src/main/java/QdrantExample.java": "import dev.langchain4j.store.embedding.qdrant.QdrantEmbeddingStore;\n\n" +
			"class QdrantExample {\n  EmbeddingStore<TextSegment> s = QdrantEmbeddingStore.builder()\n      .host(\"localhost\").port(6334)\n      .build();\n}\n",
	})
	wantTiers(t, inv, map[string]string{"pinecone": TierCalled, "tavily": TierCalled, "azure-search": TierCalled, "searchapi": TierCalled})
	notCalled(t, inv, "qdrant")
}
