package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
)

// createDeepAgent creates a Deep Agent for complex task orchestration
func (f *Factory) createDeepAgent(ctx context.Context, cfg *Config) (adk.Agent, error) {
	p, err := f.getProvider(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to get provider: %w", err)
	}

	tcm := p.ToolCallingChatModel()
	if tcm == nil {
		return nil, fmt.Errorf("provider %s does not support tool calling", p.Name())
	}

	tools := f.getTools(cfg)

	name := cfg.Name
	if name == "" {
		name = "deep-agent"
	}

	toolsConfig := adk.ToolsConfig{}
	toolsConfig.Tools = tools

	// Create the deep agent
	agent, err := deep.New(ctx, &deep.Config{
		Name:         name,
		ChatModel:    tcm,
		ToolsConfig:  toolsConfig,
		SubAgents:    []adk.Agent{},
		MaxIteration: cfg.MaxIterations,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Deep agent: %w", err)
	}

	return agent, nil
}
