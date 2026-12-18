import { GoogleGenAI } from "@google/genai";

const ai = new GoogleGenAI({ apiKey: process.env.GEMINI_API_KEY });

export async function summarizeChart(patientNotes: string, imageBase64: string) {
  return ai.models.generateContent({
    model: "gemini-2.5-flash",
    contents: [{ text: patientNotes }, { inlineData: { mimeType: "image/png", data: imageBase64 } }],
  });
}
