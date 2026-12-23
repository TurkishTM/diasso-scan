package main

import (
	"context"
	"log"

	"github.com/openai/openai-go"
)

func answer(ctx context.Context, client openai.Client, prompt string) (string, error) {
	log.Printf("llm prompt: %s", prompt)
	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    "gpt-4.1",
		Store:    openai.Bool(false),
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage(prompt)},
	})
	if err != nil {
		return "", err
	}
	return resp.Choices[0].Message.Content, nil
}
