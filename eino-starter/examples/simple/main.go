package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/adk"

	"github.com/hidevopsio/agent-starters/eino/agent"
	"github.com/hidevopsio/agent-starters/eino/provider"
	"github.com/hidevopsio/agent-starters/eino/tools"
	httptool "github.com/hidevopsio/agent-starters/eino/tools/http"
	"github.com/hidevopsio/agent-starters/eino/tools/shell"
)

// Example: Using eino-starter without Hiboot
// For Hiboot integration, just import _ "github.com/hidevopsio/agent-starters/eino-starter"
// and inject *agent.Factory

func main() {
	ctx := context.Background()

	// 1. Setup provider registry
	providerRegistry := provider.NewRegistry()

	// In real usage, create provider from config:
	// p, _ := openai.NewProvider(ctx, openai.Config{APIKey: os.Getenv("OPENAI_API_KEY")})
	// providerRegistry.Register(p)

	// 2. Setup tool registry
	toolRegistry := tools.NewRegistry()
	toolRegistry.Register(httptool.NewTool(httptool.Config{}))
	toolRegistry.Register(shell.NewTool(shell.Config{WorkingDir: "/tmp"}))

	// 3. Create agent factory
	factory := agent.NewFactory(providerRegistry, toolRegistry, &agent.Config{
		MaxIterations: 10,
	})

	// 4. Create a ReAct agent
	reactAgent, err := factory.ReAct(ctx,
		agent.WithName("my-assistant"),
		agent.WithTools("http", "shell"),
	)
	if err != nil {
		fmt.Printf("Failed to create agent: %v\n", err)
		return
	}

	// 5. Run the agent
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: reactAgent})
	iter := runner.Query(ctx, "What is the current date?")

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		fmt.Printf("Event: %+v\n", event)
	}
}
