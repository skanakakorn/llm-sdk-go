# Unified LLM Go SDK

A provider-agnostic Go SDK for interacting with Large Language Model providers.
Write code once, switch providers easily.

## Supported Providers

| Provider | Status | Models |
|----------|--------|--------|
| OpenAI | ✅ Supported | gpt-4o, gpt-4o-mini, gpt-4-turbo, etc. |
| Claude | ✅ Supported | claude-opus-4-6, claude-sonnet-4-6, claude-haiku-4-5, etc. |
| Gemini | ✅ Supported | gemini-2.0-flash, gemini-1.5-pro, etc. |

## Features

- 🔄 **Provider-agnostic API** - Unified interface for all providers
- 📡 **Streaming support** - Real-time token streaming with SSE
- 🛠️ **Tool/Function calling** - Define and handle tool calls
- 🔁 **Automatic retries** - Exponential backoff with jitter
- 🔒 **Thread-safe** - Safe for concurrent use
- 📊 **Observability ready** - Logging, tracing, and metrics interfaces

## Quick Start

### Installation

```bash
go get github.com/skanakakorn/llm-sdk-go
```

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "github.com/skanakakorn/llm-sdk-go"
    "github.com/skanakakorn/llm-sdk-go/openai"
)

func main() {
    // Create client and register OpenAI adapter
    client := llm.NewClient(llm.DefaultClientConfig())
    client.RegisterAdapter(llm.ProviderOpenAI, openai.NewAdapter("your-api-key", ""))

    // Generate a response
    resp, _ := client.Generate(context.Background(), &llm.Request{
        Model:    "openai:gpt-4o-mini",
        Messages: []llm.Message{llm.NewTextMessage(llm.RoleUser, "Hello!")},
    })

    fmt.Println(resp.Output[0].Content[0].Text)
}
```

## Project Structure

```
llm-sdk-go/
├── types.go             # Core types (Message, Request, Response)
├── client.go            # Client interface
├── unified_client.go    # Main client implementation
├── config.go            # Configuration types
├── errors.go            # Error types
├── openai/              # OpenAI provider adapter
│   ├── adapter.go
│   ├── stream.go
│   └── helpers.go
├── claude/              # Anthropic Claude provider adapter
│   ├── adapter.go
│   ├── stream.go
│   └── helpers.go
├── gemini/              # Google Gemini provider adapter
│   ├── adapter.go
│   ├── stream.go
│   └── helpers.go
├── examples/            # Example applications
│   ├── simple_example/  # SDK features demo (all providers)
│   └── chat/            # Interactive chat app
└── sdk_spec_1.0.txt     # SDK specification
```

## Running Examples

### Prerequisites

- Go 1.22+
- API Key for your chosen provider (OpenAI, Claude, or Gemini)

### Setup

```bash
# OpenAI
export OPENAI_API_KEY="sk-your-key-here"
export OPENAI_MODEL="gpt-4o-mini"  # Optional
export OPENAI_BASE_URL="https://api.openai.com/v1"  # Optional, for custom endpoints

# Claude (Anthropic)
export ANTHROPIC_API_KEY="sk-ant-your-key-here"
export ANTHROPIC_BASE_URL="https://api.anthropic.com"  # Optional

# Gemini (Google)
export GEMINI_API_KEY="your-gemini-key-here"
export GEMINI_BASE_URL=""  # Optional
```

### Custom Endpoints

Use provider-specific `*_BASE_URL` environment variables to connect to:
- Azure OpenAI
- Local models (Ollama, LM Studio)
- API proxies
- Any provider-compatible endpoint

### Simple Examples

```bash
cd examples/simple_example
go build .
./simple_example
```

Demonstrates:
- Simple text generation
- Streaming responses
- Multi-turn conversations
- System prompts
- Tool/Function calling

### Interactive Chat

```bash
cd examples/chat
go build .
./chat
```

Features:
- Real-time streaming
- Conversation memory
- Custom system prompts
- Commands: `/quit`, `/clear`, `/history`

## Model Format

Models use the `provider:model` format:

```go
"openai:gpt-4o"                      // OpenAI GPT-4o
"openai:gpt-4o-mini"                 // OpenAI GPT-4o Mini
"claude:claude-opus-4-6"             // Claude Opus 4.6
"claude:claude-sonnet-4-6"           // Claude Sonnet 4.6
"claude:claude-haiku-4-5-20251001"   // Claude Haiku 4.5
"gemini:gemini-2.0-flash"            // Gemini 2.0 Flash
"gemini:gemini-1.5-pro"              // Gemini 1.5 Pro
```

## Documentation

- [Examples Guide](examples/README.md) - How to run examples
- [Specification](sdk_spec_1.0.txt) - Full SDK specification

## Running Tests

```bash
go test ./... -v
```

## License

MIT

## Note
This is my weekend project.  
Suttipong "Nick" Kanakakorn
