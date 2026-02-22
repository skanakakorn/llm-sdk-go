package llm

import (
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name       string
		apiErr     *APIError
		wantSubstr string
	}{
		{
			name: "OpenAI error",
			apiErr: &APIError{
				Provider:   ProviderOpenAI,
				StatusCode: 429,
				Message:    "Rate limit exceeded",
			},
			wantSubstr: "openai API error (status 429): Rate limit exceeded",
		},
		{
			name: "Claude error",
			apiErr: &APIError{
				Provider:   ProviderClaude,
				StatusCode: 500,
				Message:    "Internal server error",
			},
			wantSubstr: "claude API error (status 500): Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.apiErr.Error(); got != tt.wantSubstr {
				t.Errorf("APIError.Error() = %v, want %v", got, tt.wantSubstr)
			}
		})
	}
}

func TestAPIError_IsRetryable(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       bool
	}{
		{"429 Too Many Requests", 429, true},
		{"500 Internal Server Error", 500, true},
		{"502 Bad Gateway", 502, true},
		{"503 Service Unavailable", 503, true},
		{"504 Gateway Timeout", 504, true},
		{"400 Bad Request", 400, false},
		{"401 Unauthorized", 401, false},
		{"403 Forbidden", 403, false},
		{"404 Not Found", 404, false},
		{"422 Unprocessable Entity", 422, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiErr := &APIError{
				Provider:   ProviderOpenAI,
				StatusCode: tt.statusCode,
				Message:    "test error",
			}

			if got := apiErr.IsRetryable(); got != tt.want {
				t.Errorf("APIError.IsRetryable() for status %d = %v, want %v", tt.statusCode, got, tt.want)
			}
		})
	}
}

func TestStandardErrors(t *testing.T) {
	// Test that standard errors are properly defined
	if ErrInvalidModel == nil {
		t.Error("ErrInvalidModel is nil")
	}
	if ErrUnsupportedProvider == nil {
		t.Error("ErrUnsupportedProvider is nil")
	}
	if ErrProviderNotConfigured == nil {
		t.Error("ErrProviderNotConfigured is nil")
	}
	if ErrStreamClosed == nil {
		t.Error("ErrStreamClosed is nil")
	}
	if ErrContextCanceled == nil {
		t.Error("ErrContextCanceled is nil")
	}
	if ErrMaxRetriesExceeded == nil {
		t.Error("ErrMaxRetriesExceeded is nil")
	}
}

