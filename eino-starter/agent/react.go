package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
)

// createReActAgent creates a ReAct (Reasoning + Acting) agent
func (f *Factory) createReActAgent(ctx context.Context, cfg *Config) (adk.Agent, error) {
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
		name = "react-agent"
	}

	description := cfg.Description
	if description == "" {
		description = "A ReAct agent that can reason and take actions using available tools."
	}

	toolsConfig := adk.ToolsConfig{}
	toolsConfig.Tools = tools

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:          name,
		Description:   description,
		Model:         tcm,
		ToolsConfig:   toolsConfig,
		MaxIterations: cfg.MaxIterations,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create ReAct agent: %w", err)
	}

	return agent, nil
}
