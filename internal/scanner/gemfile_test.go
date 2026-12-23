package scanner

import "testing"

func TestGemfileMentions(t *testing.T) {
	for gem, id := range map[string]string{
		"ruby-openai": "openai", "openai": "openai", "anthropic": "anthropic",
		"langchainrb": "langchain", "cohere-ruby": "cohere", "aws-sdk-bedrockruntime": "bedrock",
		"pinecone": "pinecone", "qdrant-ruby": "qdrant",
	} {
		t.Run(gem, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"app/Gemfile": "  gem '" + gem + "', '~> 1.0' # pinned\n"})
			wantTiers(t, inv, map[string]string{id: TierMentioned})
		})
	}
}

func TestGemfileIgnoresNonDeclarations(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"Gemfile": `# gem 'anthropic'
gem "openai" # gem "cohere-ruby"
gem "pinecone-extra"
puts "qdrant-ruby"
=begin
gem "langchainrb"
=end
`})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned})
	if len(inv.Providers) != 1 {
		t.Errorf("unexpected providers: %v", inv.Providers)
	}
}

func TestGemfileLockDirectDependencies(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"Gemfile.lock": `GEM
  specs:
    openai (1.2.3)
      anthropic

DEPENDENCIES
  openai (~> 1.2)
  pinecone!

CHECKSUMS
  cohere-ruby (1.0)
`})
	wantTiers(t, inv, map[string]string{"openai": TierMentioned, "pinecone": TierMentioned})
	if len(inv.Providers) != 2 {
		t.Errorf("unexpected providers: %v", inv.Providers)
	}
}

func TestGemfileCRLF(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{
		"Gemfile":      "gem \"anthropic\"\r\n=begin\r\ngem \"cohere-ruby\"\r\n=end\r\n",
		"Gemfile.lock": "GEM\r\n  specs:\r\n    qdrant-ruby (0.9)\r\n\r\nDEPENDENCIES\r\n  openai (~> 1.2)\r\n",
	})
	wantTiers(t, inv, map[string]string{"anthropic": TierMentioned, "openai": TierMentioned})
	if len(inv.Providers) != 2 {
		t.Errorf("unexpected providers: %v", inv.Providers)
	}
}
