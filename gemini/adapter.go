// Package gemini provides the Google Gemini provider adapter.
package gemini

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/skanakakorn/llm-sdk-go"
	"google.golang.org/genai"
)

// Adapter implements the provider adapter for Google Gemini.
type Adapter struct {
	client *genai.Client
}

// NewAdapter creates a new Gemini adapter.
func NewAdapter(ctx context.Context, apiKey string, baseURL string) (*Adapter, error) {
	config := &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	}

	client, err := genai.NewClient(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &Adapter{client: client}, nil
}

// Generate performs a synchronous generation request.
func (a *Adapter) Generate(ctx context.Context, req *llm.Request) (*llm.Response, error) {
	contents, config := a.convertRequest(req)

	result, err := a.client.Models.GenerateContent(ctx, req.Model, contents, config)
	if err != nil {
		return nil, convertError(err)
	}

	return a.convertResponse(result, req.Model), nil
}

// Stream performs a streaming generation request.
func (a *Adapter) Stream(ctx context.Context, req *llm.Request) (llm.Stream, error) {
	contents, config := a.convertRequest(req)

	stream := a.client.Models.GenerateContentStream(ctx, req.Model, contents, config)
	return newGeminiStream(stream), nil
}

func (a *Adapter) convertRequest(req *llm.Request) ([]*genai.Content, *genai.GenerateContentConfig) {
	contents := make([]*genai.Content, 0, len(req.Messages))

	var systemInstruction *genai.Content

	for _, msg := range req.Messages {
		text := ""
		for _, part := range msg.Content {
			if part.Type == llm.ContentPartText {
				text += part.Text
			}
		}

		switch msg.Role {
		case llm.RoleSystem:
			// System instructions are handled separately in Gemini
			systemInstruction = genai.NewContentFromText(text, "user")
		case llm.RoleUser:
			contents = append(contents, genai.NewContentFromText(text, "user"))
		case llm.RoleAssistant:
			contents = append(contents, genai.NewContentFromText(text, "model"))
		case llm.RoleTool:
			// Handle tool results
			for _, tr := range req.ToolResults {
				var response map[string]any
				json.Unmarshal([]byte(tr.Result), &response)
				contents = append(contents, genai.NewContentFromFunctionResponse(tr.CallID, response, "user"))
			}
		}
	}

	config := &genai.GenerateContentConfig{}

	if systemInstruction != nil {
		config.SystemInstruction = systemInstruction
	}

	if req.MaxTokens > 0 {
		config.MaxOutputTokens = int32(req.MaxTokens)
	}
	if req.Temperature > 0 {
		temp := float32(req.Temperature)
		config.Temperature = &temp
	}
	if req.TopP > 0 {
		topP := float32(req.TopP)
		config.TopP = &topP
	}
	if len(req.Stop) > 0 {
		config.StopSequences = req.Stop
	}

	// Convert tools
	if len(req.Tools) > 0 {
		tools := make([]*genai.Tool, 1)
		functionDecls := make([]*genai.FunctionDeclaration, len(req.Tools))

		for i, tool := range req.Tools {
			var schema map[string]any
			json.Unmarshal([]byte(tool.ParametersJSONSchema), &schema)
			functionDecls[i] = &genai.FunctionDeclaration{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  convertSchemaToGenAI(schema),
			}
		}

		tools[0] = &genai.Tool{
			FunctionDeclarations: functionDecls,
		}
		config.Tools = tools
	}

	return contents, config
}

func (a *Adapter) convertResponse(result *genai.GenerateContentResponse, model string) *llm.Response {
	resp := &llm.Response{
		Model:    model,
		Provider: llm.ProviderGemini,
		Raw:      result,
	}

	if result.UsageMetadata != nil {
		resp.Usage = llm.Usage{
			InputTokens:  int(result.UsageMetadata.PromptTokenCount),
			OutputTokens: int(result.UsageMetadata.CandidatesTokenCount),
			TotalTokens:  int(result.UsageMetadata.TotalTokenCount),
		}
	}

	if len(result.Candidates) > 0 {
		candidate := result.Candidates[0]
		resp.FinishReason = convertFinishReason(candidate.FinishReason)

		if candidate.Content != nil {
			for _, part := range candidate.Content.Parts {
				if part.Text != "" {
					resp.Output = append(resp.Output, llm.NewTextMessage(llm.RoleAssistant, part.Text))
				}
				if part.FunctionCall != nil {
					argsJSON, _ := json.Marshal(part.FunctionCall.Args)
					resp.ToolCalls = append(resp.ToolCalls, llm.ToolCall{
						ID:        part.FunctionCall.Name, // Gemini uses name as ID
						Name:      part.FunctionCall.Name,
						Arguments: string(argsJSON),
					})
				}
			}
		}
	}

	return resp
}
