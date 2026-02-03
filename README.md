# eino-starter

`eino-starter` is a Go starter library for building **LLM-powered agents** using the [Eino](https://github.com/hidevopsio/agent-starters) ecosystem. It provides:

- Auto-configuration via **HiBoot**
- Pluggable **LLM providers** (OpenAI, Azure OpenAI, Anthropic, Ollama)
- A registry of **tools** (HTTP, shell, file, git, web search)
- Multiple **agent patterns** (ReAct, Plan-Execute, Supervisor, Multi-agent, Deep)

This project is designed to be embedded into your Go applications to quickly bootstrap production-ready AI agents.

---

## Features

### ✅ LLM Providers

Automatically registers providers based on configuration:

- **OpenAI**
- **Azure OpenAI**
- **Anthropic (Claude)**
- **Ollama** (local models)

A default provider can be selected, and multiple providers may coexist.

### ✅ Agent Patterns

The starter includes several agent execution strategies:

- **ReAct** – Reason + Act loop
- **Plan & Execute** – planning step followed by execution
- **Supervisor** – coordinator agent delegating to sub-agents
- **Multi-agent** – multiple agents collaborating
- **Deep Agent** – hierarchical / recursive reasoning

### ✅ Built-in Tools

Agents can be equipped with tools, enabled selectively:

- `http` – make HTTP requests
- `shell` – execute shell commands (restricted)
- `file` – read/write files
- `git` – interact with git repositories
- `websearch` – perform web searches

### ✅ HiBoot Auto Configuration

Uses HiBoot's `@AutoConfiguration` and `@ConfigurationProperties` to:

- Automatically register providers, tools, and agents
- Load configuration from YAML / JSON / environment variables

---

## Installation

```bash
go get github.com/hidevopsio/agent-starters/eino
```

---

## Quick Start

Import the starter in your HiBoot application:

```go
import _ "github.com/hidevopsio/agent-starters/eino"
```

The following components will be auto-registered:

- `*provider.Registry`
- `*tools.Registry`
- `*agent.Factory`

You can then create agents programmatically using the factory.

---

## Configuration

All configuration is prefixed with `eino`.

### Example (YAML)

```yaml
eino:
  default-provider: openai

  providers:
    openai:
      api-key: ${OPENAI_API_KEY}
      model: gpt-4

    anthropic:
      api-key: ${ANTHROPIC_API_KEY}
      model: claude-3-opus-20240229

    ollama:
      base-url: http://localhost:11434
      model: llama3

  agent:
    max-iterations: 10
    timeout: 60

  tools:
    enabled: [http, shell, file, git, websearch]

    shell:
      allowed-commands:
        - ls
        - cat
      working-dir: /tmp

    file:
      base-path: /tmp

    http:
      timeout: 30
      max-response-size: 1048576

    git:
      working-dir: /workspace
```

---

## Providers

### OpenAI

```yaml
eino:
  providers:
    openai:
      api-key: YOUR_API_KEY
      model: gpt-4
      base-url: https://api.openai.com/v1
```

### Azure OpenAI

```yaml
eino:
  providers:
    azure:
      api-key: YOUR_API_KEY
      endpoint: https://xxx.openai.azure.com
      deployment: gpt-4
      api-version: 2024-02-15-preview
```

### Anthropic

```yaml
eino:
  providers:
    anthropic:
      api-key: YOUR_API_KEY
      model: claude-3-opus-20240229
```

### Ollama (Local)

```yaml
eino:
  providers:
    ollama:
      base-url: http://localhost:11434
      model: llama3
```

---

## Tools

Tools are **disabled selectively** using the `enabled` list. If the list is empty, all tools are enabled by default.

| Tool | Description |
|-----|------------|
| http | HTTP requests with timeout & size limits |
| shell | Restricted shell command execution |
| file | File read/write under a base path |
| git | Git repository operations |
| websearch | Search the web |

---

## Architecture

```
┌────────────────────┐
│  HiBoot App        │
│                    │
│  ┌──────────────┐  │
│  │ Provider     │◄─┼── OpenAI / Azure / Anthropic / Ollama
│  │ Registry     │  │
│  └──────────────┘  │
│        ▲            │
│        │            │
│  ┌──────────────┐  │
│  │ Agent        │  │
│  │ Factory      │  │
│  └──────────────┘  │
│        ▲            │
│        │            │
│  ┌──────────────┐  │
│  │ Tool         │◄─┼── HTTP / Shell / File / Git / Web
│  │ Registry     │  │
│  └──────────────┘  │
└────────────────────┘
```

---

## Examples

See the [`examples`](./eino-starter/examples) directory for usage samples and agent implementations.

---

## Security Notes

- **Shell tool** is restricted to explicitly allowed commands
- **File tool** is sandboxed to a base directory
- **HTTP tool** enforces timeouts and response size limits

Always review enabled tools in production environments.

---

## License

MIT License © Hidevops