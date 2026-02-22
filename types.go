// Package llm provides a unified, provider-agnostic SDK for LLM providers.
package llm

// Provider represents an LLM provider.
type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderClaude Provider = "claude"
	ProviderGemini Provider = "gemini"
)

// Role represents the role of a message sender.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ContentPartType represents the type of content in a message part.
type ContentPartType string

const (
	ContentPartText  ContentPartType = "text"
	ContentPartImage ContentPartType = "image"
	ContentPartAudio ContentPartType = "audio"
	ContentPartVideo ContentPartType = "video"
)

// ContentPart represents a part of message content.
// Version 1.0 supports ContentPartText; other types are reserved.
type ContentPart struct {
	Type       ContentPartType
	Text       string
	ImageURL   string
	AudioURL   string
	VideoURL   string
	InlineData []byte
	MimeType   string
}

// Message represents a chat message.
type Message struct {
	Role    Role
	Content []ContentPart
}

// NewTextMessage creates a new text message with the given role and content.
func NewTextMessage(role Role, text string) Message {
	return Message{
		Role: role,
		Content: []ContentPart{
			{Type: ContentPartText, Text: text},
		},
	}
}

// ToolDefinition defines a tool that can be called by the model.
type ToolDefinition struct {
	Name                 string
	Description          string
	ParametersJSONSchema string
}

// ToolCall represents a tool call made by the model.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// ToolResult represents the result of a tool execution.
type ToolResult struct {
	CallID string
	Result string
}

// FinishReason indicates why the model stopped generating.
type FinishReason string

const (
	FinishReasonStop     FinishReason = "stop"
	FinishReasonLength   FinishReason = "length"
	FinishReasonToolCall FinishReason = "tool_call"
	FinishReasonError    FinishReason = "error"
)

// Usage represents token usage statistics.
type Usage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

// Request represents a generation request.
type Request struct {
	Model           string
	Messages        []Message
	MaxTokens       int
	Temperature     float32
	TopP            float32
	Stop            []string
	Tools           []ToolDefinition
	ToolResults     []ToolResult
	Metadata        map[string]string
	IdempotencyKey  string
	RequestID       string
	ProviderOptions map[string]any
}

// Response represents a generation response.
type Response struct {
	ID           string
	Model        string
	Output       []Message
	ToolCalls    []ToolCall
	Usage        Usage
	FinishReason FinishReason
	Provider     Provider
	Raw          any
}

// EventType represents the type of streaming event.
type EventType string

const (
	EventTypeStart         EventType = "start"
	EventTypeTextDelta     EventType = "text_delta"
	EventTypeToolCallDelta EventType = "tool_call_delta"
	EventTypeUsage         EventType = "usage"
	EventTypeEnd           EventType = "end"
	EventTypeError         EventType = "error"
)

// ToolCallDelta represents incremental tool call data during streaming.
type ToolCallDelta struct {
	ID             string
	Name           string
	ArgumentsDelta string
}

// Event represents a streaming event.
type Event struct {
	Type          EventType
	TextDelta     string
	ToolCallDelta *ToolCallDelta
	Usage         *Usage
	FinishReason  FinishReason
	Provider      Provider
	Error         error
	Raw           any
}

// Stream represents a streaming response.
type Stream interface {
	Recv() (Event, error)
	Close() error
}
