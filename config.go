package llm

import (
	"context"
	"time"
)

// HTTPConfig configures HTTP client behavior.
type HTTPConfig struct {
	Timeout             time.Duration
	MaxIdleConns        int
	MaxIdleConnsPerHost int
	IdleConnTimeout     time.Duration
}

// DefaultHTTPConfig returns a sensible default HTTP configuration.
func DefaultHTTPConfig() HTTPConfig {
	return HTTPConfig{
		Timeout:             30 * time.Second,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
}

// RetryPolicy configures retry behavior.
type RetryPolicy struct {
	MaxAttempts          int
	InitialBackoff       time.Duration
	MaxBackoff           time.Duration
	BackoffMultiplier    float64
	RetryableStatusCodes []int
	EnableJitter         bool
}

// DefaultRetryPolicy returns a sensible default retry policy.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:          3,
		InitialBackoff:       1 * time.Second,
		MaxBackoff:           30 * time.Second,
		BackoffMultiplier:    2.0,
		RetryableStatusCodes: []int{429, 500, 502, 503, 504},
		EnableJitter:         true,
	}
}

// Logger interface for logging.
type Logger interface {
	Debug(msg string, fields map[string]any)
	Info(msg string, fields map[string]any)
	Error(msg string, fields map[string]any)
}

// Tracer interface for distributed tracing.
type Tracer interface {
	StartSpan(ctx context.Context, name string) (context.Context, Span)
}

// Span interface for tracing spans.
type Span interface {
	End()
	RecordError(err error)
	SetAttribute(key string, value any)
}

// Counter interface for metrics counters.
type Counter interface {
	Add(ctx context.Context, value int64, attrs map[string]any)
}

// Histogram interface for metrics histograms.
type Histogram interface {
	Record(ctx context.Context, value float64, attrs map[string]any)
}

// Meter interface for creating metrics.
type Meter interface {
	Counter(name string) Counter
	Histogram(name string) Histogram
}

// ObservabilityConfig configures observability features.
type ObservabilityConfig struct {
	Logger Logger
	Tracer Tracer
	Meter  Meter
}

// Cache interface for response caching.
type Cache interface {
	Get(ctx context.Context, key string) (*Response, bool)
	Set(ctx context.Context, key string, resp *Response, ttl time.Duration)
}

// CacheConfig configures caching behavior.
type CacheConfig struct {
	Cache      Cache
	DefaultTTL time.Duration
	Enable     bool
}

// ClientConfig configures the LLM client.
type ClientConfig struct {
	// DefaultProvider is used when model string doesn't include provider prefix
	DefaultProvider Provider

	// Providers maps provider names to their configurations
	Providers map[Provider]ProviderConfig

	HTTP            HTTPConfig
	Retry           RetryPolicy
	Observability   ObservabilityConfig
	Cache           CacheConfig
	DefaultMetadata map[string]string
}

// ProviderConfig holds configuration for a specific provider.
type ProviderConfig struct {
	APIKey  string
	BaseURL string
}

// DefaultClientConfig returns a sensible default client configuration.
func DefaultClientConfig() ClientConfig {
	return ClientConfig{
		DefaultProvider: ProviderOpenAI,
		Providers:       make(map[Provider]ProviderConfig),
		HTTP:            DefaultHTTPConfig(),
		Retry:           DefaultRetryPolicy(),
	}
}

