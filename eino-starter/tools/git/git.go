package git

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Tool provides git operations
type Tool struct {
	workingDir string
}

// Config holds git tool configuration
type Config struct {
	WorkingDir string
}

// NewTool creates a new git tool
func NewTool(cfg Config) *Tool {
	return &Tool{workingDir: cfg.WorkingDir}
}

// Info returns tool metadata
func (t *Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "git",
		Desc: "Execute git commands: status, log, diff, branch, checkout, add, commit.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"command": {
				Type:     schema.String,
				Desc:     "Git command (status, log, diff, branch, checkout, add, commit)",
				Required: true,
			},
			"args": {
				Type:     schema.String,
				Desc:     "Additional arguments for the git command",
				Required: false,
			},
		}),
	}, nil
}

// GitArgs holds parsed git arguments
type GitArgs struct {
	Command string `json:"command"`
	Args    string `json:"args"`
}

// InvokableRun executes git commands
func (t *Tool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	var gitArgs GitArgs
	if err := json.Unmarshal([]byte(args), &gitArgs); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	allowedCommands := map[string]bool{
		"status": true, "log": true, "diff": true,
		"branch": true, "checkout": true, "add": true, "commit": true,
	}

	if !allowedCommands[gitArgs.Command] {
		return "", fmt.Errorf("git command not allowed: %s", gitArgs.Command)
	}

	cmdArgs := []string{gitArgs.Command}
	if gitArgs.Args != "" {
		cmdArgs = append(cmdArgs, gitArgs.Args)
	}

	cmd := exec.CommandContext(ctx, "git", cmdArgs...)
	if t.workingDir != "" {
		cmd.Dir = t.workingDir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\nStderr: " + stderr.String()
	}

	if err != nil {
		return output, fmt.Errorf("git command failed: %w", err)
	}

	return output, nil
}

var _ tool.InvokableTool = (*Tool)(nil)
