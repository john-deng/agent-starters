package openai

import (
	"context"

	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"

	"github.com/hidevopsio/agent-starters/eino/provider"
)

// Config holds OpenAI configuration
type Config struct {
	APIKey  string
	Model   string
	BaseURL string
}

// NewProvider creates a new OpenAI provider
func NewProvider(ctx context.Context, cfg Config) (*provider.Provider, error) {
	chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}

	return provider.NewProvider("openai", chatModel,
		provider.WithStreaming(true),
		provider.WithToolCalling(true),
	), nil
}
