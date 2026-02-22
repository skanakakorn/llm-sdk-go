package gemini

import (
	"context"
	"testing"

	"github.com/skanakakorn/llm-sdk-go"
	"google.golang.org/genai"
)

func TestConvertFinishReason(t *testing.T) {
	tests := []struct {
		name   string
		reason genai.FinishReason
		want   llm.FinishReason
	}{
		{"stop", genai.FinishReasonStop, llm.FinishReasonStop},
		{"max_tokens", genai.FinishReasonMaxTokens, llm.FinishReasonLength},
		{"safety", genai.FinishReasonSafety, llm.FinishReasonStop},
		{"recitation", genai.FinishReasonRecitation, llm.FinishReasonStop},
		{"other", genai.FinishReasonOther, llm.FinishReasonStop},
		{"unspecified", genai.FinishReasonUnspecified, llm.FinishReasonStop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertFinishReason(tt.reason)
			if got != tt.want {
				t.Errorf("convertFinishReason(%q) = %v, want %v", tt.reason, got, tt.want)
			}
		})
	}
}

func TestConvertSchemaToGenAI(t *testing.T) {
	tests := []struct {
		name   string
		schema map[string]any
		check  func(*genai.Schema) bool
	}{
		{
			name:   "nil schema",
			schema: nil,
			check: func(s *genai.Schema) bool {
				return s == nil
			},
		},
		{
			name: "string type",
			schema: map[string]any{
				"type": "string",
			},
			check: func(s *genai.Schema) bool {
				return s.Type == genai.TypeString
			},
		},
		{
			name: "object with properties",
			schema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{
						"type":        "string",
						"description": "The name",
					},
				},
				"required": []any{"name"},
			},
			check: func(s *genai.Schema) bool {
				if s.Type != genai.TypeObject {
					return false
				}
				if len(s.Properties) != 1 {
					return false
				}
				nameProp, ok := s.Properties["name"]
				if !ok {
					return false
				}
				if nameProp.Type != genai.TypeString {
					return false
				}
				if nameProp.Description != "The name" {
					return false
				}
				if len(s.Required) != 1 || s.Required[0] != "name" {
					return false
				}
				return true
			},
		},
		{
			name: "array type",
			schema: map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "integer",
				},
			},
			check: func(s *genai.Schema) bool {
				return s.Type == genai.TypeArray && s.Items != nil && s.Items.Type == genai.TypeInteger
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := convertSchemaToGenAI(tt.schema)
			if !tt.check(got) {
				t.Errorf("convertSchemaToGenAI() failed check for %s", tt.name)
			}
		})
	}
}

func TestNewAdapter(t *testing.T) {
	// Note: This test requires no API key but validates adapter creation
	// Without a valid API key, the adapter creation should still succeed
	// (validation happens on first API call)
	ctx := context.Background()

	// Test with empty key (should succeed in creating adapter but fail on API calls)
	adapter, err := NewAdapter(ctx, "test-api-key", "")
	if err != nil {
		t.Fatalf("NewAdapter() returned error: %v", err)
	}
	if adapter == nil {
		t.Fatal("NewAdapter() returned nil adapter")
	}
	if adapter.client == nil {
		t.Error("NewAdapter().client is nil")
	}
}

func TestConvertError(t *testing.T) {
	// Test nil error
	if err := convertError(nil); err != nil {
		t.Errorf("convertError(nil) = %v, want nil", err)
	}

	// Test non-API error passthrough
	regularErr := llm.ErrInvalidModel
	if err := convertError(regularErr); err != regularErr {
		t.Errorf("convertError should pass through non-API errors")
	}
}

