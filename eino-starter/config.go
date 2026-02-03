package eino

import (
	"github.com/hidevopsio/hiboot/pkg/at"
)

// Properties holds all eino-starter configuration
type Properties struct {
	at.ConfigurationProperties `value:"eino"`

	DefaultProvider string          `json:"default-provider" default:"openai"`
	Providers       ProvidersConfig `json:"providers"`
	Agent           AgentConfig     `json:"agent"`
	Tools           ToolsConfig     `json:"tools"`
}

// ProvidersConfig holds configuration for all LLM providers
type ProvidersConfig struct {
	OpenAI    OpenAIConfig    `json:"openai"`
	Azure     AzureConfig     `json:"azure"`
	Anthropic AnthropicConfig `json:"anthropic"`
	Ollama    OllamaConfig    `json:"ollama"`
}

// OpenAIConfig holds OpenAI provider configuration
type OpenAIConfig struct {
	APIKey  string `json:"api-key"`
	Model   string `json:"model" default:"gpt-4"`
	BaseURL string `json:"base-url" default:"https://api.openai.com/v1"`
}

// AzureConfig holds Azure OpenAI provider configuration
type AzureConfig struct {
	APIKey     string `json:"api-key"`
	Endpoint   string `json:"endpoint"`
	Deployment string `json:"deployment"`
	APIVersion string `json:"api-version" default:"2024-02-15-preview"`
}

// AnthropicConfig holds Anthropic provider configuration
type AnthropicConfig struct {
	APIKey string `json:"api-key"`
	Model  string `json:"model" default:"claude-3-opus-20240229"`
}

// OllamaConfig holds Ollama (local) provider configuration
type OllamaConfig struct {
	BaseURL string `json:"base-url"`
	Model   string `json:"model" default:"llama3"`
}

// AgentConfig holds agent-related configuration
type AgentConfig struct {
	DefaultPattern string `json:"default-pattern" default:"react"`
	MaxIterations  int    `json:"max-iterations" default:"10"`
	Timeout        int    `json:"timeout" default:"60"` // timeout in seconds
}

// ToolsConfig holds tools-related configuration
type ToolsConfig struct {
	Enabled []string    `json:"enabled"`
	Shell   ShellConfig `json:"shell"`
	HTTP    HTTPConfig  `json:"http"`
	File    FileConfig  `json:"file"`
	Git     GitConfig   `json:"git"`
}

// GitConfig holds git tool configuration
type GitConfig struct {
	WorkingDir string `json:"working-dir"`
}

// FileConfig holds file tool configuration
type FileConfig struct {
	BasePath string `json:"base-path" default:"/tmp"`
}

// ShellConfig holds shell tool configuration
type ShellConfig struct {
	AllowedCommands []string `json:"allowed-commands"`
	WorkingDir      string   `json:"working-dir" default:"/tmp"`
}

// HTTPConfig holds HTTP tool configuration
type HTTPConfig struct {
	Timeout         int   `json:"timeout" default:"30"` // timeout in seconds
	MaxResponseSize int64 `json:"max-response-size" default:"1048576"`
}
