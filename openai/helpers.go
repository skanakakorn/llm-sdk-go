package openai

import (
	"errors"

	"github.com/openai/openai-go/v3"
	"github.com/skanakakorn/llm-sdk-go"
)

func convertFinishReason(reason string) llm.FinishReason {
	switch reason {
	case "stop":
		return llm.FinishReasonStop
	case "length":
		return llm.FinishReasonLength
	case "tool_calls":
		return llm.FinishReasonToolCall
	case "content_filter":
		return llm.FinishReasonStop // Map content filter to stop
	default:
		return llm.FinishReasonStop
	}
}

func (a *Adapter) convertError(err error) error {
	var apiErr *openai.Error
	if errors.As(err, &apiErr) {
		return &llm.APIError{
			Provider:   llm.ProviderOpenAI,
			StatusCode: apiErr.StatusCode,
			Message:    apiErr.Message,
			Type:       apiErr.Type,
			Raw:        apiErr,
		}
	}
	return err
}
