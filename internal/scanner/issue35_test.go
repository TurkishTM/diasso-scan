package scanner

import "testing"

// Issue 35: the NuGet map knew Azure.AI.OpenAI but not the Microsoft.Extensions.AI
// adapter packages, so a project that references them read as having no AI dependency.
// They are mentions, not calls: the adapter alone does not say which provider gets the data.
func TestIssue35MicrosoftExtensionsAINuGet(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"src/ServiceDefaults/ServiceDefaults.csproj": `<Project Sdk="Microsoft.NET.Sdk">
  <ItemGroup>
    <PackageReference Include="Azure.AI.OpenAI" Version="2.1.0" />
    <PackageReference Include="Microsoft.Extensions.AI.OpenAI" Version="9.0.0" />
    <PackageReference Include="Microsoft.Extensions.AI.Ollama" Version="9.0.0" />
  </ItemGroup>
</Project>
`,
	})
	wantTiers(t, inv, map[string]string{
		"azure-openai": TierMentioned,
		"openai":       TierMentioned,
		"ollama":       TierMentioned,
	})
}
