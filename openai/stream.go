package openai

import (
	"io"
	"sync"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/ssestream"
	"github.com/skanakakorn/llm-sdk-go"
)

// openAIStream wraps the OpenAI streaming response.
type openAIStream struct {
	stream  *ssestream.Stream[openai.ChatCompletionChunk]
	started bool
	mu      sync.Mutex
	closed  bool
}

func newOpenAIStream(stream *ssestream.Stream[openai.ChatCompletionChunk]) *openAIStream {
	return &openAIStream{stream: stream}
}

// Recv receives the next event from the stream.
func (s *openAIStream) Recv() (llm.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return llm.Event{}, llm.ErrStreamClosed
	}

	// Send start event on first call
	if !s.started {
		s.started = true
		return llm.Event{
			Type:     llm.EventTypeStart,
			Provider: llm.ProviderOpenAI,
		}, nil
	}

	if !s.stream.Next() {
		if err := s.stream.Err(); err != nil {
			if err == io.EOF {
				return llm.Event{
					Type:     llm.EventTypeEnd,
					Provider: llm.ProviderOpenAI,
				}, io.EOF
			}
			return llm.Event{
				Type:     llm.EventTypeError,
				Error:    err,
				Provider: llm.ProviderOpenAI,
			}, err
		}
		return llm.Event{
			Type:     llm.EventTypeEnd,
			Provider: llm.ProviderOpenAI,
		}, io.EOF
	}

	chunk := s.stream.Current()
	event := llm.Event{
		Provider: llm.ProviderOpenAI,
		Raw:      chunk,
	}

	if len(chunk.Choices) > 0 {
		choice := chunk.Choices[0]

		// Handle text delta
		if choice.Delta.Content != "" {
			event.Type = llm.EventTypeTextDelta
			event.TextDelta = choice.Delta.Content
		}

		// Handle tool call delta
		if len(choice.Delta.ToolCalls) > 0 {
			tc := choice.Delta.ToolCalls[0]
			event.Type = llm.EventTypeToolCallDelta
			event.ToolCallDelta = &llm.ToolCallDelta{
				ID:             tc.ID,
				Name:           tc.Function.Name,
				ArgumentsDelta: tc.Function.Arguments,
			}
		}

		// Handle finish reason
		if choice.FinishReason != "" {
			event.FinishReason = convertFinishReason(choice.FinishReason)
		}
	}

	// Handle usage if present
	if chunk.Usage.TotalTokens > 0 {
		event.Type = llm.EventTypeUsage
		event.Usage = &llm.Usage{
			InputTokens:  int(chunk.Usage.PromptTokens),
			OutputTokens: int(chunk.Usage.CompletionTokens),
			TotalTokens:  int(chunk.Usage.TotalTokens),
		}
	}

	return event, nil
}

// Close closes the stream.
func (s *openAIStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}
	s.closed = true
	s.stream.Close()
	return nil
}
