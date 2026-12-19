package aiinv

import (
	"regexp"
	"strings"
)

// provider is one AI vendor (or a local framework) and the code signals that
// point at it. Every signal is a literal name: an import, a package, an env var
// name, a host pattern or a vendor-specific constructor.
type provider struct {
	ID, Name, Kind string   // Kind: llm | web | vector-db | observability | framework | self-hosted
	Py             []string // python module prefixes (pip names are derived from these)
	Pip            []string // extra pip distribution names
	NPM            []string // exact npm package names
	Go             []string // go import path prefixes
	Env            []string // env var names
	Hosts          []string // anchored host regexes; group 1 (optional) is a region
	Web            []string // consumer / web-app hosts: count only where used as a request URL, never as a mention
	Calls          []string // vendor-specific constructors/calls
	Note           string
	Local          bool // runs inside your own infrastructure (a database extension): never a subprocessor
}

// RulesVersion is the version of the detection rules, written into every
// inventory. Bump it in any release that changes what a rule detects or how
// a finding is credited: --diff uses it to tell a rule change from a code
// change. 1 = v0.2.0 (inventories before v0.2.0 carry no version).
const RulesVersion = 1

// ponytail: a static table, not a plugin system. Adding a vendor = one entry
// here (+ a model family below if it has proprietary model ids).
var providers = []provider{
	{ID: "openai", Name: "OpenAI", Kind: "llm",
		Py:    []string{"openai", "langchain_openai", "llama_index.llms.openai", "llama_index.embeddings.openai"},
		NPM:   []string{"openai", "@langchain/openai", "@ai-sdk/openai"},
		Go:    []string{"github.com/openai/openai-go", "github.com/sashabaranov/go-openai", "github.com/tmc/langchaingo/llms/openai"},
		Env:   []string{"OPENAI_API_KEY", "OPENAI_ORG_ID", "OPENAI_ORGANIZATION", "OPENAI_PROJECT_ID"},
		Hosts: []string{`(?:(eu|us)\.)?api\.openai\.com`}, Web: []string{`chat\.openai\.com`, `chatgpt\.com`}}, // constructors: carrierCtorRe (they may point elsewhere)
	{ID: "azure-openai", Name: "Azure OpenAI / Azure AI Foundry", Kind: "llm",
		Py:    []string{"azure.ai.inference", "azure.ai.openai", "azure.ai.projects", "azure.ai.agents", "llama_index.llms.azure_openai", "llama_index.embeddings.azure_openai", "llama_index.llms.azure_inference", "llama_index.embeddings.azure_inference", "langchain_azure_ai"},
		NPM:   []string{"@azure/openai", "@ai-sdk/azure", "@azure-rest/ai-inference", "@azure/ai-projects", "@azure/ai-agents"},
		Go:    []string{"github.com/Azure/azure-sdk-for-go/sdk/ai/azopenai", "github.com/openai/openai-go/azure"},
		Env:   []string{"AZURE_OPENAI_API_KEY", "AZURE_OPENAI_ENDPOINT", "AZURE_OPENAI_DEPLOYMENT", "AZURE_OPENAI_DEPLOYMENT_NAME"},
		Hosts: []string{`[a-z0-9-]+\.openai\.azure\.com`, `[a-z0-9-]+\.services\.ai\.azure\.com`, `[a-z0-9-]+\.cognitiveservices\.azure\.com`},
		Calls: []string{`\b(?:Async)?AzureOpenAI\(`, `\bAzureChatOpenAI\(`, `\b(?:openai\.)?DefaultAzureConfig\(`, `\bAzureOpenAIEmbeddings\(`, `\bcreateAzure\(`, `\bAzureAI(?:Embeddings|ChatCompletions)Model\(`}},
	{ID: "anthropic", Name: "Anthropic", Kind: "llm",
		Py:    []string{"anthropic", "langchain_anthropic", "llama_index.llms.anthropic"},
		NPM:   []string{"@anthropic-ai/sdk", "@langchain/anthropic", "@ai-sdk/anthropic"},
		Go:    []string{"github.com/anthropics/anthropic-sdk-go", "github.com/liushuangls/go-anthropic"},
		Env:   []string{"ANTHROPIC_API_KEY"},
		Hosts: []string{`api\.anthropic\.com`}, Web: []string{`claude\.ai`}},
	{ID: "google-gemini", Name: "Google Gemini API", Kind: "llm",
		Py:    []string{"google.genai", "google.generativeai", "langchain_google_genai", "llama_index.llms.gemini", "llama_index.llms.google_genai"},
		NPM:   []string{"@google/genai", "@google/generative-ai", "@langchain/google-genai", "@ai-sdk/google"},
		Go:    []string{"google.golang.org/genai", "github.com/google/generative-ai-go"},
		Env:   []string{"GEMINI_API_KEY", "GOOGLE_GENERATIVE_AI_API_KEY"},
		Hosts: []string{`generativelanguage\.googleapis\.com`},
		Calls: []string{`\bChatGoogleGenerativeAI\(`}},
	{ID: "google-vertex", Name: "Google Vertex AI", Kind: "llm",
		Py:    []string{"vertexai", "google.cloud.aiplatform", "langchain_google_vertexai", "llama_index.llms.vertex"},
		NPM:   []string{"@google-cloud/vertexai", "@google-cloud/aiplatform", "@langchain/google-vertexai", "@ai-sdk/google-vertex"},
		Go:    []string{"cloud.google.com/go/vertexai", "cloud.google.com/go/aiplatform"},
		Env:   []string{"GOOGLE_GENAI_USE_VERTEXAI"},
		Hosts: []string{`(?:([a-z]+-[a-z]+\d+)-)?aiplatform\.googleapis\.com`},
		Calls: []string{`\bvertexai\s*=\s*True\b`, `\bvertexai\s*:\s*true\b`, `\bChatVertexAI\(`, `\b(?:Async)?AnthropicVertex\(`, `\bcreateVertex\(`, `\bVertexAIConfig\(`}},
	{ID: "bedrock", Name: "Amazon Bedrock", Kind: "llm",
		Py:  []string{"langchain_aws", "llama_index.llms.bedrock", "llama_index.llms.bedrock_converse"},
		NPM: []string{"@aws-sdk/client-bedrock-runtime", "@aws-sdk/client-bedrock-agent-runtime", "@ai-sdk/amazon-bedrock"},
		Go:  []string{"github.com/aws/aws-sdk-go-v2/service/bedrockruntime", "github.com/aws/aws-sdk-go-v2/service/bedrockagentruntime"},
		Env: []string{"AWS_BEARER_TOKEN_BEDROCK"},
		// x0tmpl: a templated region (`bedrock-runtime.${region}.amazonaws.com`).
		Hosts: []string{`bedrock(?:-agent)?-runtime(?:-fips)?\.(?:([a-z]{2}(?:-[a-z]+)+-\d)|x0tmpl)\.amazonaws\.com`, `bedrock-mantle\.(?:([a-z]{2}(?:-[a-z]+)+-\d)|x0tmpl)\.api\.aws`},
		Calls: []string{`\bclient\(\s*(?:service_name\s*=\s*)?["']bedrock(?:-runtime|-agent-runtime)?["']`, `\bChatBedrock(?:Converse)?\(`, `\bBedrockEmbeddings\(`, `\b(?:Async)?AnthropicBedrock\(`, `\bcreateAmazonBedrock\(`, `\bBedrockRuntimeClient\(`}},
	{ID: "cohere", Name: "Cohere", Kind: "llm",
		Py: []string{"cohere", "langchain_cohere"}, NPM: []string{"cohere-ai", "@langchain/cohere", "@ai-sdk/cohere"},
		Go: []string{"github.com/cohere-ai/cohere-go"}, Env: []string{"COHERE_API_KEY", "CO_API_KEY"},
		Hosts: []string{`api\.cohere\.(?:ai|com)`}, Calls: []string{`\bChatCohere\(`, `\bCohereEmbeddings\(`}},
	{ID: "mistral", Name: "Mistral AI", Kind: "llm",
		Py: []string{"mistralai", "langchain_mistralai"}, NPM: []string{"@mistralai/mistralai", "@langchain/mistralai", "@ai-sdk/mistral"},
		Env: []string{"MISTRAL_API_KEY"}, Hosts: []string{`api\.mistral\.ai`}, Calls: []string{`\bChatMistralAI\(`}},
	{ID: "groq", Name: "Groq", Kind: "llm",
		Py: []string{"groq", "langchain_groq"}, NPM: []string{"groq-sdk", "@langchain/groq", "@ai-sdk/groq"},
		Env: []string{"GROQ_API_KEY"}, Hosts: []string{`api\.groq\.com`}, Calls: []string{`\bChatGroq\(`}},
	{ID: "together", Name: "Together AI", Kind: "llm",
		Py: []string{"together", "langchain_together"}, NPM: []string{"together-ai", "@ai-sdk/togetherai"},
		Env: []string{"TOGETHER_API_KEY", "TOGETHER_AI_API_KEY"}, Hosts: []string{`api\.together\.(?:xyz|ai)`}, Calls: []string{`\bChatTogether\(`}},
	{ID: "fireworks", Name: "Fireworks AI", Kind: "llm",
		Py: []string{"fireworks", "langchain_fireworks"}, Pip: []string{"fireworks-ai"}, NPM: []string{"@ai-sdk/fireworks"},
		Env: []string{"FIREWORKS_API_KEY"}, Hosts: []string{`api\.fireworks\.ai`}, Calls: []string{`\bChatFireworks\(`}},
	{ID: "vercel-ai-gateway", Name: "Vercel AI Gateway", Kind: "llm",
		// gateway( / createGateway( count only when imported from "ai" or
		// @ai-sdk/gateway in the same file (sdkNames): "gateway" is a common name.
		NPM: []string{"@ai-sdk/gateway"}, Env: []string{"AI_GATEWAY_API_KEY"}, Hosts: []string{`ai-gateway\.vercel\.sh`},
		Note: "Gateway: forwards prompts to the upstream model vendor it routes to."},
	{ID: "openrouter", Name: "OpenRouter", Kind: "llm",
		NPM: []string{"@openrouter/ai-sdk-provider"}, Env: []string{"OPENROUTER_API_KEY"}, Hosts: []string{`openrouter\.ai`},
		Note: "Gateway: forwards prompts to the upstream model vendor it routes to."},
	{ID: "replicate", Name: "Replicate", Kind: "llm",
		Py: []string{"replicate"}, NPM: []string{"replicate"}, Go: []string{"github.com/replicate/replicate-go"},
		Env: []string{"REPLICATE_API_TOKEN"}, Hosts: []string{`api\.replicate\.com`}},
	{ID: "huggingface", Name: "Hugging Face Inference", Kind: "llm",
		NPM: []string{"@huggingface/inference"}, Env: []string{"HUGGINGFACEHUB_API_TOKEN"},
		Hosts: []string{`api-inference\.huggingface\.co`, `router\.huggingface\.co`, `[a-z0-9.-]+\.endpoints\.huggingface\.cloud`},
		Calls: []string{`\b(?:Async)?InferenceClient\(`, `\bHuggingFaceEndpoint\(`, `\bHuggingFaceInferenceAPIEmbeddings\(`, `\bChatHuggingFace\(`}},
	{ID: "deepseek", Name: "DeepSeek", Kind: "llm",
		Py: []string{"langchain_deepseek"}, NPM: []string{"@ai-sdk/deepseek"}, Env: []string{"DEEPSEEK_API_KEY"}, Hosts: []string{`api\.deepseek\.com`}, Web: []string{`chat\.deepseek\.com`},
		Calls: []string{`\bChatDeepSeek\(`}},
	{ID: "xai", Name: "xAI", Kind: "llm",
		Py: []string{"xai_sdk", "langchain_xai"}, NPM: []string{"@ai-sdk/xai"}, Env: []string{"XAI_API_KEY"}, Hosts: []string{`api\.x\.ai`},
		Calls: []string{`\bChatXAI\(`}},
	{ID: "perplexity", Name: "Perplexity", Kind: "llm",
		Py: []string{"langchain_perplexity"}, NPM: []string{"@ai-sdk/perplexity"}, Env: []string{"PERPLEXITY_API_KEY", "PPLX_API_KEY"}, Hosts: []string{`api\.perplexity\.ai`},
		Calls: []string{`\bChatPerplexity\(`}},
	{ID: "voyage", Name: "Voyage AI", Kind: "llm",
		Py: []string{"voyageai", "langchain_voyageai"}, NPM: []string{"voyageai"}, Env: []string{"VOYAGE_API_KEY"}, Hosts: []string{`api\.voyageai\.com`}},
	// OpenAI-compatible hosts: an OpenAI / Anthropic SDK pointed at one of these
	// sends data to that vendor, not to OpenAI (see carrierCtorRe).
	{ID: "moonshot", Name: "Moonshot AI (Kimi)", Kind: "llm", Env: []string{"MOONSHOT_API_KEY"}, Hosts: []string{`api\.moonshot\.(?:ai|cn)`}, Web: []string{`kimi\.moonshot\.cn`, `(?:www\.)?kimi\.com`}},
	{ID: "dashscope", Name: "Alibaba Cloud Model Studio (DashScope / Qwen)", Kind: "llm",
		Py: []string{"dashscope"}, Env: []string{"DASHSCOPE_API_KEY"}, Hosts: []string{`dashscope(?:-intl|-us)?\.aliyuncs\.com`}, Calls: []string{`\bChatTongyi\(`}},
	{ID: "minimax", Name: "MiniMax", Kind: "llm", Env: []string{"MINIMAX_API_KEY"}, Hosts: []string{`api\.minimaxi?\.(?:io|com|chat)`}},
	{ID: "nebius", Name: "Nebius AI Studio", Kind: "llm", Env: []string{"NEBIUS_API_KEY"}, Hosts: []string{`api\.(?:studio|tokenfactory)\.nebius\.(?:ai|com)`}},
	{ID: "siliconflow", Name: "SiliconFlow", Kind: "llm", Env: []string{"SILICONFLOW_API_KEY"}, Hosts: []string{`api\.siliconflow\.(?:cn|com)`}},
	{ID: "zhipu", Name: "Zhipu AI / Z.ai (GLM)", Kind: "llm", Py: []string{"zhipuai"}, Env: []string{"ZHIPUAI_API_KEY"}, Hosts: []string{`open\.bigmodel\.cn`, `api\.z\.ai`}, Web: []string{`chatglm\.cn`}},
	{ID: "baichuan", Name: "Baichuan", Kind: "llm", Hosts: []string{`api\.baichuan-ai\.com`}},
	{ID: "cerebras", Name: "Cerebras", Kind: "llm", Py: []string{"cerebras.cloud", "langchain_cerebras"}, NPM: []string{"@ai-sdk/cerebras", "@cerebras/cerebras_cloud_sdk"},
		Env: []string{"CEREBRAS_API_KEY"}, Hosts: []string{`api\.cerebras\.ai`}, Calls: []string{`\bChatCerebras\(`}},
	{ID: "sambanova", Name: "SambaNova Cloud", Kind: "llm", Py: []string{"langchain_sambanova"}, Env: []string{"SAMBANOVA_API_KEY"},
		Hosts: []string{`api\.sambanova\.ai`}, Calls: []string{`\bChatSambaNova\w*\(`}},
	{ID: "deepinfra", Name: "DeepInfra", Kind: "llm", NPM: []string{"@ai-sdk/deepinfra"}, Env: []string{"DEEPINFRA_API_KEY", "DEEPINFRA_API_TOKEN"},
		Hosts: []string{`api\.deepinfra\.com`}, Calls: []string{`\bChatDeepInfra\(`}},
	{ID: "novita", Name: "Novita AI", Kind: "llm", Env: []string{"NOVITA_API_KEY"}, Hosts: []string{`api\.novita\.ai`}},
	{ID: "hyperbolic", Name: "Hyperbolic", Kind: "llm", Env: []string{"HYPERBOLIC_API_KEY"}, Hosts: []string{`api\.hyperbolic\.xyz`}},
	{ID: "aimlapi", Name: "AI/ML API", Kind: "llm", Env: []string{"AIMLAPI_API_KEY"}, Hosts: []string{`api\.aimlapi\.com`}},
	{ID: "atlascloud", Name: "Atlas Cloud", Kind: "llm", Env: []string{"ATLASCLOUD_API_KEY"}, Hosts: []string{`api\.atlascloud\.ai`}},
	{ID: "avian", Name: "Avian", Kind: "llm", Env: []string{"AVIAN_API_KEY"}, Hosts: []string{`api\.avian\.io`}},
	{ID: "forge", Name: "Forge (TensorBlock)", Kind: "llm", Env: []string{"FORGE_API_KEY"}, Hosts: []string{`api\.forge\.tensorblock\.co`}},
	{ID: "gigachat", Name: "GigaChat (Sber)", Kind: "llm", Py: []string{"gigachat", "langchain_gigachat"}, Env: []string{"GIGACHAT_CREDENTIALS"},
		Hosts: []string{`gigachat\.devices\.sberbank\.ru`}, Calls: []string{`\bGigaChat(?:Embeddings)?\(`}},
	{ID: "netmind", Name: "NetMind", Kind: "llm", Py: []string{"langchain_netmind"}, Env: []string{"NETMIND_API_KEY"},
		Hosts: []string{`api\.netmind\.ai`}, Calls: []string{`\bChatNetmind\(`, `\bNetmindEmbeddings\(`}},
	{ID: "nomic", Name: "Nomic", Kind: "llm", Py: []string{"nomic", "langchain_nomic"}, Env: []string{"NOMIC_API_KEY"},
		Hosts: []string{`api-atlas\.nomic\.ai`}, Calls: []string{`\bNomicEmbeddings\(`}},
	{ID: "nvidia", Name: "NVIDIA API Catalog (NIM)", Kind: "llm", Py: []string{"langchain_nvidia_ai_endpoints"}, Env: []string{"NVIDIA_API_KEY"},
		Hosts: []string{`(?:integrate|ai)\.api\.nvidia\.com`}, Calls: []string{`\bChatNVIDIA\(`, `\bNVIDIAEmbeddings\(`}},
	{ID: "ai21", Name: "AI21 Labs", Kind: "llm", Py: []string{"ai21", "langchain_ai21"}, Env: []string{"AI21_API_KEY"},
		Hosts: []string{`api\.ai21\.com`}, Calls: []string{`\bChatAI21\(`}},
	{ID: "github-models", Name: "GitHub Models", Kind: "llm", Hosts: []string{`models\.github\.ai`, `models\.inference\.ai\.azure\.com`}},
	{ID: "runpod", Name: "RunPod", Kind: "llm", Env: []string{"RUNPOD_API_KEY"}, Hosts: []string{`api\.runpod\.ai`}},
	// AI services that are not chat LLMs but receive customer content.
	{ID: "llamacloud", Name: "LlamaCloud (LlamaParse / LlamaExtract / LlamaCloud Index)", Kind: "llm",
		Py:  []string{"llama_cloud", "llama_cloud_services", "llama_parse", "llama_index.indices.managed.llama_cloud"},
		NPM: []string{"llama-cloud-services", "@llamaindex/cloud", "llama-parse"}, Env: []string{"LLAMA_CLOUD_API_KEY"},
		Hosts: []string{`api\.cloud(?:\.(eu))?\.llamaindex\.ai`}, Calls: []string{`\bLlamaParse\(`, `\bLlamaExtract\(`, `\bLlamaCloudIndex[.(]`},
		Note: "Hosted by LlamaIndex, Inc.: receives the documents you parse, extract or index."},
	{ID: "elevenlabs", Name: "ElevenLabs", Kind: "llm", Py: []string{"elevenlabs"}, NPM: []string{"elevenlabs", "@elevenlabs/elevenlabs-js"},
		Env: []string{"ELEVENLABS_API_KEY", "ELEVEN_API_KEY"}, Hosts: []string{`api\.(?:(eu|us)\.residency\.)?elevenlabs\.io`}, Calls: []string{`\b(?:Async)?ElevenLabs\(`}},
	// Web search and page-reading APIs an AI feature calls as tools: they receive
	// model-written queries and page addresses (dry-run 2: Khoj research mode).
	{ID: "serper", Name: "Serper (Google search API)", Kind: "web",
		Env: []string{"SERPER_API_KEY", "SERPER_DEV_API_KEY"}, Hosts: []string{`(?:google|scrape)\.serper\.dev`},
		Calls: []string{`\bGoogleSerper(?:APIWrapper|Run|Results)\(`}},
	{ID: "serpapi", Name: "SerpAPI (Google search API)", Kind: "web",
		Py: []string{"serpapi"}, Pip: []string{"google-search-results"}, NPM: []string{"serpapi"},
		Env: []string{"SERPAPI_API_KEY", "SERP_API_KEY"}, Hosts: []string{`serpapi\.com`},
		Calls: []string{`\bSerpAPIWrapper\(`}},
	// The Custom Search JSON API is www.googleapis.com/customsearch/... (see
	// pathVendor): the shared googleapis.com host alone names no vendor.
	{ID: "google-pse", Name: "Google Programmable Search (Custom Search JSON API)", Kind: "web",
		Env: []string{"GOOGLE_CSE_ID"}, Hosts: []string{`customsearch\.googleapis\.com`},
		Calls: []string{`\bGoogleSearch(?:APIWrapper|Run|Results)\(`}},
	{ID: "firecrawl", Name: "Firecrawl", Kind: "web",
		Py: []string{"firecrawl"}, Pip: []string{"firecrawl-py"}, NPM: []string{"@mendable/firecrawl-js", "firecrawl"}, Go: []string{"github.com/mendableai/firecrawl-go"},
		Env: []string{"FIRECRAWL_API_KEY"}, Hosts: []string{`api\.firecrawl\.dev`},
		Calls: []string{`\b(?:Async)?Firecrawl(?:App)?\(`, `\bFireCrawlLoader\(`}},
	{ID: "azure-docintel", Name: "Azure AI Document Intelligence", Kind: "llm",
		Py: []string{"azure.ai.documentintelligence", "azure.ai.formrecognizer"}, NPM: []string{"@azure-rest/ai-document-intelligence", "@azure/ai-form-recognizer"},
		Calls: []string{`\bDocument(?:Intelligence|Analysis)Client\(`}},
	{ID: "azure-vision", Name: "Azure AI Vision", Kind: "llm",
		Py: []string{"azure.ai.vision"}, Pip: []string{"azure-ai-vision-imageanalysis"}, NPM: []string{"@azure-rest/ai-vision-image-analysis"}, Calls: []string{`\bImageAnalysisClient\(`}},

	{ID: "pinecone", Name: "Pinecone", Kind: "vector-db",
		Py: []string{"pinecone", "langchain_pinecone", "llama_index.vector_stores.pinecone"}, Pip: []string{"pinecone-client"},
		NPM: []string{"@pinecone-database/pinecone", "@langchain/pinecone"}, Go: []string{"github.com/pinecone-io/go-pinecone"},
		Env: []string{"PINECONE_API_KEY"}, Hosts: []string{`[a-z0-9.-]+\.pinecone\.io`}},
	{ID: "weaviate", Name: "Weaviate", Kind: "vector-db",
		Py: []string{"weaviate", "langchain_weaviate"}, Pip: []string{"weaviate-client"}, NPM: []string{"weaviate-client", "weaviate-ts-client"},
		Go: []string{"github.com/weaviate/weaviate-go-client"}, Env: []string{"WEAVIATE_API_KEY"},
		Hosts: []string{`[a-z0-9.-]+\.weaviate\.(?:network|cloud)`},
		Note:  "Can be self-hosted: a subprocessor only if you use Weaviate Cloud."},
	{ID: "qdrant", Name: "Qdrant", Kind: "vector-db",
		Py: []string{"qdrant_client", "langchain_qdrant"}, NPM: []string{"@qdrant/js-client-rest", "@qdrant/qdrant-js"},
		Go: []string{"github.com/qdrant/go-client"}, Env: []string{"QDRANT_API_KEY"},
		Hosts: []string{`[a-z0-9.-]+\.cloud\.qdrant\.io`},
		Note:  "Can be self-hosted: a subprocessor only if you use Qdrant Cloud."},
	{ID: "chroma-cloud", Name: "Chroma Cloud", Kind: "vector-db",
		Env: []string{"CHROMA_API_KEY"}, Hosts: []string{`api\.trychroma\.com`}},
	{ID: "milvus", Name: "Milvus / Zilliz Cloud", Kind: "vector-db",
		Py: []string{"pymilvus", "langchain_milvus", "llama_index.vector_stores.milvus"}, NPM: []string{"@zilliz/milvus2-sdk-node"},
		Go: []string{"github.com/milvus-io/milvus-sdk-go", "github.com/milvus-io/milvus/client"}, Env: []string{"MILVUS_URI", "MILVUS_TOKEN", "ZILLIZ_URI", "ZILLIZ_TOKEN", "ZILLIZ_CLOUD_URI", "ZILLIZ_CLOUD_API_KEY"},
		Hosts: []string{`[a-z0-9.-]+\.zillizcloud\.com`, `[a-z0-9.-]+\.cloud\.zilliz\.com`, `[a-z0-9.-]+\.zilliz\.com\.cn`},
		Calls: []string{`\bMilvusClient\(`, `\b(?:Milvus|Zilliz)(?:VectorStore)?\(`},
		Note:  "Can be self-hosted: a subprocessor only if you use Zilliz Cloud."},

	// pgvector is a Postgres extension: embeddings stay in your own database
	// (bench Q2). Listed under AI-18, never as a subprocessor.
	{ID: "pgvector", Name: "pgvector (Postgres extension)", Kind: "vector-db", Local: true,
		Py: []string{"pgvector", "langchain_postgres", "llama_index.vector_stores.postgres"}, NPM: []string{"pgvector"}, Go: []string{"github.com/pgvector/pgvector-go"},
		Calls: []string{`\bPGVector(?:Store)?(?:\.from_\w+)?\(`, `(?i)\bCREATE\s+EXTENSION\s+(?:IF\s+NOT\s+EXISTS\s+)?"?vector\b`},
		Note:  "Runs inside your own Postgres: a subprocessor only through whoever hosts that database."},

	{ID: "langsmith", Name: "LangSmith", Kind: "observability",
		Py: []string{"langsmith"}, NPM: []string{"langsmith"},
		Env:   []string{"LANGCHAIN_API_KEY", "LANGSMITH_API_KEY", "LANGCHAIN_TRACING_V2", "LANGSMITH_TRACING"},
		Hosts: []string{`(?:(eu)\.)?(?:api\.)?smith\.langchain\.com`},
		Note:  "Tracing: receives prompts and model outputs when tracing is enabled."},
	{ID: "braintrust", Name: "Braintrust", Kind: "observability", Py: []string{"braintrust"}, NPM: []string{"braintrust"},
		Env: []string{"BRAINTRUST_API_KEY"}, Hosts: []string{`api\.braintrust\.dev`},
		Note: "Tracing / evals: receives the prompts and outputs logged to it."},
	{ID: "langfuse", Name: "Langfuse", Kind: "observability",
		Py: []string{"langfuse"}, NPM: []string{"langfuse", "langfuse-node"},
		Env:   []string{"LANGFUSE_PUBLIC_KEY", "LANGFUSE_SECRET_KEY"},
		Hosts: []string{`(?:(us|eu)\.)?cloud\.langfuse\.com`},
		Note:  "Tracing: receives prompts and outputs. Can be self-hosted: a subprocessor only on Langfuse Cloud."},
	{ID: "helicone", Name: "Helicone", Kind: "observability",
		Env: []string{"HELICONE_API_KEY"}, Hosts: []string{`[a-z0-9.-]*helicone\.ai`},
		Note: "Proxy/tracing: receives prompts and outputs."},

	{ID: "langchain", Name: "LangChain", Kind: "framework",
		Py:  []string{"langchain", "langchain_core", "langchain_community", "langgraph"},
		NPM: []string{"langchain", "@langchain/core", "@langchain/community", "@langchain/langgraph"},
		Go:  []string{"github.com/tmc/langchaingo"}},
	{ID: "llamaindex", Name: "LlamaIndex", Kind: "framework",
		Py: []string{"llama_index"}, NPM: []string{"llamaindex"}},
	{ID: "litellm", Name: "LiteLLM", Kind: "framework", Py: []string{"litellm"}},
	{ID: "vercel-ai-sdk", Name: "Vercel AI SDK", Kind: "framework", NPM: []string{"ai"}},
	{ID: "haystack", Name: "Haystack", Kind: "framework", Py: []string{"haystack"}, Pip: []string{"haystack-ai"}},
	{ID: "dspy", Name: "DSPy", Kind: "framework", Py: []string{"dspy"}},
	{ID: "crewai", Name: "CrewAI", Kind: "framework", Py: []string{"crewai"}},
	{ID: "mastra", Name: "Mastra", Kind: "framework", NPM: []string{"@mastra/core", "@mastra/mcp"}},
	// Python module "agents" is matched only with SDK names in the file (agentsPyRe):
	// a local package can be called agents too. Runner.run / run( is the OpenAI call.
	{ID: "openai-agents", Name: "OpenAI Agents SDK", Kind: "framework", Pip: []string{"openai-agents"}, NPM: []string{"@openai/agents", "@openai/agents-openai"}},

	// Self-hosted inference: models run on your own infrastructure, so these are
	// not subprocessors (AI-06).
	{ID: "ollama", Name: "Ollama (self-hosted)", Kind: "self-hosted",
		Py: []string{"ollama", "langchain_ollama"}, NPM: []string{"ollama", "@langchain/ollama", "ollama-ai-provider"},
		Go: []string{"github.com/ollama/ollama/api"}, Env: []string{"OLLAMA_HOST", "OLLAMA_BASE_URL"},
		Calls: []string{`\bChatOllama\(`, `\bOllamaEmbeddings\(`, `\bOllama\(`, `\bollama\.(?:chat|generate|embed|embeddings)\(`, `\bollama/ollama\b`, `(?:localhost|127\.0\.0\.1|ollama):11434\b`}},
	{ID: "vllm", Name: "vLLM (self-hosted)", Kind: "self-hosted", Py: []string{"vllm"}, Calls: []string{`\bvllm/vllm-openai\b`}}, // LLM(model=) counts only when imported from vllm (sdkNames)
	{ID: "tgi", Name: "Text Generation Inference (self-hosted)", Kind: "self-hosted", Calls: []string{`\bhuggingface/text-generation-inference\b`}},
	{ID: "llamacpp", Name: "llama.cpp (self-hosted)", Kind: "self-hosted", Py: []string{"llama_cpp"}, Pip: []string{"llama-cpp-python"}, NPM: []string{"node-llama-cpp"},
		Calls: []string{`\bLlama\(\s*model_path`}},
	{ID: "hf-local", Name: "Hugging Face models run locally", Kind: "self-hosted",
		// langchain_huggingface embeddings / pipelines run locally; its remote
		// classes (ChatHuggingFace, HuggingFaceEndpoint) are Hugging Face calls.
		Py: []string{"transformers", "sentence_transformers", "langchain_huggingface"}, NPM: []string{"@huggingface/transformers", "@xenova/transformers"},
		Calls: []string{`\bSentenceTransformer\(`, `\bAuto\w*\.from_pretrained\(`, `\bpipeline\(\s*["']`}},
	{ID: "local", Name: "Local / self-hosted OpenAI-compatible server", Kind: "self-hosted",
		Note: "An OpenAI-compatible client pointed at localhost or a private host."},
}

