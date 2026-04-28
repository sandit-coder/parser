package parser

import (
	"log/slog"
	"parser/internal/pkg/llm"
)

type Parser struct {
	ai     *llm.LLM
	logger *slog.Logger
}

func New(ai *llm.LLM, logger *slog.Logger) *Parser {
	return &Parser{ai: ai, logger: logger}
}
