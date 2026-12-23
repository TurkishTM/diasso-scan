package scanner

import "testing"

// #67 (mastra-ai/template-deep-research@8a33c09): Mastra's model router sends
// model: 'openai/gpt-4.1' to OpenAI. The id was only a model mention.
func TestIssue67MastraModelRouter(t *testing.T) {
	agent := "import { Agent } from '@mastra/core/agent';\n" +
		"export const evaluationAgent = new Agent({\n  id: 'evaluation-agent',\n  name: 'Evaluation Agent',\n" +
		"  instructions: `You are an expert evaluation agent.`,\n  model: process.env.MODEL || 'openai/gpt-4.1',\n});\n"
	inv, _ := scanTree(t, map[string]string{"src/mastra/agents/evaluationAgent.ts": agent})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})

	// Without Mastra in the file the id stays a mention, even when another file
	// of the repo imports it (a model registry listing Groq's openai/gpt-oss-120b).
	inv, _ = scanTree(t, map[string]string{
		"src/mastra/index.ts":           "import { Mastra } from '@mastra/core/mastra';\nexport const mastra = new Mastra({});\n",
		"src/registry/groq.ts":          "export const groqModels = [\n  { id: 'openai/gpt-oss-120b' },\n];\n",
		"src/agents/evaluationAgent.ts": "export const cfg = {\n  model: process.env.MODEL || 'openai/gpt-4.1',\n};\n",
	})
	notCalled(t, inv, "openai")
}
