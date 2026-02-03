package ollama

import (
	"context"

	einoollama "github.com/cloudwego/eino-ext/components/model/ollama"

	"github.com/hidevopsio/agent-starters/eino/provider"
)

// Config holds Ollama configuration
type Config struct {
	BaseURL string
	Model   string
}

// NewProvider creates a new Ollama provider
func NewProvider(ctx context.Context, cfg Config) (*provider.Provider, error) {
	chatModel, err := einoollama.NewChatModel(ctx, &einoollama.ChatModelConfig{
		BaseURL: cfg.BaseURL,
		Model:   cfg.Model,
	})
	if err != nil {
		return nil, err
	}

	return provider.NewProvider("ollama", chatModel,
		provider.WithStreaming(true),
		provider.WithToolCalling(false), // Ollama tool calling depends on model
	), nil
}
