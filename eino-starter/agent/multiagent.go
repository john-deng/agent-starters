package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
)

// MultiAgentConfig extends Config for multi-agent setup
type MultiAgentConfig struct {
	SubAgents []adk.Agent
}

// WithSubAgents adds sub-agents to multi-agent
func WithSubAgents(agents ...adk.Agent) Option {
	return func(c *Config) {
		// Store in a custom field - would need to extend Config
	}
}

// createMultiAgent creates a multi-agent with sub-agent transfers
func (f *Factory) createMultiAgent(ctx context.Context, cfg *Config) (adk.Agent, error) {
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
		name = "multi-agent"
	}

	description := cfg.Description
	if description == "" {
		description = "A multi-agent that coordinates with sub-agents to complete tasks."
	}

	toolsConfig := adk.ToolsConfig{}
	toolsConfig.Tools = tools

	// Create the main agent
	mainAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:          name,
		Description:   description,
		Model:         tcm,
		ToolsConfig:   toolsConfig,
		MaxIterations: cfg.MaxIterations,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create multi-agent: %w", err)
	}

	return mainAgent, nil
}

// SetupMultiAgent configures sub-agents for a multi-agent setup
func SetupMultiAgent(ctx context.Context, mainAgent adk.Agent, subAgents ...adk.Agent) (adk.Agent, error) {
	return adk.SetSubAgents(ctx, mainAgent, subAgents)
}
