import OpenAI from "openai";

const client = new OpenAI({
  baseURL: "https://openrouter.ai/api/v1",
  apiKey: process.env.OPENROUTER_API_KEY,
});

export async function cheapAnswer(question: string) {
  return client.chat.completions.create({
    model: "meta-llama/llama-3.1-70b-instruct",
    messages: [{ role: "user", content: question }],
    provider: { data_collection: "deny", zdr: true },
  });
}
