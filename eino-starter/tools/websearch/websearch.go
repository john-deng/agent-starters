package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// Tool provides web search capabilities
type Tool struct {
	client    *http.Client
	searchURL string
	apiKey    string
}

// Config holds web search tool configuration
type Config struct {
	SearchURL string // e.g., DuckDuckGo, SearXNG instance
	APIKey    string
	Timeout   time.Duration
}

// NewTool creates a new web search tool
func NewTool(cfg Config) *Tool {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.SearchURL == "" {
		cfg.SearchURL = "https://api.duckduckgo.com/"
	}
	return &Tool{
		client:    &http.Client{Timeout: cfg.Timeout},
		searchURL: cfg.SearchURL,
		apiKey:    cfg.APIKey,
	}
}

// Info returns tool metadata
func (t *Tool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "websearch",
		Desc: "Search the web for information.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"query": {
				Type:     schema.String,
				Desc:     "Search query",
				Required: true,
			},
			"num_results": {
				Type:     schema.Integer,
				Desc:     "Number of results to return (default: 5)",
				Required: false,
			},
		}),
	}, nil
}

// SearchArgs holds parsed search arguments
type SearchArgs struct {
	Query      string `json:"query"`
	NumResults int    `json:"num_results"`
}

// InvokableRun executes web search
func (t *Tool) InvokableRun(ctx context.Context, args string, opts ...tool.Option) (string, error) {
	var searchArgs SearchArgs
	if err := json.Unmarshal([]byte(args), &searchArgs); err != nil {
		return "", fmt.Errorf("failed to parse arguments: %w", err)
	}

	if searchArgs.Query == "" {
		return "", fmt.Errorf("query is required")
	}
	if searchArgs.NumResults == 0 {
		searchArgs.NumResults = 5
	}

	// Build search URL (DuckDuckGo instant answer API)
	searchURL := fmt.Sprintf("%s?q=%s&format=json&no_html=1",
		t.searchURL, url.QueryEscape(searchArgs.Query))

	req, err := http.NewRequestWithContext(ctx, "GET", searchURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return string(body), nil
}

var _ tool.InvokableTool = (*Tool)(nil)
