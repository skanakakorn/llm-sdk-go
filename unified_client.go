package llm

import (
	"context"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// unifiedClient implements the Client interface.
type unifiedClient struct {
	config   ClientConfig
	adapters map[Provider]ProviderAdapter
	mu       sync.RWMutex
}

// NewClient creates a new unified LLM client.
func NewClient(config ClientConfig) Client {
	return &unifiedClient{
		config:   config,
		adapters: make(map[Provider]ProviderAdapter),
	}
}

// RegisterAdapter registers a provider adapter.
func (c *unifiedClient) RegisterAdapter(provider Provider, adapter ProviderAdapter) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.adapters[provider] = adapter
}

// Generate performs a synchronous generation request with retry support.
func (c *unifiedClient) Generate(ctx context.Context, req *Request) (*Response, error) {
	provider, model, err := c.parseModel(req.Model)
	if err != nil {
		return nil, err
	}

	adapter, err := c.getAdapter(provider)
	if err != nil {
		return nil, err
	}

	// Create a modified request with just the model name
	modifiedReq := *req
	modifiedReq.Model = model

	// Add default metadata
	if c.config.DefaultMetadata != nil {
		if modifiedReq.Metadata == nil {
			modifiedReq.Metadata = make(map[string]string)
		}
		for k, v := range c.config.DefaultMetadata {
			if _, exists := modifiedReq.Metadata[k]; !exists {
				modifiedReq.Metadata[k] = v
			}
		}
	}

	// Execute with retry
	var resp *Response
	err = c.withRetry(ctx, func() error {
		var genErr error
		resp, genErr = adapter.Generate(ctx, &modifiedReq)
		return genErr
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// Stream performs a streaming generation request.
func (c *unifiedClient) Stream(ctx context.Context, req *Request) (Stream, error) {
	provider, model, err := c.parseModel(req.Model)
	if err != nil {
		return nil, err
	}

	adapter, err := c.getAdapter(provider)
	if err != nil {
		return nil, err
	}

	// Create a modified request with just the model name
	modifiedReq := *req
	modifiedReq.Model = model

	// Streaming has special retry semantics - only retry before first delta
	return adapter.Stream(ctx, &modifiedReq)
}

// parseModel parses "provider:model" format.
func (c *unifiedClient) parseModel(model string) (Provider, string, error) {
	parts := strings.SplitN(model, ":", 2)
	if len(parts) == 2 {
		return Provider(parts[0]), parts[1], nil
	}

	// Use default provider if no prefix
	if c.config.DefaultProvider != "" {
		return c.config.DefaultProvider, model, nil
	}

	return "", "", ErrInvalidModel
}

func (c *unifiedClient) getAdapter(provider Provider) (ProviderAdapter, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	adapter, ok := c.adapters[provider]
	if !ok {
		return nil, ErrUnsupportedProvider
	}
	return adapter, nil
}

func (c *unifiedClient) withRetry(ctx context.Context, fn func() error) error {
	policy := c.config.Retry
	if policy.MaxAttempts <= 0 {
		policy.MaxAttempts = 1
	}

	var lastErr error
	backoff := policy.InitialBackoff

	for attempt := 0; attempt < policy.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return ErrContextCanceled
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Check if error is retryable
		if !c.isRetryable(lastErr) {
			return lastErr
		}

		// Don't sleep after last attempt
		if attempt < policy.MaxAttempts-1 {
			sleepDuration := backoff
			if policy.EnableJitter {
				jitter := time.Duration(rand.Float64() * float64(backoff) * 0.3)
				sleepDuration += jitter
			}

			select {
			case <-ctx.Done():
				return ErrContextCanceled
			case <-time.After(sleepDuration):
			}

			backoff = time.Duration(float64(backoff) * policy.BackoffMultiplier)
			if backoff > policy.MaxBackoff {
				backoff = policy.MaxBackoff
			}
		}
	}

	return lastErr
}

func (c *unifiedClient) isRetryable(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.IsRetryable()
	}
	return false
}
