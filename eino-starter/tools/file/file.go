package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Tool provides file system operations
type Tool struct {
	basePath string
}

// Config holds file tool configuration
type Config struct {
	BasePath string
}

// Args represents the file tool arguments
type Args struct {
	Operation string `json:"operation"`
	Path      string `json:"path"`
	Content   string `json:"content,omitempty"`
}

// NewTool creates a new file tool
func NewTool(cfg Config) *Tool {
	if cfg.BasePath == "" {
		cfg.BasePath = "/tmp"
	}
	return &Tool{basePath: cfg.BasePath}
}

// Info returns tool metadata
func (t *Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "file",
		Desc: "File system operations. Operations: read (read file content), write (write content to file), list (list directory contents), exists (check if path exists).",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operation": {
				Type:     schema.String,
				Desc:     "Operation: read, write, list, exists",
				Required: true,
			},
			"path": {
				Type:     schema.String,
				Desc:     "File or directory path (relative to base path)",
				Required: true,
			},
			"content": {
				Type: schema.String,
				Desc: "Content to write (required for write operation)",
			},
		}),
	}, nil
}

// InvokableRun executes file operations
func (t *Tool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	var fileArgs Args
	if err := json.Unmarshal([]byte(args), &fileArgs); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	// Resolve path relative to base path
	path := filepath.Join(t.basePath, fileArgs.Path)

	// Security check: ensure path is within base path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("invalid path: %w", err)
	}
	absBase, err := filepath.Abs(t.basePath)
	if err != nil {
		return "", fmt.Errorf("invalid base path: %w", err)
	}
	if !strings.HasPrefix(absPath, absBase) {
		return "", fmt.Errorf("path traversal not allowed: path must be within %s", t.basePath)
	}

	switch fileArgs.Operation {
	case "read":
		return t.read(absPath)
	case "write":
		return t.write(absPath, fileArgs.Content)
	case "list":
		return t.list(absPath)
	case "exists":
		return t.exists(absPath)
	default:
		return "", fmt.Errorf("unknown operation: %s (supported: read, write, list, exists)", fileArgs.Operation)
	}
}

func (t *Tool) read(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	return string(content), nil
}

func (t *Tool) write(path, content string) (string, error) {
	// Create parent directories if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}
	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
}

func (t *Tool) list(path string) (string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return "", fmt.Errorf("failed to list directory: %w", err)
	}

	var result []string
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		typeStr := "file"
		if entry.IsDir() {
			typeStr = "dir"
		}
		result = append(result, fmt.Sprintf("%s\t%s\t%d bytes", entry.Name(), typeStr, info.Size()))
	}
	if len(result) == 0 {
		return "Directory is empty", nil
	}
	return strings.Join(result, "\n"), nil
}

func (t *Tool) exists(path string) (string, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "false", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to check path: %w", err)
	}
	if info.IsDir() {
		return "true (directory)", nil
	}
	return "true (file)", nil
}

var _ tool.InvokableTool = (*Tool)(nil)
