package gemini

import (
	"encoding/json"
	"io"
	"iter"
	"sync"

	"github.com/skanakakorn/llm-sdk-go"
	"google.golang.org/genai"
)

// geminiStream wraps the Gemini streaming response.
type geminiStream struct {
	iter    iter.Seq2[*genai.GenerateContentResponse, error]
	next    func() (*genai.GenerateContentResponse, error, bool)
	started bool
	mu      sync.Mutex
	closed  bool
	done    bool
}

func newGeminiStream(stream iter.Seq2[*genai.GenerateContentResponse, error]) *geminiStream {
	s := &geminiStream{
		iter: stream,
	}
	// Convert the iterator to a pull-based interface
	s.initPull()
	return s
}

// initPull initializes the pull-based iteration from the Go 1.23 range-over-func iterator
func (s *geminiStream) initPull() {
	results := make(chan struct {
		resp *genai.GenerateContentResponse
		err  error
	}, 1)
	done := make(chan struct{})

	go func() {
		defer close(results)
		for resp, err := range s.iter {
			select {
			case results <- struct {
				resp *genai.GenerateContentResponse
				err  error
			}{resp, err}:
			case <-done:
				return
			}
		}
	}()

	s.next = func() (*genai.GenerateContentResponse, error, bool) {
		select {
		case <-done:
			return nil, nil, false
		case result, ok := <-results:
			if !ok {
				return nil, nil, false
			}
			return result.resp, result.err, true
		}
	}
}

// Recv receives the next event from the stream.
func (s *geminiStream) Recv() (llm.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return llm.Event{}, llm.ErrStreamClosed
	}

	if s.done {
		return llm.Event{
			Type:     llm.EventTypeEnd,
			Provider: llm.ProviderGemini,
		}, io.EOF
	}

	// Send start event on first call
	if !s.started {
		s.started = true
		return llm.Event{
			Type:     llm.EventTypeStart,
			Provider: llm.ProviderGemini,
		}, nil
	}

	resp, err, ok := s.next()
	if !ok {
		s.done = true
		return llm.Event{
			Type:     llm.EventTypeEnd,
			Provider: llm.ProviderGemini,
		}, io.EOF
	}

	if err != nil {
		return llm.Event{
			Type:     llm.EventTypeError,
			Error:    err,
			Provider: llm.ProviderGemini,
		}, err
	}

	event := llm.Event{
		Provider: llm.ProviderGemini,
		Raw:      resp,
	}

	// Extract content from the response
	if len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
		for _, part := range resp.Candidates[0].Content.Parts {
			if part.Text != "" {
				event.Type = llm.EventTypeTextDelta
				event.TextDelta = part.Text
			}
			if part.FunctionCall != nil {
				argsJSON, _ := json.Marshal(part.FunctionCall.Args)
				event.Type = llm.EventTypeToolCallDelta
				event.ToolCallDelta = &llm.ToolCallDelta{
					ID:             part.FunctionCall.Name,
					Name:           part.FunctionCall.Name,
					ArgumentsDelta: string(argsJSON),
				}
			}
		}

		// Handle finish reason
		candidate := resp.Candidates[0]
		if candidate.FinishReason != "" {
			event.FinishReason = convertFinishReason(candidate.FinishReason)
		}
	}

	// Handle usage if present
	if resp.UsageMetadata != nil && resp.UsageMetadata.TotalTokenCount > 0 {
		event.Usage = &llm.Usage{
			InputTokens:  int(resp.UsageMetadata.PromptTokenCount),
			OutputTokens: int(resp.UsageMetadata.CandidatesTokenCount),
			TotalTokens:  int(resp.UsageMetadata.TotalTokenCount),
		}
	}

	return event, nil
}

// Close closes the stream.
func (s *geminiStream) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil
	}
	s.closed = true
	return nil
}
