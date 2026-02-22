package claude

import (
	"errors"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/skanakakorn/llm-sdk-go"
)

// convertFinishReason converts Claude's stop reason to the unified FinishReason.
func convertFinishReason(stopReason anthropic.StopReason) llm.FinishReason {
	switch stopReason {
	case anthropic.StopReasonEndTurn:
		return llm.FinishReasonStop
	case anthropic.StopReasonMaxTokens:
		return llm.FinishReasonLength
	case anthropic.StopReasonStopSequence:
		return llm.FinishReasonStop
	case anthropic.StopReasonToolUse:
		return llm.FinishReasonToolCall
	default:
		return llm.FinishReasonStop
	}
}

// convertError converts Anthropic errors to the unified APIError type.
func convertError(err error) error {
	if err == nil {
		return nil
	}

	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		statusCode := 0
		if apiErr.StatusCode != 0 {
			statusCode = apiErr.StatusCode
		}

		return &llm.APIError{
			StatusCode: statusCode,
			Message:    apiErr.Error(),
			Provider:   llm.ProviderClaude,
			Raw:        err,
		}
	}

	// Return as-is if not an Anthropic API error
	return err
}

// isRetryable determines if an error with the given status code should be retried.
func isRetryable(statusCode int) bool {
	switch statusCode {
	case http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}