var byID = map[string]*provider{}

// lookup tables built once from the provider table.
var (
	pyIndex     = map[string]string{} // module prefix -> provider
	pipIndex    = map[string]string{} // normalized pip name -> provider
	npmIndex    = map[string]string{}
	goIndex     = map[string]string{}
	envIndex    = map[string]string{}
	envRe       *regexp.Regexp
	hostRules   []hostRule
	vendorCalls []vendorCall
)

type hostRule struct {
	re  *regexp.Regexp
	id  string
	web bool
}

type vendorCall struct {
	re *regexp.Regexp
	id string
}

func pipNorm(s string) string {
	return strings.ToLower(strings.NewReplacer("_", "-", ".", "-").Replace(s))
}

func init() {
	var envs []string
	for i := range providers {
		p := &providers[i]
		byID[p.ID] = p
		for _, m := range p.Py {
			pyIndex[m] = p.ID
			pipIndex[pipNorm(m)] = p.ID
		}
		for _, m := range p.Pip {
			pipIndex[pipNorm(m)] = p.ID
		}
		for _, m := range p.NPM {
			npmIndex[m] = p.ID
		}
		for _, m := range p.Go {
			goIndex[m] = p.ID
		}
		for _, e := range p.Env {
			envIndex[e] = p.ID
			envs = append(envs, regexp.QuoteMeta(e))
		}
		for _, h := range p.Hosts {
			hostRules = append(hostRules, hostRule{regexp.MustCompile(`^` + h + `$`), p.ID, false})
		}
		for _, h := range p.Web {
			hostRules = append(hostRules, hostRule{regexp.MustCompile(`^` + h + `$`), p.ID, true})
		}
		for _, c := range p.Calls {
			vendorCalls = append(vendorCalls, vendorCall{regexp.MustCompile(c), p.ID})
		}
	}
	envRe = regexp.MustCompile(`\b(` + strings.Join(envs, "|") + `)\b`)
}

