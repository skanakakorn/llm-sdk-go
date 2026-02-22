package claude

import (
	"errors"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/skanakakorn/llm-sdk-go"
)

func TestConvertFinishReason(t *testing.T) {
	tests := []struct {
		name     string
		input    anthropic.StopReason
		expected llm.FinishReason
	}{
		{
			name:     "end_turn maps to stop",
			input:    anthropic.StopReasonEndTurn,
			expected: llm.FinishReasonStop,
		},
		{
			name:     "max_tokens maps to length",
			input:    anthropic.StopReasonMaxTokens,
			expected: llm.FinishReasonLength,
		},
		{
			name:     "stop_sequence maps to stop",
			input:    anthropic.StopReasonStopSequence,
			expected: llm.FinishReasonStop,
		},
		{
			name:     "tool_use maps to tool_call",
			input:    anthropic.StopReasonToolUse,
			expected: llm.FinishReasonToolCall,
		},
		{
			name:     "unknown maps to stop",
			input:    anthropic.StopReason("unknown"),
			expected: llm.FinishReasonStop,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertFinishReason(tt.input)
			if result != tt.expected {
				t.Errorf("convertFinishReason(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConvertError(t *testing.T) {
	t.Run("nil error returns nil", func(t *testing.T) {
		result := convertError(nil)
		if result != nil {
			t.Errorf("convertError(nil) = %v, want nil", result)
		}
	})

	t.Run("non-anthropic error passes through", func(t *testing.T) {
		err := errors.New("some error")
		result := convertError(err)
		if result != err {
			t.Errorf("convertError should pass through non-API errors")
		}
	})
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		expected   bool
	}{
		{"429 is retryable", 429, true},
		{"500 is retryable", 500, true},
		{"502 is retryable", 502, true},
		{"503 is retryable", 503, true},
		{"504 is retryable", 504, true},
		{"400 is not retryable", 400, false},
		{"401 is not retryable", 401, false},
		{"403 is not retryable", 403, false},
		{"404 is not retryable", 404, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isRetryable(tt.statusCode)
			if result != tt.expected {
				t.Errorf("isRetryable(%d) = %v, want %v", tt.statusCode, result, tt.expected)
			}
		})
	}
}

func TestNewAdapter(t *testing.T) {
	t.Run("creates adapter with API key", func(t *testing.T) {
		adapter := NewAdapter("test-key", "")
		if adapter == nil {
			t.Error("NewAdapter returned nil")
		}
	})

	t.Run("creates adapter with custom base URL", func(t *testing.T) {
		adapter := NewAdapter("test-key", "https://custom.api.example.com")
		if adapter == nil {
			t.Error("NewAdapter with custom URL returned nil")
		}
	})
}

