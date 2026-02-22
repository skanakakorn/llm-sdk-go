package llm

import (
	"testing"
)

func TestProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		want     string
	}{
		{"OpenAI", ProviderOpenAI, "openai"},
		{"Claude", ProviderClaude, "claude"},
		{"Gemini", ProviderGemini, "gemini"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.provider); got != tt.want {
				t.Errorf("Provider = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRole(t *testing.T) {
	tests := []struct {
		name string
		role Role
		want string
	}{
		{"System", RoleSystem, "system"},
		{"User", RoleUser, "user"},
		{"Assistant", RoleAssistant, "assistant"},
		{"Tool", RoleTool, "tool"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.role); got != tt.want {
				t.Errorf("Role = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestContentPartType(t *testing.T) {
	tests := []struct {
		name string
		cpt  ContentPartType
		want string
	}{
		{"Text", ContentPartText, "text"},
		{"Image", ContentPartImage, "image"},
		{"Audio", ContentPartAudio, "audio"},
		{"Video", ContentPartVideo, "video"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.cpt); got != tt.want {
				t.Errorf("ContentPartType = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFinishReason(t *testing.T) {
	tests := []struct {
		name   string
		reason FinishReason
		want   string
	}{
		{"Stop", FinishReasonStop, "stop"},
		{"Length", FinishReasonLength, "length"},
		{"ToolCall", FinishReasonToolCall, "tool_call"},
		{"Error", FinishReasonError, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.reason); got != tt.want {
				t.Errorf("FinishReason = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEventType(t *testing.T) {
	tests := []struct {
		name      string
		eventType EventType
		want      string
	}{
		{"Start", EventTypeStart, "start"},
		{"TextDelta", EventTypeTextDelta, "text_delta"},
		{"ToolCallDelta", EventTypeToolCallDelta, "tool_call_delta"},
		{"Usage", EventTypeUsage, "usage"},
		{"End", EventTypeEnd, "end"},
		{"Error", EventTypeError, "error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(tt.eventType); got != tt.want {
				t.Errorf("EventType = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewTextMessage(t *testing.T) {
	tests := []struct {
		name     string
		role     Role
		text     string
		wantRole Role
		wantText string
	}{
		{"User message", RoleUser, "Hello", RoleUser, "Hello"},
		{"System message", RoleSystem, "You are a helpful assistant", RoleSystem, "You are a helpful assistant"},
		{"Empty message", RoleUser, "", RoleUser, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := NewTextMessage(tt.role, tt.text)

			if msg.Role != tt.wantRole {
				t.Errorf("NewTextMessage().Role = %v, want %v", msg.Role, tt.wantRole)
			}

			if len(msg.Content) != 1 {
				t.Fatalf("NewTextMessage().Content length = %d, want 1", len(msg.Content))
			}

			if msg.Content[0].Type != ContentPartText {
				t.Errorf("NewTextMessage().Content[0].Type = %v, want %v", msg.Content[0].Type, ContentPartText)
			}

			if msg.Content[0].Text != tt.wantText {
				t.Errorf("NewTextMessage().Content[0].Text = %v, want %v", msg.Content[0].Text, tt.wantText)
			}
		})
	}
}

