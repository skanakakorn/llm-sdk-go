package gemini

import (
	"github.com/skanakakorn/llm-sdk-go"
	"google.golang.org/genai"
)

// convertFinishReason converts Gemini finish reason to unified finish reason.
func convertFinishReason(reason genai.FinishReason) llm.FinishReason {
	switch reason {
	case genai.FinishReasonStop:
		return llm.FinishReasonStop
	case genai.FinishReasonMaxTokens:
		return llm.FinishReasonLength
	case genai.FinishReasonSafety:
		return llm.FinishReasonStop
	case genai.FinishReasonRecitation:
		return llm.FinishReasonStop
	case genai.FinishReasonOther:
		return llm.FinishReasonStop
	default:
		return llm.FinishReasonStop
	}
}

// convertError converts Gemini errors to unified API errors.
func convertError(err error) error {
	if err == nil {
		return nil
	}

	// Gemini SDK uses APIError type
	if apiErr, ok := err.(*genai.APIError); ok {
		return &llm.APIError{
			Provider:   llm.ProviderGemini,
			StatusCode: int(apiErr.Code),
			Message:    apiErr.Message,
			Type:       "gemini_error",
			Raw:        apiErr,
		}
	}

	return err
}

// convertSchemaToGenAI converts a JSON schema map to Gemini's Schema type.
func convertSchemaToGenAI(schema map[string]any) *genai.Schema {
	if schema == nil {
		return nil
	}

	result := &genai.Schema{}

	// Convert type
	if typeVal, ok := schema["type"].(string); ok {
		switch typeVal {
		case "object":
			result.Type = genai.TypeObject
		case "array":
			result.Type = genai.TypeArray
		case "string":
			result.Type = genai.TypeString
		case "number":
			result.Type = genai.TypeNumber
		case "integer":
			result.Type = genai.TypeInteger
		case "boolean":
			result.Type = genai.TypeBoolean
		}
	}

	// Convert description
	if desc, ok := schema["description"].(string); ok {
		result.Description = desc
	}

	// Convert properties
	if props, ok := schema["properties"].(map[string]any); ok {
		result.Properties = make(map[string]*genai.Schema)
		for key, val := range props {
			if propMap, ok := val.(map[string]any); ok {
				result.Properties[key] = convertSchemaToGenAI(propMap)
			}
		}
	}

	// Convert required
	if required, ok := schema["required"].([]any); ok {
		result.Required = make([]string, len(required))
		for i, r := range required {
			if s, ok := r.(string); ok {
				result.Required[i] = s
			}
		}
	}

	// Convert items (for array types)
	if items, ok := schema["items"].(map[string]any); ok {
		result.Items = convertSchemaToGenAI(items)
	}

	// Convert enum
	if enum, ok := schema["enum"].([]any); ok {
		result.Enum = make([]string, len(enum))
		for i, e := range enum {
			if s, ok := e.(string); ok {
				result.Enum[i] = s
			}
		}
	}

	return result
}

