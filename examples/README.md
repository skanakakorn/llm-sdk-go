# Unified LLM SDK Examples

This directory contains example applications demonstrating how to use the Unified LLM Go SDK.

## Prerequisites

1. **Go 1.22+** installed
2. **API Key** for your chosen provider:
   - **OpenAI**: Get one from [OpenAI Platform](https://platform.openai.com/api-keys)
   - **Claude**: Get one from [Anthropic Console](https://console.anthropic.com/)
   - **Gemini**: Get one from [Google AI Studio](https://aistudio.google.com/app/apikey)

## Quick Setup

### Option 1: Environment Variables

```bash
# OpenAI
export OPENAI_API_KEY="your-openai-key-here"
export OPENAI_MODEL="gpt-4o-mini"  # Optional, defaults to gpt-4o-mini
export OPENAI_BASE_URL="https://api.openai.com/v1"  # Optional

# Claude (Anthropic)
export ANTHROPIC_API_KEY="your-anthropic-key-here"
export ANTHROPIC_BASE_URL="https://api.anthropic.com"  # Optional

# Gemini (Google)
export GEMINI_API_KEY="your-gemini-key-here"
export GEMINI_BASE_URL=""  # Optional

# General model override
export LLM_MODEL="openai:gpt-4o-mini"  # or "claude:claude-3-sonnet" or "gemini:gemini-2.0-flash"
```

### Option 2: Environment File

Create a `.env` or `myenv` file:

```
# Choose your provider(s)
OPENAI_API_KEY=sk-your-key-here
ANTHROPIC_API_KEY=sk-ant-your-key-here
GEMINI_API_KEY=your-gemini-key-here

# Set the default model
LLM_MODEL=openai:gpt-4o-mini
```

Load it with:
```bash
export $(cat myenv | xargs)
```

### Custom API Endpoints

Use provider-specific `*_BASE_URL` for:
- **Azure OpenAI**: `OPENAI_BASE_URL=https://your-resource.openai.azure.com/openai/deployments/your-deployment`
- **Local models**: `OPENAI_BASE_URL=http://localhost:11434/v1` (Ollama)
- **Proxies**: Any proxy URL
- **Other compatible APIs**: Any API that follows the provider's format

---

## Examples

### 1. Simple Example (`simple_example/`)

Demonstrates various SDK features with any provider (OpenAI, Claude, Gemini).

**Features showcased:**
- Simple text generation
- Streaming responses
- Multi-turn conversations
- System prompts
- Tool/Function calling

**Run:**
```bash
cd simple_example
go build .
export $(cat ../../myenv | xargs)
./simple_example
```

**Expected Output:**
```
Using model: openai:gpt-4o-mini

=== Example 1: Simple Generation ===
Response: Four
Tokens used: 21 (input: 20, output: 1)

=== Example 2: Streaming Response ===
Streaming: 1... 2... 3... 4... 5...

=== Example 3: Multi-turn Conversation ===
User: My name is Alice.
Assistant: Hello, Alice! How can I assist you today?
User: What is my name?
Assistant: Your name is Alice.

=== Example 4: With System Prompt ===
Response: Ahoy there, matey! I be doin' just fine...

=== Example 5: Tool Calling ===
Model requested tool call:
  - Tool: get_weather
  - Arguments: {"location":"Tokyo"}
```

---

### 2. Interactive Chat (`chat/`)

A simple command-line chat application.

**Features:**
- Interactive conversation with memory
- Real-time streaming
- Custom system prompts
- Model-agnostic (works with any model)

**Environment Variables:**

| Variable | Description | Default |
|----------|-------------|---------|
| `LLM_MODEL` | Model with provider prefix (e.g., `openai:gpt-4o`, `claude:claude-3-sonnet`, `gemini:gemini-2.0-flash`) | - |
| `OPENAI_API_KEY` | OpenAI API key | - |
| `OPENAI_BASE_URL` | OpenAI custom endpoint | `https://api.openai.com/v1` |
| `ANTHROPIC_API_KEY` | Anthropic API key (for Claude) | - |
| `ANTHROPIC_BASE_URL` | Claude custom endpoint | `https://api.anthropic.com` |
| `GEMINI_API_KEY` | Google API key (for Gemini) | - |
| `GEMINI_BASE_URL` | Gemini custom endpoint | (SDK default) |
| `SYSTEM_PROMPT` | Custom system instruction | "You are a helpful assistant..." |
| `STREAMING` | Enable streaming | `true` |

**Run:**
```bash
cd chat
go build .
export $(cat ../../myenv | xargs)
./chat
```

**Commands:**
- `/quit` or `/exit` - Exit the chat
- `/clear` - Clear conversation history
- `/history` - Show message count

**Example Session:**
```
╔════════════════════════════════════════╗
║       Simple LLM Chat Demo             ║
╠════════════════════════════════════════╣
║ Model: openai:gpt-4o-mini              ║
║ Streaming: true                         ║
╚════════════════════════════════════════╝

You: What's the capital of France?
Assistant: The capital of France is Paris.

You: And what's its population?
Assistant: Paris has a population of about 2.1 million...

You: /quit
Goodbye!
```

---

## Custom System Prompts

Try different personas:

```bash
# Coding assistant
export SYSTEM_PROMPT="You are an expert Go programmer. Provide concise code examples."

# Translator
export SYSTEM_PROMPT="You are a translator. Translate all user messages to French."

# Pirate
export SYSTEM_PROMPT="You are a pirate. Always respond in pirate speak."
```

---

## Troubleshooting

### "OPENAI_API_KEY environment variable is required"
Make sure you've exported your API key:
```bash
export OPENAI_API_KEY="sk-..."
```

### "unsupported provider"
Ensure you're using the `openai:` prefix or that `OPENAI_MODEL` is set.

### Rate Limiting (429 errors)
The SDK automatically retries with exponential backoff. If issues persist, wait a moment.

---

## Building All Examples

```bash
# From repository root
cd examples/simple_example && go build . && cd ..
cd chat && go build . && cd ..
```

## More Information

See the [SDK Documentation](../pkg/llm/README.md) for complete API reference.

