package eino

import (
	"context"
	"time"

	"github.com/hidevopsio/hiboot/pkg/app"
	"github.com/hidevopsio/hiboot/pkg/at"

	"github.com/hidevopsio/agent-starters/eino/agent"
	"github.com/hidevopsio/agent-starters/eino/provider"
	"github.com/hidevopsio/agent-starters/eino/provider/anthropic"
	"github.com/hidevopsio/agent-starters/eino/provider/azure"
	"github.com/hidevopsio/agent-starters/eino/provider/ollama"
	"github.com/hidevopsio/agent-starters/eino/provider/openai"
	"github.com/hidevopsio/agent-starters/eino/tools"
	"github.com/hidevopsio/agent-starters/eino/tools/file"
	"github.com/hidevopsio/agent-starters/eino/tools/git"
	httptool "github.com/hidevopsio/agent-starters/eino/tools/http"
	"github.com/hidevopsio/agent-starters/eino/tools/shell"
	"github.com/hidevopsio/agent-starters/eino/tools/websearch"
)

const Profile = "eino"

type configuration struct {
	at.AutoConfiguration `value:"eino"`

	Properties *Properties
}

func init() {
	app.Register(newConfiguration, new(Properties))
}

func newConfiguration(Properties *Properties) *configuration {
	return &configuration{Properties: Properties}
}

// ProviderRegistry creates and configures the provider registry
func (c *configuration) ProviderRegistry() *provider.Registry {
	config := c.Properties
	if config == nil {
		config = &Properties{}
	}
	ctx := context.Background()
	registry := provider.NewRegistry()

	// Register OpenAI provider if configured
	if config.Providers.OpenAI.APIKey != "" {
		p, err := openai.NewProvider(ctx, openai.Config{
			APIKey:  config.Providers.OpenAI.APIKey,
			Model:   config.Providers.OpenAI.Model,
			BaseURL: config.Providers.OpenAI.BaseURL,
		})
		if err == nil {
			registry.Register(p)
		}
	}

	// Register Azure provider if configured
	if config.Providers.Azure.APIKey != "" {
		p, err := azure.NewProvider(ctx, azure.Config{
			APIKey:     config.Providers.Azure.APIKey,
			Endpoint:   config.Providers.Azure.Endpoint,
			Deployment: config.Providers.Azure.Deployment,
			APIVersion: config.Providers.Azure.APIVersion,
		})
		if err == nil {
			registry.Register(p)
		}
	}

	// Register Anthropic provider if configured
	if config.Providers.Anthropic.APIKey != "" {
		p, err := anthropic.NewProvider(ctx, anthropic.Config{
			APIKey: config.Providers.Anthropic.APIKey,
			Model:  config.Providers.Anthropic.Model,
		})
		if err == nil {
			registry.Register(p)
		}
	}

	// Register Ollama provider if configured
	if config.Providers.Ollama.BaseURL != "" {
		p, err := ollama.NewProvider(ctx, ollama.Config{
			BaseURL: config.Providers.Ollama.BaseURL,
			Model:   config.Providers.Ollama.Model,
		})
		if err == nil {
			registry.Register(p)
		}
	}

	// Set default provider
	if config.DefaultProvider != "" {
		registry.SetDefault(config.DefaultProvider)
	}

	return registry
}

// ToolRegistry creates and configures the tool registry
func (c *configuration) ToolRegistry() *tools.Registry {
	config := c.Properties
	if config == nil {
		config = &Properties{}
	}
	registry := tools.NewRegistry()

	// Helper to check if tool is enabled
	isEnabled := func(name string) bool {
		for _, t := range config.Tools.Enabled {
			if t == name {
				return true
			}
		}
		return len(config.Tools.Enabled) == 0 // All enabled if none specified
	}

	// Register HTTP tool
	if isEnabled("http") {
		registry.Register(httptool.NewTool(httptool.Config{
			Timeout:         time.Duration(config.Tools.HTTP.Timeout) * time.Second,
			MaxResponseSize: config.Tools.HTTP.MaxResponseSize,
		}))
	}

	// Register shell tool
	if isEnabled("shell") {
		registry.Register(shell.NewTool(shell.Config{
			AllowedCommands: config.Tools.Shell.AllowedCommands,
			WorkingDir:      config.Tools.Shell.WorkingDir,
		}))
	}

	// Register file tool
	if isEnabled("file") {
		registry.Register(file.NewTool(file.Config{
			BasePath: config.Tools.File.BasePath,
		}))
	}

	// Register git tool
	if isEnabled("git") {
		registry.Register(git.NewTool(git.Config{
			WorkingDir: config.Tools.Git.WorkingDir,
		}))
	}

	// Register websearch tool
	if isEnabled("websearch") {
		registry.Register(websearch.NewTool(websearch.Config{}))
	}

	return registry
}

// AgentFactory creates the agent factory
func (c *configuration) AgentFactory(
	providerRegistry *provider.Registry,
	toolRegistry *tools.Registry,
) *agent.Factory {
	config := c.Properties
	if config == nil {
		config = &Properties{}
	}
	return agent.NewFactory(providerRegistry, toolRegistry, &agent.Config{
		MaxIterations: config.Agent.MaxIterations,
		Timeout:       time.Duration(config.Agent.Timeout) * time.Second,
	})
}
