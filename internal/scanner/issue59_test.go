package scanner

import "testing"

// #59 (microsoft/semantic-kernel-starters@a630034): Semantic Kernel's C#
// connector registrations send the prompts to the vendor, so they are calls.
func TestIssue59SemanticKernelConnectors(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"sk-csharp-console-chat/config/ServiceCollectionExtensions.cs": "" +
		"using Microsoft.SemanticKernel;\n\ninternal static class ServiceCollectionExtensions\n{\n" +
		"    internal static IServiceCollection AddChatCompletionService(this IServiceCollection serviceCollection, IConfiguration configuration)\n    {\n" +
		"        switch (kernelSettings.ServiceType.ToUpperInvariant())\n        {\n" +
		"            case ServiceTypes.AzureOpenAI:\n" +
		"                serviceCollection = serviceCollection.AddAzureOpenAIChatCompletion(kernelSettings.DeploymentId, kernelSettings.ModelId, endpoint: kernelSettings.Endpoint, apiKey: kernelSettings.ApiKey, serviceId: kernelSettings.ServiceId);\n" +
		"                break;\n            case ServiceTypes.OpenAI:\n" +
		"                serviceCollection = serviceCollection.AddOpenAIChatCompletion(modelId: kernelSettings.ModelId, apiKey: kernelSettings.ApiKey, orgId: kernelSettings.OrgId, serviceId: kernelSettings.ServiceId);\n" +
		"                break;\n        }\n        return serviceCollection;\n    }\n}\n",
		"src/Gemini.cs": "var builder = Kernel.CreateBuilder().AddGoogleAIGeminiChatCompletion(modelId: \"gemini-2.5-flash\", apiKey: config[\"GoogleAI:ApiKey\"]);\n",
		"src/Others.cs": "builder.AddVertexAIGeminiChatCompletion(modelId: \"gemini-2.5-pro\", bearerKey: token, location: \"us-central1\", projectId: project);\n" +
			"builder.AddMistralChatCompletion(modelId: \"mistral-large-latest\", apiKey: config[\"Mistral:ApiKey\"]);\n",
	})
	wantTiers(t, inv, map[string]string{"azure-openai": TierCalled, "openai": TierCalled, "google-gemini": TierCalled, "google-vertex": TierCalled, "mistral": TierCalled})

	// The OpenAI connector pointed at a local server is not OpenAI, and the
	// app's own extension method of that name is a declaration.
	inv, _ = scanTree(t, map[string]string{
		"src/Local.cs": "var kernel = Kernel.CreateBuilder()\n    .AddOpenAIChatCompletion(modelId: \"llama3\", endpoint: new Uri(\"http://localhost:11434/v1\"), apiKey: null)\n    .Build();\n",
		"src/Ext.cs":   "public static IKernelBuilder AddOpenAIChatCompletion(this IKernelBuilder builder, string modelId)\n{\n    return builder;\n}\n",
	})
	notCalled(t, inv, "openai")
}
