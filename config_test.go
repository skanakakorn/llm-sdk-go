package llm

import (
	"testing"
	"time"
)

func TestDefaultHTTPConfig(t *testing.T) {
	cfg := DefaultHTTPConfig()

	if cfg.Timeout != 30*time.Second {
		t.Errorf("DefaultHTTPConfig().Timeout = %v, want %v", cfg.Timeout, 30*time.Second)
	}
	if cfg.MaxIdleConns != 100 {
		t.Errorf("DefaultHTTPConfig().MaxIdleConns = %v, want %v", cfg.MaxIdleConns, 100)
	}
	if cfg.MaxIdleConnsPerHost != 10 {
		t.Errorf("DefaultHTTPConfig().MaxIdleConnsPerHost = %v, want %v", cfg.MaxIdleConnsPerHost, 10)
	}
	if cfg.IdleConnTimeout != 90*time.Second {
		t.Errorf("DefaultHTTPConfig().IdleConnTimeout = %v, want %v", cfg.IdleConnTimeout, 90*time.Second)
	}
}

func TestDefaultRetryPolicy(t *testing.T) {
	policy := DefaultRetryPolicy()

	if policy.MaxAttempts != 3 {
		t.Errorf("DefaultRetryPolicy().MaxAttempts = %v, want %v", policy.MaxAttempts, 3)
	}
	if policy.InitialBackoff != 1*time.Second {
		t.Errorf("DefaultRetryPolicy().InitialBackoff = %v, want %v", policy.InitialBackoff, 1*time.Second)
	}
	if policy.MaxBackoff != 30*time.Second {
		t.Errorf("DefaultRetryPolicy().MaxBackoff = %v, want %v", policy.MaxBackoff, 30*time.Second)
	}
	if policy.BackoffMultiplier != 2.0 {
		t.Errorf("DefaultRetryPolicy().BackoffMultiplier = %v, want %v", policy.BackoffMultiplier, 2.0)
	}
	if !policy.EnableJitter {
		t.Error("DefaultRetryPolicy().EnableJitter should be true")
	}

	expectedCodes := []int{429, 500, 502, 503, 504}
	if len(policy.RetryableStatusCodes) != len(expectedCodes) {
		t.Fatalf("DefaultRetryPolicy().RetryableStatusCodes length = %d, want %d", len(policy.RetryableStatusCodes), len(expectedCodes))
	}
	for i, code := range expectedCodes {
		if policy.RetryableStatusCodes[i] != code {
			t.Errorf("DefaultRetryPolicy().RetryableStatusCodes[%d] = %v, want %v", i, policy.RetryableStatusCodes[i], code)
		}
	}
}

func TestDefaultClientConfig(t *testing.T) {
	cfg := DefaultClientConfig()

	if cfg.DefaultProvider != ProviderOpenAI {
		t.Errorf("DefaultClientConfig().DefaultProvider = %v, want %v", cfg.DefaultProvider, ProviderOpenAI)
	}
	if cfg.Providers == nil {
		t.Error("DefaultClientConfig().Providers should not be nil")
	}

	// Verify HTTP config
	if cfg.HTTP.Timeout != 30*time.Second {
		t.Errorf("DefaultClientConfig().HTTP.Timeout = %v, want %v", cfg.HTTP.Timeout, 30*time.Second)
	}

	// Verify Retry config
	if cfg.Retry.MaxAttempts != 3 {
		t.Errorf("DefaultClientConfig().Retry.MaxAttempts = %v, want %v", cfg.Retry.MaxAttempts, 3)
	}
}

func TestProviderConfig(t *testing.T) {
	cfg := ProviderConfig{
		APIKey:  "test-api-key",
		BaseURL: "https://api.example.com",
	}

	if cfg.APIKey != "test-api-key" {
		t.Errorf("ProviderConfig.APIKey = %v, want %v", cfg.APIKey, "test-api-key")
	}
	if cfg.BaseURL != "https://api.example.com" {
		t.Errorf("ProviderConfig.BaseURL = %v, want %v", cfg.BaseURL, "https://api.example.com")
	}
}

func TestCacheConfig(t *testing.T) {
	cfg := CacheConfig{
		Enable:     true,
		DefaultTTL: 5 * time.Minute,
	}

	if !cfg.Enable {
		t.Error("CacheConfig.Enable should be true")
	}
	if cfg.DefaultTTL != 5*time.Minute {
		t.Errorf("CacheConfig.DefaultTTL = %v, want %v", cfg.DefaultTTL, 5*time.Minute)
	}
}

