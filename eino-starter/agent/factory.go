package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"

	"github.com/hidevopsio/agent-starters/eino/provider"
	"github.com/hidevopsio/agent-starters/eino/tools"
	"github.com/hidevopsio/agent-starters/eino/tools/file"
	"github.com/hidevopsio/agent-starters/eino/tools/git"
	"github.com/hidevopsio/agent-starters/eino/tools/shell"
)

// PatternType represents the agent pattern type
type PatternType string

const (
	PatternReAct       PatternType = "react"
	PatternMultiAgent  PatternType = "multiagent"
	PatternDeep        PatternType = "deep"
	PatternSupervisor  PatternType = "supervisor"
	PatternPlanExecute PatternType = "planexecute"
)

// Config holds agent configuration
type Config struct {
	Name          string
	Description   string
	Provider      string
	Tools         []string
	MaxIterations int
	Timeout       time.Duration
	WorkingDir    string
}

// Factory creates agents based on pattern type
type Factory struct {
	providerRegistry *provider.Registry
	toolRegistry     *tools.Registry
	defaultConfig    *Config
}

// NewFactory creates a new agent factory
func NewFactory(pr *provider.Registry, tr *tools.Registry, cfg *Config) *Factory {
	if cfg == nil {
		cfg = &Config{
			MaxIterations: 10,
			Timeout:       60 * time.Second,
		}
	}
	return &Factory{
		providerRegistry: pr,
		toolRegistry:     tr,
		defaultConfig:    cfg,
	}
}

// Option configures agent creation
type Option func(*Config)

// WithName sets the agent name
func WithName(name string) Option {
	return func(c *Config) {
		c.Name = name
	}
}

// WithProvider sets the provider to use
func WithProvider(name string) Option {
	return func(c *Config) {
		c.Provider = name
	}
}

// WithTools sets tools by name
func WithTools(names ...string) Option {
	return func(c *Config) {
		c.Tools = names
	}
}

// WithMaxIterations sets max iterations
func WithMaxIterations(n int) Option {
	return func(c *Config) {
		c.MaxIterations = n
	}
}

// WithTimeout sets timeout
func WithTimeout(d time.Duration) Option {
	return func(c *Config) {
		c.Timeout = d
	}
}

// WithDescription sets the agent description
func WithDescription(desc string) Option {
	return func(c *Config) {
		c.Description = desc
	}
}

// WithWorkingDir sets the working directory for shell and git tools
func WithWorkingDir(dir string) Option {
	return func(c *Config) {
		c.WorkingDir = dir
	}
}

// applyOptions applies options to create config
func (f *Factory) applyOptions(opts ...Option) *Config {
	cfg := &Config{
		Name:          f.defaultConfig.Name,
		Description:   f.defaultConfig.Description,
		Provider:      f.defaultConfig.Provider,
		Tools:         f.defaultConfig.Tools,
		MaxIterations: f.defaultConfig.MaxIterations,
		Timeout:       f.defaultConfig.Timeout,
		WorkingDir:    f.defaultConfig.WorkingDir,
	}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// getProvider returns the provider for the config
func (f *Factory) getProvider(cfg *Config) (*provider.Provider, error) {
	if cfg.Provider != "" {
		return f.providerRegistry.Get(cfg.Provider)
	}
	p := f.providerRegistry.Default()
	if p == nil {
		return nil, fmt.Errorf("no default provider configured")
	}
	return p, nil
}

// getTools returns tools for the config
func (f *Factory) getTools(cfg *Config) []tool.BaseTool {
	var baseTools []tool.BaseTool
	if len(cfg.Tools) == 0 {
		baseTools = f.toolRegistry.All()
	} else {
		baseTools = f.toolRegistry.GetByNames(cfg.Tools...)
	}

	// If no custom working dir, return tools as-is
	if cfg.WorkingDir == "" {
		return baseTools
	}

	// Replace shell, git, and file tools with custom working dir versions
	result := make([]tool.BaseTool, 0, len(baseTools))
	for _, t := range baseTools {
		info, _ := t.Info(context.Background())
		switch info.Name {
		case "shell":
			result = append(result, shell.NewTool(shell.Config{WorkingDir: cfg.WorkingDir}))
		case "git":
			result = append(result, git.NewTool(git.Config{WorkingDir: cfg.WorkingDir}))
		case "file":
			result = append(result, file.NewTool(file.Config{BasePath: cfg.WorkingDir}))
		default:
			result = append(result, t)
		}
	}
	return result
}

// Create builds an agent by pattern name
func (f *Factory) Create(ctx context.Context, pattern PatternType, opts ...Option) (adk.Agent, error) {
	cfg := f.applyOptions(opts...)

	switch pattern {
	case PatternReAct:
		return f.createReActAgent(ctx, cfg)
	case PatternMultiAgent:
		return f.createMultiAgent(ctx, cfg)
	case PatternDeep:
		return f.createDeepAgent(ctx, cfg)
	case PatternSupervisor:
		return f.createSupervisorAgent(ctx, cfg)
	case PatternPlanExecute:
		return f.createPlanExecuteAgent(ctx, cfg)
	default:
		return nil, fmt.Errorf("unknown pattern: %s", pattern)
	}
}

// ReAct creates a ReAct agent
func (f *Factory) ReAct(ctx context.Context, opts ...Option) (adk.Agent, error) {
	return f.Create(ctx, PatternReAct, opts...)
}

// MultiAgent creates a multi-agent
func (f *Factory) MultiAgent(ctx context.Context, opts ...Option) (adk.Agent, error) {
	return f.Create(ctx, PatternMultiAgent, opts...)
}

// Deep creates a deep agent
func (f *Factory) Deep(ctx context.Context, opts ...Option) (adk.Agent, error) {
	return f.Create(ctx, PatternDeep, opts...)
}

// Supervisor creates a supervisor agent
func (f *Factory) Supervisor(ctx context.Context, opts ...Option) (adk.Agent, error) {
	return f.Create(ctx, PatternSupervisor, opts...)
}

// PlanExecute creates a plan-execute agent
func (f *Factory) PlanExecute(ctx context.Context, opts ...Option) (adk.Agent, error) {
	return f.Create(ctx, PatternPlanExecute, opts...)
}
