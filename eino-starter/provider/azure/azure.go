package azure

import (
	"context"

	einoopenai "github.com/cloudwego/eino-ext/components/model/openai"

	"github.com/hidevopsio/agent-starters/eino/provider"
)

// Config holds Azure OpenAI configuration
type Config struct {
	APIKey     string
	Endpoint   string
	Deployment string
	APIVersion string
}

// NewProvider creates a new Azure OpenAI provider
func NewProvider(ctx context.Context, cfg Config) (*provider.Provider, error) {
	chatModel, err := einoopenai.NewChatModel(ctx, &einoopenai.ChatModelConfig{
		APIKey:     cfg.APIKey,
		ByAzure:    true,
		BaseURL:    cfg.Endpoint,
		Model:      cfg.Deployment,
		APIVersion: cfg.APIVersion,
	})
	if err != nil {
		return nil, err
	}

	return provider.NewProvider("azure", chatModel,
		provider.WithStreaming(true),
		provider.WithToolCalling(true),
	), nil
}
