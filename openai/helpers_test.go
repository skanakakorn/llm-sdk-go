package openai

import (
	"testing"

	"github.com/skanakakorn/llm-sdk-go"
)

func TestConvertFinishReason(t *testing.T) {
	tests := []struct {
		name   string
		reason string
		want   llm.FinishReason
	}{
		{"stop", "stop", llm.FinishReasonStop},
		{"length", "length", llm.FinishReasonLength},
		{"tool_calls", "tool_calls", llm.FinishReasonToolCall},
		{"content_filter", "content_filter", llm.FinishReasonStop},
		{"unknown", "unknown_reason", llm.FinishReasonStop},
		{"empty", "", llm.FinishReasonStop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertFinishReason(tt.reason)
			if got != tt.want {
				t.Errorf("convertFinishReason(%q) = %v, want %v", tt.reason, got, tt.want)
			}
		})
	}
}

func TestNewAdapter(t *testing.T) {
	adapter := NewAdapter("test-api-key", "")

	if adapter == nil {
		t.Fatal("NewAdapter() returned nil")
	}
	if adapter.client == nil {
		t.Error("NewAdapter().client is nil")
	}
}

func TestNewAdapter_WithBaseURL(t *testing.T) {
	adapter := NewAdapter("test-api-key", "https://custom.api.com")

	if adapter == nil {
		t.Fatal("NewAdapter() returned nil")
	}
	if adapter.client == nil {
		t.Error("NewAdapter().client is nil")
	}
}

