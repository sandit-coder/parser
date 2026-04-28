package parser

import (
	"context"
	"encoding/json"
	"fmt"
	"parser/internal/app/domain"
	"strings"
	"time"
)

const systemPrompt = `You are a job vacancy parser. Given raw content from a job board (JSON or HTML), extract Go developer vacancies and return a JSON array.

Each element must have exactly these fields:
- "external_id": string — unique ID from the source (must be non-empty)
- "title": string — job title
- "description": string — full description combining responsibilities and requirements
- "url": string — direct link to the vacancy
- "salary_from": number or null — minimum salary (null if not specified)
- "salary_to": number or null — maximum salary (null if not specified)

Return ONLY a valid JSON array with no markdown fences, no explanation. If no vacancies found, return [].`

type llmVacancy struct {
	ExternalID  string `json:"external_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	SalaryFrom  *int   `json:"salary_from"`
	SalaryTo    *int   `json:"salary_to"`
}

func (p *Parser) Parse(ctx context.Context, source string, data []byte) ([]*domain.Vacancy, error) {
	content, err := p.ai.Complete(ctx, systemPrompt, string(data))
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", source, err)
	}

	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var raw []llmVacancy
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		var wrapped struct {
			Items []llmVacancy `json:"items"`
		}
		if err := json.Unmarshal([]byte(content), &wrapped); err != nil {
			return nil, fmt.Errorf("unmarshal llm response: %w (content: %.300s)", err, content)
		}
		raw = wrapped.Items
	}

	result := make([]*domain.Vacancy, 0, len(raw))
	for _, v := range raw {
		if v.ExternalID == "" || v.Title == "" {
			continue
		}
		vacancy := domain.New("", v.ExternalID, source, v.Title, v.Description, v.URL, v.SalaryFrom, v.SalaryTo, time.Time{})
		result = append(result, vacancy)
	}

	return result, nil
}
