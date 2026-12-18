package subq

import (
	"context"
	"errors"
	"os"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

const (
	// BaseURL is the OpenAI-compatible SubQ API endpoint.
	BaseURL = "https://api.subq.ai/v1"
	// DefaultModel is the latest SubQ Savant model alias.
	DefaultModel = "subq-savant-latest"
)

// NewClient returns an OpenAI SDK client pointed at the SubQ API.
// If apiKey is empty, it falls back to the SUBQ_API_KEY environment variable.
func NewClient(apiKey string) (openai.Client, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = strings.TrimSpace(os.Getenv("SUBQ_API_KEY"))
	}
	if key == "" {
		return openai.Client{}, errors.New("SUBQ_API_KEY is not set")
	}
	return openai.NewClient(
		option.WithBaseURL(BaseURL),
		option.WithAPIKey(key),
	), nil
}

// Ask sends a single prompt to SubQ Savant via Chat Completions and returns the reply text.
func Ask(ctx context.Context, client openai.Client, prompt string) (string, error) {
	resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: DefaultModel,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) == 0 {
		return "", errors.New("subq returned no choices")
	}
	return strings.TrimSpace(resp.Choices[0].Message.Content), nil
}
