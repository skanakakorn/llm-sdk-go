package llm

import (
	"context"
	"errors"
	"testing"
	"time"
)

// mockAdapter implements ProviderAdapter for testing
type mockAdapter struct {
	generateFunc func(ctx context.Context, req *Request) (*Response, error)
	streamFunc   func(ctx context.Context, req *Request) (Stream, error)
}

func (m *mockAdapter) Generate(ctx context.Context, req *Request) (*Response, error) {
	if m.generateFunc != nil {
		return m.generateFunc(ctx, req)
	}
	return &Response{ID: "test-id", Model: req.Model}, nil
}

func (m *mockAdapter) Stream(ctx context.Context, req *Request) (Stream, error) {
	if m.streamFunc != nil {
		return m.streamFunc(ctx, req)
	}
	return nil, nil
}

func TestNewClient(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg)

	if client == nil {
		t.Fatal("NewClient() returned nil")
	}
}

func TestUnifiedClient_ParseModel(t *testing.T) {
	tests := []struct {
		name            string
		model           string
		defaultProvider Provider
		wantProvider    Provider
		wantModel       string
		wantErr         bool
	}{
		{
			name:         "OpenAI with prefix",
			model:        "openai:gpt-4",
			wantProvider: ProviderOpenAI,
			wantModel:    "gpt-4",
		},
		{
			name:         "Claude with prefix",
			model:        "claude:claude-3-opus",
			wantProvider: ProviderClaude,
			wantModel:    "claude-3-opus",
		},
		{
			name:            "No prefix with default provider",
			model:           "gpt-4",
			defaultProvider: ProviderOpenAI,
			wantProvider:    ProviderOpenAI,
			wantModel:       "gpt-4",
		},
		{
			name:    "No prefix without default provider",
			model:   "gpt-4",
			wantErr: true,
		},
		{
			name:         "Complex model name with colons",
			model:        "openai:gpt-4-turbo:2024-01-01",
			wantProvider: ProviderOpenAI,
			wantModel:    "gpt-4-turbo:2024-01-01",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := DefaultClientConfig()
			cfg.DefaultProvider = tt.defaultProvider
			client := NewClient(cfg).(*unifiedClient)

			provider, model, err := client.parseModel(tt.model)

			if tt.wantErr {
				if err == nil {
					t.Error("parseModel() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("parseModel() unexpected error: %v", err)
			}
			if provider != tt.wantProvider {
				t.Errorf("parseModel() provider = %v, want %v", provider, tt.wantProvider)
			}
			if model != tt.wantModel {
				t.Errorf("parseModel() model = %v, want %v", model, tt.wantModel)
			}
		})
	}
}

func TestUnifiedClient_RegisterAdapter(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg).(*unifiedClient)

	adapter := &mockAdapter{}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	got, err := client.getAdapter(ProviderOpenAI)
	if err != nil {
		t.Fatalf("getAdapter() error: %v", err)
	}
	if got != adapter {
		t.Error("getAdapter() returned different adapter than registered")
	}
}

func TestUnifiedClient_GetAdapter_Unregistered(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg).(*unifiedClient)

	_, err := client.getAdapter(ProviderOpenAI)
	if !errors.Is(err, ErrUnsupportedProvider) {
		t.Errorf("getAdapter() error = %v, want %v", err, ErrUnsupportedProvider)
	}
}

func TestUnifiedClient_Generate(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg).(*unifiedClient)

	callCount := 0
	adapter := &mockAdapter{
		generateFunc: func(ctx context.Context, req *Request) (*Response, error) {
			callCount++
			return &Response{ID: "test-id", Model: req.Model}, nil
		},
	}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	req := &Request{Model: "openai:gpt-4", Messages: []Message{NewTextMessage(RoleUser, "Hello")}}
	resp, err := client.Generate(context.Background(), req)

	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if resp.ID != "test-id" {
		t.Errorf("Generate() ID = %v, want %v", resp.ID, "test-id")
	}
	if callCount != 1 {
		t.Errorf("Generate() called adapter %d times, want 1", callCount)
	}
}

