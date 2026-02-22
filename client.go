package llm

import "context"

// Client is the main interface for interacting with LLM providers.
// Client MUST be thread-safe.
type Client interface {
	Generate(ctx context.Context, req *Request) (*Response, error)
	Stream(ctx context.Context, req *Request) (Stream, error)
	RegisterAdapter(provider Provider, adapter ProviderAdapter)
}

// ProviderAdapter is the interface for provider implementations.
type ProviderAdapter interface {
	Generate(ctx context.Context, req *Request) (*Response, error)
	Stream(ctx context.Context, req *Request) (Stream, error)
}
