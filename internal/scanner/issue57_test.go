package scanner

import "testing"

// #57 (run-llama/create-llama@97a7d9b): LlamaIndex's HuggingFaceLLM downloads
// the weights and runs the model in-process, so no prompt goes to Hugging Face.
// It was trimmed to "HuggingFace" and read as a Hugging Face Inference call.
func TestIssue57HuggingFaceLLMIsLocal(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"templates/huggingface/settings.py": "" +
		"import os\nfrom llama_index.core import Settings\n" +
		"from llama_index.llms.huggingface import HuggingFaceLLM\n\n" +
		"def init_settings():\n    Settings.llm = HuggingFaceLLM(model_name=os.getenv(\"MODEL\"))\n"})
	notCalled(t, inv, "huggingface")
	wantTiers(t, inv, map[string]string{"hf-local": TierCalled})

	// The hosted classes still call Hugging Face.
	inv, _ = scanTree(t, map[string]string{"app/settings.py": "" +
		"from llama_index.llms.huggingface_api import HuggingFaceInferenceAPI\n\n" +
		"llm = HuggingFaceInferenceAPI(model_name=\"HuggingFaceH4/zephyr-7b-alpha\", token=os.environ[\"HF_TOKEN\"])\n"})
	wantTiers(t, inv, map[string]string{"huggingface": TierCalled})
}