// longestPrefix returns the provider of the longest dotted/slashed prefix of
// name in idx ("llama_index.llms.openai" beats "llama_index").
func longestPrefix(idx map[string]string, name string, sep byte) string {
	best, id := -1, ""
	for k, v := range idx {
		if (name == k || strings.HasPrefix(name, k) && name[len(k)] == sep) && len(k) > best {
			best, id = len(k), v
		}
	}
	return id
}

// genericCall is an SDK call shape shared by several vendors. cands lists who
// can receive it (nil = any LLM in the file; the model literal decides).
type genericCall struct {
	re       *regexp.Regexp
	purpose  string
	cands    []string
	flag     string
	fileOnly bool // attribute only to a candidate imported / constructed in the same file
	lite     bool // LiteLLM-style call (LiteLLM, CrewAI LLM, DSPy LM): its model id names the vendor
	aiSDK    bool // Vercel AI SDK function: counts only in a file that imports it from "ai"
	sqlBack  bool // SQL inside a string: the flag window starts at the statement's SELECT (up to 10 lines back)
}

var vectorDBs = []string{"pinecone", "qdrant", "weaviate", "chroma-cloud", "milvus"}

var openaiCompat = []string{"openai", "azure-openai", "openrouter", "groq", "together", "fireworks", "deepseek", "xai", "perplexity", "huggingface", "mistral", "google-gemini",
	"moonshot", "dashscope", "minimax", "nebius", "siliconflow", "zhipu", "baichuan", "cerebras", "sambanova", "deepinfra", "novita", "hyperbolic",
	"aimlapi", "atlascloud", "avian", "forge", "nvidia", "github-models", "local", "ollama", "vllm"}

