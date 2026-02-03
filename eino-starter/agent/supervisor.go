package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/supervisor"
)

// createSupervisorAgent creates a Supervisor agent for hierarchical coordination
// Note: The supervisor pattern requires pre-created supervisor and sub-agents.
// This creates a basic supervisor; use NewSupervisorSystem for full setup.
func (f *Factory) createSupervisorAgent(ctx context.Context, cfg *Config) (adk.Agent, error) {
	// First create a ReAct agent to act as the supervisor
	supervisorAgent, err := f.createReActAgent(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create supervisor base agent: %w", err)
	}

	// Create the supervisor system (without sub-agents initially)
	agent, err := supervisor.New(ctx, &supervisor.Config{
		Supervisor: supervisorAgent,
		SubAgents:  []adk.Agent{},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Supervisor agent: %w", err)
	}

	return agent, nil
}

// NewSupervisorSystem creates a complete supervisor system with sub-agents
func (f *Factory) NewSupervisorSystem(ctx context.Context, supervisorCfg *Config, subAgents ...adk.Agent) (adk.Agent, error) {
	supervisorAgent, err := f.createReActAgent(ctx, supervisorCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create supervisor base agent: %w", err)
	}

	return supervisor.New(ctx, &supervisor.Config{
		Supervisor: supervisorAgent,
		SubAgents:  subAgents,
	})
}
