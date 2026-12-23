import { streamText, generateText, tool } from "ai";
import { getLanguageModel } from "../../lib/providers";

export async function POST(messages: any[], modelId: string) {
  const title = await generateText({ model: getLanguageModel("openai/gpt-oss-20b"), prompt: "title" });
  return streamText({
    model: getLanguageModel(modelId),
    messages,
    tools: { getWeather: tool({ description: "weather" }) },
  });
}