// A shape that claims data is stored at the vendor (flag set) with several
// candidate vendors is attributed only within its own file: a Google Drive
// files.create must not become an OpenAI upload because OpenAI is used elsewhere.
func gc(re, purpose string, cands []string, flag string) genericCall {
	return genericCall{re: regexp.MustCompile(re), purpose: purpose, cands: cands, flag: flag, fileOnly: flag != "" && len(cands) > 1}
}

// lite: LiteLLM-style calls. Only in files that import litellm, crewai or dspy
// (see liteImportRe), so an unrelated LLM( / completion( is never a vendor call.
func lite(re, purpose string) genericCall {
	return genericCall{re: regexp.MustCompile(re), purpose: purpose, lite: true}
}

// Order matters: the first pattern that matches a line wins.
var genericCalls = []genericCall{
	gc(`\.fine_?[tT]uning\.jobs\.create\(`, "fine-tuning", []string{"openai", "azure-openai", "together", "fireworks", "mistral"}, "fine-tune-upload"),
	gc(`\bcreate_model_customization_job\(|\bCreateModelCustomizationJobCommand\b`, "fine-tuning", []string{"bedrock"}, "fine-tune-upload"),
	gc(`\bcreate_model_invocation_job\(|\bCreateModelInvocationJobCommand\b`, "batch inference", []string{"bedrock"}, "batch-upload"),
	gc(`\.messages\.batches\.create\(`, "batch inference", []string{"anthropic"}, "batch-upload"),
	gc(`\.batches\.create\(`, "batch inference", []string{"openai", "azure-openai", "groq", "mistral", "anthropic"}, "batch-upload"),
	gc(`\.files\.create\(|\.files\.upload\(`, "file upload", []string{"openai", "azure-openai", "anthropic", "mistral", "google-gemini"}, "file-upload"),
	gc(`\.(?:beta\.)?vector_stores\.(?:create|retrieve|files|file_batches|search)\b|\.(?:beta\.)?vectorStores\.(?:create|retrieve|files|fileBatches|search)\b|\.beta\.assistants\.create\(|\.beta\.threads\.`, "assistants / provider-side storage", []string{"openai", "azure-openai"}, "provider-side-storage"),
	gc(`\.chat\.completions\.(?:create|parse|stream)\(|\.Chat\.Completions\.New(?:Streaming)?\(|\.CreateChatCompletion(?:Stream)?\(`, "chat / text generation", openaiCompat, ""),
	gc(`\.responses\.(?:create|parse|stream)\(|\.Responses\.New(?:Streaming)?\(`, "chat / text generation", []string{"openai", "azure-openai", "openrouter", "xai"}, ""),
	gc(`\.messages\.(?:create|stream|parse)\(|\.Messages\.New(?:Streaming)?\(`, "chat / text generation", []string{"anthropic", "bedrock", "google-vertex"}, ""),
	gc(`\.embeddings\.create\(|\.Embeddings\.New\(|\.CreateEmbeddings\(`, "embeddings", openaiCompat, ""),
	gc(`\.images\.(?:generate|edit|create_variation)\(|\.Images\.(?:New|Generate)\(`, "image generation", []string{"openai", "azure-openai", "xai"}, ""),
	gc(`\.audio\.(?:transcriptions|translations)\.create\(`, "speech-to-text", []string{"openai", "azure-openai", "groq"}, ""),
	gc(`\.audio\.speech\.create\(`, "text-to-speech", []string{"openai", "azure-openai"}, ""),
	gc(`\.moderations\.create\(`, "content moderation", []string{"openai", "mistral"}, ""),
	gc(`\.(?:generate_content|generateContent)(?:_stream|Stream)?\(|\.GenerateContent(?:Stream)?\(`, "chat / text generation", []string{"google-vertex", "google-gemini"}, ""),
	{re: regexp.MustCompile(`\.(?:sendMessage|send_message)(?:Stream|_stream)?\(`), purpose: "chat / text generation", cands: []string{"google-vertex", "google-gemini"}, fileOnly: true},
	gc(`\.(?:embed_content|embedContent)\(|\.EmbedContent\(`, "embeddings", []string{"google-vertex", "google-gemini"}, ""),
	gc(`\binvoke_model(?:_with_response_stream)?\(|\bconverse(?:_stream)?\(|\bInvokeModel(?:WithResponseStream)?Command\b|\bConverse(?:Stream)?Command\b|\.InvokeModel(?:WithResponseStream)?\(|\.Converse(?:Stream)?\(`, "chat / text generation", []string{"bedrock"}, ""),
	gc(`\.chat\.(?:complete|complete_async|stream)\(`, "chat / text generation", []string{"mistral"}, ""),
	gc(`\.rerank\(`, "reranking", []string{"cohere", "voyage"}, ""),
	gc(`\breplicate\.(?:run|stream|async_run)\(`, "model inference", []string{"replicate"}, ""),
	// Generic method names (this.chatCompletion(...)): the Hugging Face client
	// must be imported or constructed in the same file.
	{re: regexp.MustCompile(`\.(?:text_generation|textGeneration|chat_completion|chatCompletion)\(`), purpose: "chat / text generation", cands: []string{"huggingface"}, fileOnly: true},
	{re: regexp.MustCompile(`\.(?:feature_extraction|featureExtraction)\(`), purpose: "embeddings", cands: []string{"huggingface"}, fileOnly: true},
	{re: regexp.MustCompile(`\b(?:generateText|streamText|generateObject|streamObject)\(`), purpose: "chat / text generation", aiSDK: true},
	gc(`\binit_chat_model\(|\binit_embeddings\(`, "chat / text generation", nil, ""), // vendor from "provider:model" or model_provider=
	{re: regexp.MustCompile(`\bembed(?:Many)?\(\s*\{`), purpose: "embeddings", aiSDK: true},
	lite(`(?:\blitellm\.|^|[^.\w])a?embedding\(`, "embeddings"),
	lite(`(?:\blitellm\.|^|[^.\w])a?(?:completion|text_completion|responses)\(|\b(?:dspy\.)?LM\(|\bLLM\(`, "chat / text generation"),
	// Generic store methods (upsert, query, similarity_search) exist on every
	// vector store: the vendor's client must be imported or built in the same
	// file (bench bug 2: a Qdrant or Chroma upsert is not Pinecone's).
	{re: regexp.MustCompile(`\.upsert\(|\.Upsert\(`), purpose: "vector storage", cands: vectorDBs, fileOnly: true},
	{re: regexp.MustCompile(`\b(?:similarity_search\w*|max_marginal_relevance_search|as_retriever)\(|\.query\(\s*\{?\s*(?:vector|queryVector|query_vector|topK|top_k)\b|\.search\(\s*(?:collection_name|query_vector|["'][\w-]+["']\s*,\s*\{\s*vector)`), purpose: "retrieval", cands: vectorDBs, fileOnly: true},
	// pgvector: a SQL distance search (ORDER BY embedding <=> $1::vector). The
	// window reaches back to the SELECT so a WHERE tenant filter counts.
	{re: regexp.MustCompile(`(?i)(?:embedding\w*|vector)\b[^;\n]*?(?:<=>|<->|<#>|<\+>)|(?:<=>|<->|<#>|<\+>)[^;\n]*?::vector\b`), purpose: "retrieval", cands: []string{"pgvector"}, sqlBack: true},
	gc(`\.create_feedback\(|\.createFeedback\(`, "feedback", []string{"langsmith"}, "feedback-to-vendor"),
	gc(`\blangfuse\.score\(|\.score\(\s*(?:trace_id|traceId|name)`, "feedback", []string{"langfuse"}, "feedback-to-vendor"),
}