func TestUnifiedClient_Generate_WithRetry(t *testing.T) {
	cfg := DefaultClientConfig()
	cfg.Retry.MaxAttempts = 3
	cfg.Retry.InitialBackoff = 10 * time.Millisecond
	cfg.Retry.EnableJitter = false
	client := NewClient(cfg).(*unifiedClient)

	callCount := 0
	adapter := &mockAdapter{
		generateFunc: func(ctx context.Context, req *Request) (*Response, error) {
			callCount++
			if callCount < 3 {
				return nil, &APIError{StatusCode: 429, Message: "rate limited"}
			}
			return &Response{ID: "success"}, nil
		},
	}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	req := &Request{Model: "openai:gpt-4"}
	resp, err := client.Generate(context.Background(), req)

	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if resp.ID != "success" {
		t.Errorf("Generate() ID = %v, want success", resp.ID)
	}
	if callCount != 3 {
		t.Errorf("Generate() retried %d times, want 3", callCount)
	}
}

func TestUnifiedClient_Generate_NonRetryableError(t *testing.T) {
	cfg := DefaultClientConfig()
	cfg.Retry.MaxAttempts = 3
	client := NewClient(cfg).(*unifiedClient)

	callCount := 0
	adapter := &mockAdapter{
		generateFunc: func(ctx context.Context, req *Request) (*Response, error) {
			callCount++
			return nil, &APIError{StatusCode: 400, Message: "bad request"}
		},
	}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	req := &Request{Model: "openai:gpt-4"}
	_, err := client.Generate(context.Background(), req)

	if err == nil {
		t.Fatal("Generate() expected error but got nil")
	}
	if callCount != 1 {
		t.Errorf("Generate() should not retry non-retryable error, called %d times", callCount)
	}
}

func TestUnifiedClient_Generate_ContextCanceled(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg).(*unifiedClient)

	adapter := &mockAdapter{}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req := &Request{Model: "openai:gpt-4"}
	_, err := client.Generate(ctx, req)

	if !errors.Is(err, ErrContextCanceled) {
		t.Errorf("Generate() error = %v, want %v", err, ErrContextCanceled)
	}
}

func TestUnifiedClient_DefaultMetadata(t *testing.T) {
	cfg := DefaultClientConfig()
	cfg.DefaultMetadata = map[string]string{"env": "test", "version": "1.0"}
	client := NewClient(cfg).(*unifiedClient)

	var receivedReq *Request
	adapter := &mockAdapter{
		generateFunc: func(ctx context.Context, req *Request) (*Response, error) {
			receivedReq = req
			return &Response{ID: "test"}, nil
		},
	}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	req := &Request{
		Model:    "openai:gpt-4",
		Metadata: map[string]string{"custom": "value"},
	}
	_, _ = client.Generate(context.Background(), req)

	if receivedReq.Metadata["env"] != "test" {
		t.Error("Default metadata 'env' not applied")
	}
	if receivedReq.Metadata["custom"] != "value" {
		t.Error("Custom metadata should be preserved")
	}
}

func TestUnifiedClient_Stream(t *testing.T) {
	cfg := DefaultClientConfig()
	client := NewClient(cfg).(*unifiedClient)

	adapter := &mockAdapter{
		streamFunc: func(ctx context.Context, req *Request) (Stream, error) {
			return &mockStream{}, nil
		},
	}
	client.RegisterAdapter(ProviderOpenAI, adapter)

	req := &Request{Model: "openai:gpt-4"}
	stream, err := client.Stream(context.Background(), req)

	if err != nil {
		t.Fatalf("Stream() error: %v", err)
	}
	if stream == nil {
		t.Error("Stream() returned nil stream")
	}
}

// mockStream implements Stream for testing
type mockStream struct{}

func (m *mockStream) Recv() (Event, error) {
	return Event{Type: EventTypeEnd}, nil
}

func (m *mockStream) Close() error {
	return nil
}
