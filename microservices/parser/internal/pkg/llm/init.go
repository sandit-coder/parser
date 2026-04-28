package llm

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type Config struct {
	APIKey  string `koanf:"api_key"`
	BaseURL string `koanf:"base_url"`
	Model   string `koanf:"model"`
}

type LLM struct {
	ai    *openai.Client
	model string
}

func New(cfg Config) *LLM {
	c := openai.DefaultConfig(cfg.APIKey)
	c.BaseURL = cfg.BaseURL

	return &LLM{
		ai:    openai.NewClientWithConfig(c),
		model: cfg.Model,
	}
}

func (l *LLM) Complete(ctx context.Context, systemMsg, userMsg string) (string, error) {
	resp, err := l.ai.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: l.model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemMsg},
			{Role: openai.ChatMessageRoleUser, Content: userMsg},
		},
		Temperature:    0,
		ResponseFormat: &openai.ChatCompletionResponseFormat{Type: openai.ChatCompletionResponseFormatTypeJSONObject},
	})
	if err != nil {
		return "", fmt.Errorf("llm request: %w", err)
	}
	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("empty llm response")
	}
	return resp.Choices[0].Message.Content, nil
}