// Model families. A model literal is attributed to the first candidate present
// in the same file (gateways first), then in the repo (vendor first), then the
// family default. "open" models have no default: a bare llama id may run locally.
type family struct {
	re    *regexp.Regexp
	name  string
	cands []string // file-level preference
	def   string
}

// seg is one "-part" of a model id after its family stem: a version number or
// a known tier word. Ids are matched whole, so arbitrary text that merely starts
// with a family name ("gpt-4o-hunter2-db-password") is never a model.
const seg = `(?:-(?:v?\d+(?:\.\d+)*(?:x\d+)?[a-z]?|mini|nano|pro|max|plus|turbo|preview|instruct|vision|audio|realtime|search|transcribe|tts|hd|codex|chat|latest|high|low|medium|thinking|reasoning|non|instant|exp|experimental|beta|lite|flash|ultra|image|images|generation|live|native|dialog|embedding|small|large|fast|deep|research|computer|use|customtools|opus|sonnet|haiku|code|light|nightly|r7b|english|multilingual|mamba|\d+k))*`

// unk: one plain lowercase word the seg list does not know, after a versioned
// stem (gpt-6-luna). ponytail: 3-10 letters, once; a tail with digits or
// several words (gpt-4o-hunter2-db-password) is still not a model id.
const unk = `(?:-[a-z]{3,10})?`

