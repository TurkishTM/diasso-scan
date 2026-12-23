package scanner

import "testing"

// #48 (discourse 7768fc3): Discourse AI's completion endpoint classes take
// the URL from the admin's LLM settings (URI(llm_model.url)). Mistral and
// SambaNova were absent and Cohere only mentioned; each is now listed as the
// customer's own provider. A vendor whose class also has a fixed vendor host
// stays called.
func TestIssue48EndpointClasses(t *testing.T) {
	ep := "plugins/discourse-ai/lib/completions/endpoints/"
	inv, _ := scanTree(t, map[string]string{
		ep + "samba_nova.rb": "module DiscourseAi\n  module Completions\n    module Endpoints\n      class SambaNova < Base\n" +
			"        def model_uri\n          URI(llm_model.url)\n        end\n      end\n    end\n  end\nend\n",
		ep + "cohere.rb": "module DiscourseAi\n  module Completions\n    module Endpoints\n      class Cohere < Base\n" +
			"        def model_uri\n          URI(llm_model.url)\n        end\n      end\n    end\n  end\nend\n",
		ep + "mistral.rb": "module DiscourseAi\n  module Completions\n    module Endpoints\n      class Mistral < OpenAi\n" +
			"      end\n    end\n  end\nend\n",
		ep + "anthropic.rb": "module DiscourseAi\n  module Completions\n    module Endpoints\n      class Anthropic < Base\n" +
			"        API_URL = \"https://api.anthropic.com/v1/messages\"\n" +
			"        def model_uri\n          URI(API_URL)\n        end\n      end\n    end\n  end\nend\n",
	})
	wantTiers(t, inv, map[string]string{
		"sambanova": TierCustomerKey, "cohere": TierCustomerKey, "mistral": TierCustomerKey, "anthropic": TierCalled,
	})
	for _, id := range []string{"sambanova", "cohere", "mistral"} {
		if p := providerOf(inv, id); p == nil || p.Subprocessor {
			t.Errorf("%s: want a customer-key row, not a subprocessor", id)
		}
	}
}
