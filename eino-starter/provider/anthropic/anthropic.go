package anthropic

import (
	"context"

	einoclaude "github.com/cloudwego/eino-ext/components/model/claude"

	"github.com/hidevopsio/agent-starters/eino/provider"
)

// Config holds Anthropic configuration
type Config struct {
	APIKey string
	Model  string
}

// NewProvider creates a new Anthropic/Claude provider
func NewProvider(ctx context.Context, cfg Config) (*provider.Provider, error) {
	chatModel, err := einoclaude.NewChatModel(ctx, &einoclaude.Config{
		APIKey: cfg.APIKey,
		Model:  cfg.Model,
	})
	if err != nil {
		return nil, err
	}

	return provider.NewProvider("anthropic", chatModel,
		provider.WithStreaming(true),
		provider.WithToolCalling(true),
	), nil
}