var families = []family{
	{regexp.MustCompile(`^(?:gpt-\d+(?:\.\d+)?o?` + seg + unk + `|gpt-oss-\d+b|gpt-image-\d(?:\.\d)?(?:-mini)?|chatgpt-4o-latest|o[134](?:-mini|-pro|-preview|-deep-research)(?:-high|-low|-\d{4}-\d{2}-\d{2})?|text-embedding-(?:3-small|3-large|ada-002)|dall-e-[23]|whisper-1|tts-1(?:-hd)?|(?:omni|text)-moderation-(?:latest|stable|\d{4}-\d{2}-\d{2}))$`),
		"openai", []string{"azure-openai", "openrouter", "bedrock", "openai"}, "openai"}, // gpt-oss also runs on Bedrock
	{regexp.MustCompile(`^claude-(?:\d+(?:\.\d+)*|instant|opus|sonnet|haiku)` + seg + unk + `(?:@\d{8})?$`), "anthropic", []string{"bedrock", "google-vertex", "openrouter", "anthropic"}, "anthropic"},
	{regexp.MustCompile(`^(?:gemini-(?:\d+(?:\.\d+)*|pro|flash|ultra|nano|embedding|exp)` + seg + unk + `|text-embedding-00\d|text-multilingual-embedding-00\d|imagen-\d(?:\.\d)?` + seg + `)$`), "google", []string{"google-vertex", "openrouter", "google-gemini"}, "google-gemini"},
	{regexp.MustCompile(`^(?:command-(?:r7b|r|a|light|nightly)` + seg + `|(?:embed|rerank)-(?:english|multilingual|v\d+(?:\.\d+)?)` + seg + `)$`), "cohere", []string{"bedrock", "cohere"}, "cohere"},
	{regexp.MustCompile(`^(?:mistral-(?:large|medium|small|tiny|embed|ocr|saba)|codestral|pixtral|ministral|magistral|open-mi[sx]tral|devstral|voxtral)` + seg + `$`), "mistral", []string{"openrouter", "mistral"}, "mistral"}, // Bedrock ids carry a "mistral." prefix (bedrockModel)
	{regexp.MustCompile(`^deepseek-(?:chat|reasoner|coder)` + seg + `$`), "deepseek", []string{"together", "fireworks", "openrouter", "bedrock", "deepseek"}, "deepseek"},
	{regexp.MustCompile(`^grok-(?:\d+(?:\.\d+)*|beta|vision|code)` + seg + unk + `$`), "xai", []string{"openrouter", "xai"}, "xai"},
	{regexp.MustCompile(`^voyage-(?:\d+(?:\.\d+)*|large|code|finance|law|multilingual|multimodal|context|lite)` + seg + `$`), "voyage", []string{"voyage"}, "voyage"},
	{regexp.MustCompile(`(?i)^(?:(?:meta-llama|mistralai|qwen|deepseek-ai)/[\w.-]+|google/gemma[\w.-]*|microsoft/phi[\w.-]*|llama-?[234][\w.-]*-(?:instruct|chat|\d+b)[\w.-]*|mixtral-[\w.-]+|qwen[\w.-]*-(?:instruct|chat|\d+b)[\w.-]*)$`), "open", []string{"groq", "together", "fireworks", "openrouter", "replicate", "huggingface", "bedrock", "ollama", "vllm", "tgi", "llamacpp", "hf-local"}, ""},
}

// bedrockModel: "anthropic.claude-3-haiku-20240307-v1:0" or a cross-region
// inference profile "eu.anthropic.claude-...". Group 1 is the geo prefix.
// Newer ids drop the -vN suffix ("zai.glm-4.7-flash", "openai.gpt-oss-120b-1:0");
// those need a hyphen and a digit, so "openai.types" or "meta.description" is
// never a model (leads QA F2).
var bedrockModel = regexp.MustCompile(`^(?:(us|eu|apac|global|us-gov)\.)?(?:(?:anthropic|amazon|meta|cohere|mistral|ai21|deepseek|qwen|openai|writer|stability)\.[\w.:-]+-v\d[\w.:-]*|(?:zai|moonshot|minimax|qwen|deepseek|openai|mistral|meta|google|nvidia)\.[a-z][\w.]*-[\w.:-]*\d[\w.:-]*)$`)

// routePrefix: "<router>/<model>" ids (LiteLLM, OpenRouter, Fireworks). A prefix
// naming a gateway attributes the model to that gateway; a vendor prefix only
// names the family.
var routePrefix = map[string]string{
	"bedrock": "bedrock", "bedrock_converse": "bedrock", "vertex_ai": "google-vertex", "azure": "azure-openai", "azure_ai": "azure-openai",
	"groq": "groq", "together_ai": "together", "fireworks_ai": "fireworks", "openrouter": "openrouter", "replicate": "replicate",
	"huggingface": "huggingface", "mistral": "mistral", "cohere": "cohere", "cohere_chat": "cohere", "gemini": "google-gemini",
	"deepseek": "deepseek", "xai": "xai", "x-ai": "xai", "perplexity": "perplexity", "voyage": "voyage", "accounts": "fireworks",
}

var vendorPrefixFamily = map[string]string{"openai": "openai", "anthropic": "anthropic", "google": "google"}

// litePrefix: LiteLLM "provider/model" prefixes. In a LiteLLM / CrewAI / DSPy
// call the prefix is the vendor that receives the request (not a gateway).
var litePrefix = map[string]string{
	"openai": "openai", "text-completion-openai": "openai", "anthropic": "anthropic", "gemini": "google-gemini",
	"vertex_ai": "google-vertex", "vertex_ai_beta": "google-vertex", "bedrock": "bedrock", "bedrock_converse": "bedrock",
	"azure": "azure-openai", "azure_ai": "azure-openai", "azure_text": "azure-openai", "groq": "groq", "mistral": "mistral",
	"codestral": "mistral", "cohere": "cohere", "cohere_chat": "cohere", "together_ai": "together", "fireworks_ai": "fireworks",
	"openrouter": "openrouter", "deepseek": "deepseek", "xai": "xai", "perplexity": "perplexity", "huggingface": "huggingface",
	"replicate": "replicate", "voyage": "voyage", "cerebras": "cerebras", "sambanova": "sambanova", "deepinfra": "deepinfra",
	"nvidia_nim": "nvidia", "ai21": "ai21", "ai21_chat": "ai21", "dashscope": "dashscope", "moonshot": "moonshot",
	"nebius": "nebius", "novita": "novita", "hyperbolic": "hyperbolic", "github": "github-models", "ollama": "ollama",
	"ollama_chat": "ollama", "hosted_vllm": "vllm", "vllm": "vllm", "llamafile": "local", "lm_studio": "local",
}

// liteVendor: the vendor a LiteLLM-style model id goes to. "anthropic/claude-x"
// -> anthropic; a bare "gpt-4o" / "claude-x" -> the family's vendor. ponytail:
// a bare Gemini id is left unresolved (LiteLLM sends it to Vertex AI, CrewAI's
// native provider to the Gemini API).
func liteVendor(lit string) string {
	if !modelCharset.MatchString(lit) || keyRe.MatchString(lit) {
		return ""
	}
	if pre, rest, ok := strings.Cut(lit, "/"); ok {
		if id := litePrefix[pre]; id != "" && !tokenish.MatchString(rest) && modelWordRe.MatchString(rest) {
			return id
		}
		return ""
	}
	fam, ok := classifyBare(lit)
	if !ok || fam == "google" {
		return ""
	}
	for _, fm := range families {
		if fm.name == fam {
			return fm.def
		}
	}
	return ""
}

var liteImportRe = regexp.MustCompile(`^\s*(?:from|import)\s+(?:litellm|crewai|dspy)\b`)

