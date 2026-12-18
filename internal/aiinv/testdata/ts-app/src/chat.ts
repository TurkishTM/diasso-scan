import { streamText, tool } from "ai";
import { openai } from "@ai-sdk/openai";

export async function chat(messages: any[], userEmail: string) {
  const system = `You help ${userEmail} with their account.`;
  console.log("prompt messages", messages);
  return streamText({
    model: openai("gpt-4o"),
    system,
    messages,
    tools: { refund: tool({ description: "issue a refund" }) },
  });
}

export function render(el: HTMLElement, html: string) {
  return <div dangerouslySetInnerHTML={{ __html: html }} />;
}
