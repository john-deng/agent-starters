package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Config holds HTTP tool configuration
type Config struct {
	Timeout         time.Duration
	MaxResponseSize int64
}

// Tool makes HTTP requests
type Tool struct {
	config Config
	client *http.Client
}

// NewTool creates a new HTTP tool
func NewTool(config Config) *Tool {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.MaxResponseSize == 0 {
		config.MaxResponseSize = 1024 * 1024 // 1MB
	}
	return &Tool{
		config: config,
		client: &http.Client{Timeout: config.Timeout},
	}
}

// Info returns the tool information
func (t *Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "http",
		Desc: "Make HTTP requests to external APIs or websites.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"method": {
				Type:     schema.String,
				Desc:     "HTTP method (GET, POST, PUT, DELETE)",
				Required: true,
			},
			"url": {
				Type:     schema.String,
				Desc:     "The URL to request",
				Required: true,
			},
			"body": {
				Type:     schema.String,
				Desc:     "Request body (for POST/PUT)",
				Required: false,
			},
		}),
	}, nil
}

// RequestArgs holds parsed request arguments
type RequestArgs struct {
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Body    string            `json:"body"`
	Headers map[string]string `json:"headers"`
}

// InvokableRun executes the tool
func (t *Tool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	var reqArgs RequestArgs
	if err := json.Unmarshal([]byte(args), &reqArgs); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	if reqArgs.URL == "" {
		return "", fmt.Errorf("url is required")
	}
	if reqArgs.Method == "" {
		reqArgs.Method = "GET"
	}

	var bodyReader io.Reader
	if reqArgs.Body != "" {
		bodyReader = strings.NewReader(reqArgs.Body)
	}

	req, err := http.NewRequestWithContext(ctx, reqArgs.Method, reqArgs.URL, bodyReader)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	for k, v := range reqArgs.Headers {
		req.Header.Set(k, v)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, t.config.MaxResponseSize))
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return fmt.Sprintf("Status: %d\nBody: %s", resp.StatusCode, string(body)), nil
}

var _ tool.InvokableTool = (*Tool)(nil)