// Line-level patterns.
var (
	pyImportRe  = regexp.MustCompile(`^\s*(?:from\s+([\w.]+)\s+import\b|import\s+([\w.]+(?:\s*,\s*[\w.]+)*))`)
	jsImportRe  = regexp.MustCompile(`(?:\bfrom\s*|\brequire\(\s*|\bimport\(\s*|^\s*import\s+)["']([^"'\s]+)["']`)
	goImportRe  = regexp.MustCompile(`^\s*(?:import\s+)?(?:[\w.]+\s+)?"([\w.-]+\.[\w-]+(?:/[\w.@-]+)+)"\s*(?://.*)?$`)
	goModRe     = regexp.MustCompile(`^\s*(?:require\s+)?([\w.-]+\.[\w-]+(?:/[\w.-]+)+)\s+v\d`)
	npmDepRe    = regexp.MustCompile(`^\s*"(@?[\w.-]+(?:/[\w.-]+)?)"\s*:\s*"[^"]*"`)
	reqLineRe   = regexp.MustCompile(`^\s*([A-Za-z][\w.-]*)`)
	pyprojDepRe = regexp.MustCompile(`["']([A-Za-z][\w.-]*)\s*(?:\[[^\]]*\])?\s*(?:[<>=!~;"']|$)|^\s*([A-Za-z][\w.-]*)\s*=`)
	urlRe       = regexp.MustCompile(`(?i)\b(https?|wss?)://([a-z0-9][a-z0-9.-]*\.[a-z]{2,})([^\s"'\x60]*)`)
	urlModelRe  = regexp.MustCompile(`/(?:models|deployments)/([\w.@-]+)`)
	literalRe   = regexp.MustCompile("\"([^\"\\\\\\n]{2,160})\"|'([^'\\\\\\n]{2,160})'|`([^`\\\\\\n]{2,160})`")
	cfgValueRe  = regexp.MustCompile(`[:=]\s*([\w./:@-]{2,160})\s*(?:#.*)?$`)
	// regionRe: group 1 the key (AI_GATEWAY_BEDROCK_REGION), group 2 the region,
	// also behind a default (z.string().default("us-east-1"), ?? "x", getenv("K", "x")).
	regionRe    = regexp.MustCompile(`(?i)\b((?:\w+_)?(?:region(?:_?name)?|aws_?region|location))["']?\s*[:=]\s*(?:[^"'\n,;]{0,60}?(?:\.default\(|\?\?|\|\||\bor\b)\s*|[\w.$]*(?:getenv|Getenv|get)\(\s*["'][^"']*["']\s*,\s*)?["']([a-z]{2,}(?:-[a-z]+)+-?\d+)["']`)
	zdrRe       = regexp.MustCompile(`(?i)data_collection["']?\s*[:=]\s*["']deny|\bzdr["']?\s*[:=]\s*true|(?:zero_?data_?retention|zeroDataRetention)["']?\s*[:=]\s*(?:true|True|1)\b`)
	filePurpose = regexp.MustCompile(`\bpurpose["']?\s*[:=]\s*["'](fine-tune|batch|assistants|vision|user_data|evals)["']`)
	promptLogRe = regexp.MustCompile(`(?i)\b(?:logger|logging|log|console|slog|logrus|zap|fmt\.(?:print|fprint|sprint)\w*|log\.print\w*)(?:\.\w+)?\s*\((.*)`)
	promptVarRe = regexp.MustCompile(`(?i)(?:^|[^\w.])(prompt|prompts|messages|user_input|user_prompt|system_prompt|input_text|completion|response\.choices|response\.content|resp\.choices)\b`)
	storeRe     = regexp.MustCompile(`(?i)["']?\bstore["']?\s*[:=]\s*(?:[\w.]*\()?(false|true)\b`)
	userRe      = regexp.MustCompile(`(?i)["']?\b(?:user|user_id|userId|safety_identifier|safetyIdentifier|end_user_id)["']?\s*[:=]\s*[^\s,)]`)
	streamRe    = regexp.MustCompile(`(?i)["']?\bstream["']?\s*[:=]\s*true\b|[sS]tream\w*\(`)
	toolsRe     = regexp.MustCompile(`(?i)["']?\b(?:tools|functions|tool_choice|toolChoice|function_call|toolConfig)["']?\s*[:=]\s*(\S{0,9})`)
	fileInputRe = regexp.MustCompile(`(?i)image_url|input_image|input_file|["']type["']\s*:\s*["'](?:image|document|file)["']|inline_?data|\bfile_id\b|mime_?type|base64`)
	tenantRe    = regexp.MustCompile(`(?i)\b(?:tenant|org|organization|workspace|account|customer)_?id\b|\bnamespace["']?\s*[:=]|\b(?:tenant|org)Id\b`)
	noApproval  = regexp.MustCompile(`(?i)require_?approval["']?\s*[:=]\s*["']never["']`)
	// Provider-format API keys. Only the key TYPE is ever reported, never the value.
	keyRe = regexp.MustCompile(`\b(?:sk-(?:proj-|ant-|svcacct-)?[A-Za-z0-9_-]{32,}|gsk_[A-Za-z0-9]{40,}|AIza[0-9A-Za-z_-]{35}|r8_[A-Za-z0-9]{30,}|hf_[A-Za-z0-9]{30,}|pcsk_[A-Za-z0-9_]{40,}|xai-[A-Za-z0-9]{40,})\b`)
	// Consumer (non-API) AI endpoints and unofficial clients: not covered by API terms.
	consumerRe = regexp.MustCompile(`(?i)\b(?:chatgpt\.com/backend-api|chat\.openai\.com|claude\.ai/api|gemini\.google\.com|bard\.google\.com)|^\s*(?:from|import)\s+(?:g4f|revChatGPT|bardapi|gemini_webapi)\b`)
)

// appSignal is an application-level fact (not a vendor): redaction, key
// storage, MCP, kill switches, output sinks... aiOnly limits it to files that
// already reference an AI provider, to keep precision.
type appSignal struct {
	kind     string
	re       *regexp.Regexp
	aiOnly   bool
	codeOnly bool
}

var appSignals = []appSignal{
	{"redaction", regexp.MustCompile(`(?i)\b(?:redact\w*|anonymi[sz]e\w*|scrub\w*|deidentif\w*|pseudonymi[sz]e\w*|(?:mask|strip|remove)_?(?:pii|email|phone|sensitive)\w*)\s*\(|\bpresidio_(?:analyzer|anonymizer)\b|\bscrubadub\b`), true, true},
	{"secret-manager", regexp.MustCompile(`(?i)\bsecretsmanager\b|@aws-sdk/client-secrets-manager|SecretManagerServiceClient|\baccess_secret_version\b|\bget_secret_value\b|GetSecretValueCommand|azure\.keyvault|@azure/keyvault-secrets|\bhvac\.Client\b|\bdoppler\b|\b1password\b`), false, true},
	{"mcp", regexp.MustCompile(`@modelcontextprotocol/(?:sdk|client|server|core)\b|^\s*(?:from\s+mcp(?:\.\w+)*\s+import|import\s+mcp\b)|github\.com/mark3labs/mcp-go|github\.com/modelcontextprotocol/go-sdk|"mcpServers"|\bmcp_servers\b|["']type["']\s*:\s*["']mcp["']|\bMultiServerMCPClient\(|\bMCPServer\w*\(|\bFastMCP\(|\bdefine_mcp\(|langchain_mcp_adapters|\bMCPClient\(|\b(?:experimental_)?createMCPClient\(|["']https?://[^"'\s]*/mcp/?["']`), false, false},
	{"tool-definition", regexp.MustCompile(`^\s*@(?:tool|function_tool|mcp\.tool|server\.tool|app\.tool)\b|\.bind_?[tT]ools\(|\bcreate_react_agent\(|\bcreate_(?:deep_)?agent\(|\bdefine_deep_agent\(|\bAgentExecutor\(|\bFunctionTool(?:\.from_defaults)?\(|\.from_tools\(|\bStructuredTool\b|\btools\s*[:=]\s*\[\s*[^\]\s]|\btools:\s*\{\s*\w+\s*(?:,|\}|:\s*\w+\()|\btool\(\s*\{|\bactiveTools\b|\bfunction_?[dD]eclarations\b|["']type["']\s*:\s*["']function["']`), true, true},
	{"kill-switch", regexp.MustCompile(`(?i)\b(?:(?:enable|disable)_?(?:ai|llm|gpt|openai|anthropic|genai|copilot)(?:_?features?)?|(?:ai|llm|gpt|genai|copilot)[_.-]?(?:features?[_.-]?)?(?:enabled|disabled|kill_?switch)|is_?ai_?enabled|aiEnabled|isAIEnabled|llmEnabled)\b` +
		// Leads QA F6: AI_GATEWAY_ENABLED, DASHBOARD_AGENT_ENABLED, aiGatewayEnabled, and
		// an early return on a missing AI key (if (!env.OPENAI_API_KEY)). Case-sensitive
		// so EMAIL_ENABLED / detailEnabled stay out.
		`|(?-i:\b(?:[A-Z0-9]+_)*(?:AI|LLM|GPT|GENAI|AGENT|COPILOT)(?:_[A-Z0-9]+)*_(?:ENABLED|DISABLED)\b|\b[a-z]*(?:ai|Ai|AI|llm|Llm|agent|Agent)(?:[A-Z][a-z0-9]*)*(?:Enabled|Disabled)\b|\bif\s*\(?\s*(?:!\s*|not\s+)[\w.]*(?:OPENAI|ANTHROPIC|GEMINI|GOOGLE_AI|MISTRAL|COHERE|GROQ|XAI|DEEPSEEK|AI)_API_KEY\b)`), false, false},
	{"unsafe-output-sink", regexp.MustCompile(`dangerouslySetInnerHTML|\.innerHTML\s*=|\bv-html\b|\beval\(|\bnew Function\(|\bmark_safe\(|\btemplate\.HTML\(|\bshell\s*=\s*True\b|(?:^|[^.\w])exec\(`), true, true},
	{"audit-log", regexp.MustCompile(`(?i)\baudit_?\w*\s*[.(]`), true, true},
	{"approval-gate", regexp.MustCompile(`(?i)\b(?:human_in_the_loop|interrupt_before|interrupt_after|needs_?approval|requires?_?approval|approval_required|needsApproval)\b`), false, true},
	{"system-prompt", regexp.MustCompile(`(?i)["']role["']\s*:\s*["']system["']|\brole:\s*["']system["']|\bSystemMessage\(|\bsystem_instruction\b|\bsystemInstruction\b|\bsystem\s*=\s*(?:f?["']|\w)|\bsystem:\s*["'\x60]`), true, true},
	{"routing", regexp.MustCompile(`\bRouter\(\s*model_list|\bfallbacks["']?\s*[:=]|\bfallback_?models?["']?\s*[:=]`), false, false},
	// A per-customer LLM key / connection store: an identifier naming a table,
	// model or field of keys or connections (matched with string literals
	// removed), not one LLM_API_KEY setting and never a word such as "BYOK".
	{"llm-key-store", regexp.MustCompile(`(?i)\b(?:organization|org|tenant|customer|user|workspace|team|project)?_?llm_?(?:api_?keys|connections?)\b|\b(?:ai|model|llm)_?provider_?(?:api_?)?(?:keys|credentials|connections)\b|\b(?:customer|tenant|user|workspace|org|organization|team)_?(?:llm|openai|anthropic)_?(?:api_?)?keys?\b`), false, true},
	{"eval", regexp.MustCompile(`(?i)\b(?:promptfoo|deepeval|ragas|openai\.evals|langsmith\.evaluation|braintrust)\b`), false, false},
}

