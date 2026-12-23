package scanner

import "testing"

// #21: a vendor URL that is the default of a settings field in one file,
// read from the settings object in another, dropped to Mentioned. A plain
// module constant already counted; the settings-field shapes now count the
// same way (pydantic-settings Field(default=...), envalid str({ default }),
// getattr(settings, "NAME", "<url>") as in Ontos-AI/knowhere).
func TestIssue21SettingsDefaultURL(t *testing.T) {
	cases := map[string]map[string]string{
		"pydantic-settings": {
			"app/config.py": "" +
				"from pydantic_settings import BaseSettings\n" +
				"from pydantic import Field\n\n" +
				"class Settings(BaseSettings):\n" +
				"    DS_URL: str = Field(default=\"https://api.deepseek.com/v1\")\n" +
				"settings = Settings()\n",
			"app/llm.py": "" +
				"import os\n" +
				"from openai import OpenAI\n" +
				"from app.config import settings\n\n" +
				"client = OpenAI(api_key=os.environ[\"DS_KEY\"], base_url=settings.DS_URL)\n" +
				"client.chat.completions.create(model=\"deepseek-chat\", messages=[])\n",
		},
		"envalid": {
			"server/env.ts": "" +
				"import { cleanEnv, str } from 'envalid'\n" +
				"export const env = cleanEnv(process.env, {\n" +
				"  DEEPSEEK_CHAT_URL: str({ default: 'https://api.deepseek.com/chat/completions' }),\n" +
				"})\n",
			"server/agent.ts": "" +
				"import { env } from './env'\n" +
				"const DEEPSEEK_URL = env.DEEPSEEK_CHAT_URL\n" +
				"export async function ask(messages) {\n" +
				"  const res = await fetch(DEEPSEEK_URL, { method: 'POST', body: JSON.stringify({ model: 'deepseek-chat', messages }) })\n" +
				"  return res.json()\n" +
				"}\n",
		},
		"getattr default": {
			"shared/ai/client.py": "" +
				"from openai import OpenAI\n" +
				"from shared.config import settings\n\n" +
				"def base_for(model_lower):\n" +
				"    if \"qwen\" in model_lower:\n" +
				"        ali_base = getattr(settings, \"ALI_URL\", \"https://dashscope.aliyuncs.com/compatible-mode/v1\")\n" +
				"        return ali_base\n" +
				"    return getattr(settings, \"DS_URL\", \"https://api.deepseek.com/v1\")\n",
		},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			inv, _ := scanTree(t, files)
			wantTiers(t, inv, map[string]string{"deepseek": TierCalled})
		})
	}
	inv, _ := scanTree(t, cases["getattr default"])
	wantTiers(t, inv, map[string]string{"dashscope": TierCalled})
}

// The settings rule reads the field's name, like the module-constant rule: a
// docs or console link and a field not named for an address stay mentions.
func TestIssue21SettingsDefaultGuards(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"app/config.py": "" +
		"from pydantic_settings import BaseSettings\n" +
		"from pydantic import Field\n\n" +
		"class Settings(BaseSettings):\n" +
		"    DEEPSEEK_DOCS_URL: str = Field(default=\"https://api.deepseek.com/docs\")\n" +
		"    DEEPSEEK_NAME: str = Field(default=\"https://api.deepseek.com\")\n" +
		"    HELP: str = getattr(settings, \"DEEPSEEK_HELP_URL\", \"https://api.deepseek.com/help\")\n"})
	notCalled(t, inv, "deepseek")
}
