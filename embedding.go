package llm

import "context"

// EmbeddingRequest represents a request to generate embeddings.
type EmbeddingRequest struct {
	Model           string
	Input           []string
	ProviderOptions map[string]any
}

// EmbeddingResponse represents the response from an embedding request.
type EmbeddingResponse struct {
	Model      string
	Embeddings [][]float32
	Usage      Usage
	Provider   Provider
	Raw        any
}

// EmbeddingClient interface for embedding generation.
type EmbeddingClient interface {
	Embed(ctx context.Context, req *EmbeddingRequest) (*EmbeddingResponse, error)
}

