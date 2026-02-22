package llm

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidModel is returned when the model format is invalid.
	ErrInvalidModel = errors.New("invalid model format: expected 'provider:model'")

	// ErrUnsupportedProvider is returned when the provider is not supported.
	ErrUnsupportedProvider = errors.New("unsupported provider")

	// ErrProviderNotConfigured is returned when the provider is not configured.
	ErrProviderNotConfigured = errors.New("provider not configured")

	// ErrStreamClosed is returned when attempting to read from a closed stream.
	ErrStreamClosed = errors.New("stream closed")

	// ErrContextCanceled is returned when the context is canceled.
	ErrContextCanceled = errors.New("context canceled")

	// ErrMaxRetriesExceeded is returned when max retries are exceeded.
	ErrMaxRetriesExceeded = errors.New("max retries exceeded")
)

// APIError represents an error from the LLM provider API.
type APIError struct {
	Provider   Provider
	StatusCode int
	Message    string
	Type       string
	Raw        any
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s API error (status %d): %s", e.Provider, e.StatusCode, e.Message)
}

// IsRetryable returns true if the error is retryable.
func (e *APIError) IsRetryable() bool {
	switch e.StatusCode {
	case 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