// promptFieldRe finds a prompt being built from a template; promptInterp pulls
// the interpolated expressions out of it (AI-14).
var (
	promptAssignRe = regexp.MustCompile(`(?i)\b\w*(?:prompt|content|instructions?|system|query|template|message)\w*["']?\s*[:=]\s*(?:f["']|f"""|\x60)`)
	pyInterpRe     = regexp.MustCompile(`\{([A-Za-z_][\w.]{0,60})[^{}]*\}`)
	jsInterpRe     = regexp.MustCompile(`\$\{\s*([A-Za-z_$][\w.$]*)[^}]*\}`)
)

var dataCats = []struct {
	re    *regexp.Regexp
	label string
}{
	{regexp.MustCompile(`(?i)e_?mail`), "email addresses"},
	{regexp.MustCompile(`(?i)phone`), "phone numbers"},
	{regexp.MustCompile(`(?i)patient|diagnos|medical|health|clinical`), "health information"},
	{regexp.MustCompile(`(?i)\bssn\b|passport|national_?id|tax_?id`), "government identifiers"},
	{regexp.MustCompile(`(?i)credit_?card|card_?number|\biban\b|payment`), "payment data"},
	{regexp.MustCompile(`(?i)resume|candidate|applicant`), "HR / candidate data"},
	{regexp.MustCompile(`(?i)transcript|audio|recording|voice`), "audio / transcripts"},
	{regexp.MustCompile(`(?i)image|photo|screenshot|picture`), "images"},
	{regexp.MustCompile(`(?i)document|\bpdf\b|attachment|file_?content|\bdocs?\b`), "documents / files"},
	{regexp.MustCompile(`(?i)chat_?history|conversation|\bhistory\b`), "conversation history"},
	{regexp.MustCompile(`(?i)source_?code|\bdiff\b|snippet|\bcode\b`), "source code"},
	{regexp.MustCompile(`(?i)ticket|support_?request`), "support tickets"},
	{regexp.MustCompile(`(?i)customer|account_?name|company`), "customer business data"},
	{regexp.MustCompile(`(?i)messages|prompt|user_?input|query|question|contents?\b`), "user prompts / messages"},
}

var (
	depArrayRe    = regexp.MustCompile(`^(?:dependencies|requires)\s*=\s*\[`)
	importNamesRe = regexp.MustCompile(`\bimport\s+\(?\s*([\w\s,]+)`)
	// carrierCtorRe: SDK clients that default to their own vendor but take a
	// base URL. Group 1 is the constructor name.
	carrierCtorRe = regexp.MustCompile(`\b(?:new\s+)?(?:Async)?(OpenAI|Anthropic|ChatOpenAI|OpenAIEmbeddings|ChatAnthropic|createOpenAI|createAnthropic|OpenAILike|createOpenAICompatible)\(`)
	// openaiModBaseRe: module-level redirect of the legacy openai client.
	openaiModBaseRe = regexp.MustCompile(`\bopenai\.(?:api_base|base_url)\s*=\s*`)
	modelProviderRe = regexp.MustCompile(`\bmodel_provider\s*=\s*["'](\w+)["']`)
	baseArgRe       = regexp.MustCompile(`(?i)\b(?:base_?url|openai_api_base|api_base|openai_base_url|anthropic_api_url)\b["']?\s*[:=]\s*`)
	hostPortRe      = regexp.MustCompile(`(?i)\b(?:https?|wss?)://([a-z0-9][a-z0-9.-]*)(?::(\d+))?`)
	nullishRe       = regexp.MustCompile(`^(?:None|null|undefined|NOT_GIVEN|nil|\[\]|\{\})`)
	// modelWordRe: what follows a router prefix must name a model family.
	modelWordRe = regexp.MustCompile(`(?i)llama|mistral|mixtral|qwen|gemma|phi-?\d|deepseek|claude|gpt|gemini|command|kimi|glm|\byi-|falcon|nemotron|grok|sonar|jamba|titan|nova|olmo|starcoder|wizard|vicuna|hermes|solar|minimax|ernie|baichuan|internlm|bge|\be5-|whisper|flux|sdxl|stable-diffusion|embed|rerank|codestral|pixtral|ministral|magistral|\bo[134]-|dall-e|moonshot|doubao|hunyuan|granite|arctic|nomic|voyage|cohere|\baya\b|reka|sora|veo|imagen|dbrx|mpt-`)
)

// lcPrefix: LangChain init_chat_model "provider:model" prefixes.
var lcPrefix = map[string]string{
	"openai": "openai", "anthropic": "anthropic", "google_genai": "google-gemini", "google_vertexai": "google-vertex",
	"google_anthropic_vertex": "google-vertex", "bedrock": "bedrock", "bedrock_converse": "bedrock", "azure_openai": "azure-openai",
	"groq": "groq", "mistralai": "mistral", "fireworks": "fireworks", "together": "together", "ollama": "ollama",
	"deepseek": "deepseek", "xai": "xai", "perplexity": "perplexity", "cohere": "cohere", "huggingface": "huggingface",
}

// vendorPrefixes: "vendor/model" ids as used by gateways (Vercel AI Gateway,
// OpenRouter). They name the model's maker, not who receives the data.
var vendorPrefixes = map[string]bool{
	"openai": true, "anthropic": true, "google": true, "deepseek": true, "xai": true, "x-ai": true, "mistral": true,
	"mistralai": true, "cohere": true, "perplexity": true, "meta": true, "meta-llama": true, "alibaba": true, "qwen": true,
	"amazon": true, "moonshotai": true, "zai": true, "z-ai": true, "inception": true, "morph": true, "vercel": true,
}

// gateways receive the data for every model they route.
var gateways = []string{"vercel-ai-gateway", "openrouter"}

// classProvider maps a class imported from a framework (LlamaIndex,
// LangChain) to its vendor: "Replicate", "ChatOpenAI", "OpenAIEmbedding".
func classProvider(cls string) string {
	n := strings.TrimPrefix(cls, "Chat")
	for _, suf := range []string{"Embeddings", "Embedding", "MultiModal", "LLM", "Chat"} {
		n = strings.TrimSuffix(n, suf)
	}
	return map[string]string{
		"OpenAI": "openai", "Anthropic": "anthropic", "Replicate": "replicate", "Bedrock": "bedrock", "BedrockConverse": "bedrock",
		"Cohere": "cohere", "Gemini": "google-gemini", "GoogleGenAI": "google-gemini", "GoogleGenerativeAI": "google-gemini",
		"Vertex": "google-vertex", "VertexAI": "google-vertex", "MistralAI": "mistral", "Groq": "groq", "Together": "together",
		"TogetherAI": "together", "Fireworks": "fireworks", "OpenRouter": "openrouter", "AzureOpenAI": "azure-openai",
		"Perplexity": "perplexity", "HuggingFaceInferenceAPI": "huggingface", "HuggingFaceEndpoint": "huggingface",
		"Ollama": "ollama", "DeepSeek": "deepseek", "Voyage": "voyage", "VoyageAI": "voyage", "XAI": "xai", "HuggingFace": "huggingface",
		"NVIDIA": "nvidia", "Cerebras": "cerebras", "GigaChat": "gigachat", "Netmind": "netmind", "Nomic": "nomic", "Tongyi": "dashscope",
		"SambaNovaCloud": "sambanova", "SambaNova": "sambanova", "DeepInfra": "deepinfra", "AI21": "ai21",
	}[n]
}

func importedNames(line string) []string {
	m := importNamesRe.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	var out []string
	for _, part := range strings.Split(m[1], ",") {
		if f := strings.Fields(part); len(f) > 0 {
			out = append(out, f[0])
		}
	}
	return out
}
