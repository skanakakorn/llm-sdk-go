package claude

import (
	"io"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/packages/ssestream"
	"github.com/skanakakorn/llm-sdk-go"
)

// claudeStream wraps the Claude streaming response.
type claudeStream struct {
	stream *ssestream.Stream[anthropic.MessageStreamEventUnion]
	mu     sync.Mutex
	closed bool
	msg    anthropic.Message
}

func newClaudeStream(stream *ssestream.Stream[anthropic.MessageStreamEventUnion]) *claudeStream {
	return &claudeStream{
		stream: stream,
	}
}

// Recv receives the next event from the stream.
func (s *claudeStream) Recv() (llm.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return llm.Event{}, io.EOF
	}

	if !s.stream.Next() {
		if err := s.stream.Err(); err != nil {
			return llm.Event{
				Type:     llm.EventTypeError,
				Provider: llm.ProviderClaude,
				Error:    err,
			}, nil
		}
		s.closed = true
		return llm.Event{}, io.EOF
	}

	event := s.stream.Current()

	// Accumulate the message for final usage stats
	s.msg.Accumulate(event)

	return s.convertEvent(event), nil
}

// Close closes the stream.
func (s *claudeStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *claudeStream) convertEvent(event anthropic.MessageStreamEventUnion) llm.Event {
	switch event.Type {
	case "message_start":
		return llm.Event{
			Type:     llm.EventTypeStart,
			Provider: llm.ProviderClaude,
			Raw:      event,
		}

	case "content_block_delta":
		delta := event.AsContentBlockDelta()
		// Check if it's a text delta
		if delta.Delta.Text != "" {
			return llm.Event{
				Type:      llm.EventTypeTextDelta,
				TextDelta: delta.Delta.Text,
				Provider:  llm.ProviderClaude,
				Raw:       event,
			}
		}
		// Check if it's a tool input delta
		if delta.Delta.PartialJSON != "" {
			return llm.Event{
				Type: llm.EventTypeToolCallDelta,
				ToolCallDelta: &llm.ToolCallDelta{
					ArgumentsDelta: delta.Delta.PartialJSON,
				},
				Provider: llm.ProviderClaude,
				Raw:      event,
			}
		}

	case "content_block_start":
		blockStart := event.AsContentBlockStart()
		if blockStart.ContentBlock.Type == "tool_use" {
			return llm.Event{
				Type: llm.EventTypeToolCallDelta,
				ToolCallDelta: &llm.ToolCallDelta{
					ID:   blockStart.ContentBlock.ID,
					Name: blockStart.ContentBlock.Name,
				},
				Provider: llm.ProviderClaude,
				Raw:      event,
			}
		}

	case "message_delta":
		msgDelta := event.AsMessageDelta()
		ev := llm.Event{
			Type:         llm.EventTypeEnd,
			FinishReason: convertFinishReason(msgDelta.Delta.StopReason),
			Provider:     llm.ProviderClaude,
			Raw:          event,
		}
		// Include usage from accumulated message
		if s.msg.Usage.OutputTokens > 0 {
			ev.Usage = &llm.Usage{
				InputTokens:  int(s.msg.Usage.InputTokens),
				OutputTokens: int(s.msg.Usage.OutputTokens),
				TotalTokens:  int(s.msg.Usage.InputTokens + s.msg.Usage.OutputTokens),
			}
		}
		return ev

	case "message_stop":
		return llm.Event{
			Type:     llm.EventTypeEnd,
			Provider: llm.ProviderClaude,
			Raw:      event,
		}
	}

	// Default case for unhandled event types
	return llm.Event{
		Type:     llm.EventTypeTextDelta,
		Provider: llm.ProviderClaude,
		Raw:      event,
	}
}

