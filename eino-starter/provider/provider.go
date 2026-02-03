package provider

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Provider wraps an Eino ChatModel with metadata
type Provider struct {
	name            string
	chatModel       model.BaseChatModel
	toolCallingModel model.ToolCallingChatModel
	streaming       bool
	toolCalling     bool
}

// NewProvider creates a provider from an Eino ChatModel
func NewProvider(name string, chatModel model.BaseChatModel, opts ...ProviderOption) *Provider {
	p := &Provider{
		name:      name,
		chatModel: chatModel,
	}
	// Try to cast to ToolCallingChatModel
	if tcm, ok := chatModel.(model.ToolCallingChatModel); ok {
		p.toolCallingModel = tcm
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// ProviderOption is a function that configures a Provider
type ProviderOption func(*Provider)

// WithStreaming sets whether the provider supports streaming
func WithStreaming(streaming bool) ProviderOption {
	return func(p *Provider) {
		p.streaming = streaming
	}
}

// WithToolCalling sets whether the provider supports tool calling
func WithToolCalling(toolCalling bool) ProviderOption {
	return func(p *Provider) {
		p.toolCalling = toolCalling
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return p.name
}

// ChatModel returns the underlying Eino ChatModel
func (p *Provider) ChatModel() model.BaseChatModel {
	return p.chatModel
}

// ToolCallingChatModel returns the underlying ToolCallingChatModel if available
func (p *Provider) ToolCallingChatModel() model.ToolCallingChatModel {
	return p.toolCallingModel
}

// SupportsStreaming returns whether the provider supports streaming
func (p *Provider) SupportsStreaming() bool {
	return p.streaming
}

// SupportsToolCalling returns whether the provider supports tool calling
func (p *Provider) SupportsToolCalling() bool {
	return p.toolCalling
}

// Generate produces a complete response
func (p *Provider) Generate(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	return p.chatModel.Generate(ctx, messages)
}

// Stream produces a streaming response
func (p *Provider) Stream(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	return p.chatModel.Stream(ctx, messages)
}

// WithTools returns a new provider instance with tools bound
func (p *Provider) WithTools(ctx context.Context, tools []tool.BaseTool) *Provider {
	if tcm, ok := p.chatModel.(model.ToolCallingChatModel); ok {
		// Convert tools to tool infos
		toolInfos := make([]*schema.ToolInfo, 0, len(tools))
		for _, t := range tools {
			info, err := t.Info(ctx)
			if err == nil {
				toolInfos = append(toolInfos, info)
			}
		}
		newModel, _ := tcm.WithTools(toolInfos)
		return NewProvider(p.name, newModel, WithStreaming(p.streaming), WithToolCalling(p.toolCalling))
	}
	return p
}
