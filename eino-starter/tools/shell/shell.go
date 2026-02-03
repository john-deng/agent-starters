package shell

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ShellArgs represents the JSON arguments for shell tool
type ShellArgs struct {
	Command    string `json:"command"`
	WorkingDir string `json:"working_dir,omitempty"`
}

// Tool provides shell command execution capabilities
type Tool struct {
	allowedCommands []string
	workingDir      string
}

// Config holds shell tool configuration
type Config struct {
	AllowedCommands []string
	WorkingDir      string
}

// NewTool creates a new shell tool
func NewTool(cfg Config) *Tool {
	if cfg.WorkingDir == "" {
		cfg.WorkingDir = "/tmp"
	}
	return &Tool{
		allowedCommands: cfg.AllowedCommands,
		workingDir:      cfg.WorkingDir,
	}
}

// Info returns tool metadata
func (t *Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "shell",
		Desc: "Execute shell commands. Use with caution.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"command": {
				Type:     schema.String,
				Desc:     "The shell command to execute",
				Required: true,
			},
			"working_dir": {
				Type: schema.String,
				Desc: "Working directory for command execution",
			},
		}),
	}, nil
}

// InvokableRun executes the shell command
func (t *Tool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	// Parse JSON arguments
	var shellArgs ShellArgs
	if err := json.Unmarshal([]byte(args), &shellArgs); err != nil {
		// Fallback: treat args as raw command
		shellArgs.Command = strings.TrimSpace(args)
	}

	command := strings.TrimSpace(shellArgs.Command)
	if command == "" {
		return "", fmt.Errorf("empty command")
	}

	// Check if command is allowed
	if len(t.allowedCommands) > 0 {
		allowed := false
		cmdParts := strings.Fields(command)
		if len(cmdParts) > 0 {
			for _, ac := range t.allowedCommands {
				if cmdParts[0] == ac {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			return "", fmt.Errorf("command not allowed: %s", cmdParts[0])
		}
	}

	// Use working dir from args if provided, otherwise use default
	workingDir := t.workingDir
	if shellArgs.WorkingDir != "" {
		workingDir = shellArgs.WorkingDir
	}

	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	output := stdout.String()
	if stderr.Len() > 0 {
		output += "\nStderr: " + stderr.String()
	}

	if err != nil {
		return output, fmt.Errorf("command failed: %w", err)
	}

	if output == "" {
		output = "Command executed successfully (no output)"
	}

	return output, nil
}

var _ tool.InvokableTool = (*Tool)(nil)
