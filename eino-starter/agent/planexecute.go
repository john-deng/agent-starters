package agent

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/planexecute"
)

// createPlanExecuteAgent creates a Plan-Execute agent for sequential orchestration
// Note: The plan-execute pattern requires Planner, Executor, and Replanner agents.
// This creates a simplified version; use NewPlanExecuteSystem for full setup.
func (f *Factory) createPlanExecuteAgent(ctx context.Context, cfg *Config) (adk.Agent, error) {
	// Create base agents for the plan-execute system
	plannerCfg := &Config{
		Name:          cfg.Name + "-planner",
		Description:   "Plans the steps needed to complete a task.",
		Provider:      cfg.Provider,
		MaxIterations: cfg.MaxIterations,
	}
	planner, err := f.createReActAgent(ctx, plannerCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create planner agent: %w", err)
	}

	executorCfg := &Config{
		Name:          cfg.Name + "-executor",
		Description:   "Executes individual steps of a plan using available tools.",
		Provider:      cfg.Provider,
		Tools:         cfg.Tools,
		MaxIterations: cfg.MaxIterations,
	}
	executor, err := f.createReActAgent(ctx, executorCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create executor agent: %w", err)
	}

	replannerCfg := &Config{
		Name:          cfg.Name + "-replanner",
		Description:   "Adjusts the plan based on execution results.",
		Provider:      cfg.Provider,
		MaxIterations: cfg.MaxIterations,
	}
	replanner, err := f.createReActAgent(ctx, replannerCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create replanner agent: %w", err)
	}

	// Create the plan-execute agent
	agent, err := planexecute.New(ctx, &planexecute.Config{
		Planner:       planner,
		Executor:      executor,
		Replanner:     replanner,
		MaxIterations: cfg.MaxIterations,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Plan-Execute agent: %w", err)
	}

	return agent, nil
}
