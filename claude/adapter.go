// Package claude provides the Anthropic Claude provider adapter.
package claude

import (
	"context"
	"encoding/json"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/skanakakorn/llm-sdk-go"
)

// Adapter implements the provider adapter for Anthropic Claude.
type Adapter struct {
	client anthropic.Client
}

// NewAdapter creates a new Claude adapter.
func NewAdapter(apiKey string, baseURL string) *Adapter {
	opts := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}

	client := anthropic.NewClient(opts...)
	return &Adapter{client: client}
}

// Generate performs a synchronous generation request.
func (a *Adapter) Generate(ctx context.Context, req *llm.Request) (*llm.Response, error) {
	claudeReq := a.convertRequest(req)

	resp, err := a.client.Messages.New(ctx, claudeReq)
	if err != nil {
		return nil, convertError(err)
	}

	return a.convertResponse(resp, req.Model), nil
}

// Stream performs a streaming generation request.
func (a *Adapter) Stream(ctx context.Context, req *llm.Request) (llm.Stream, error) {
	claudeReq := a.convertRequest(req)

	stream := a.client.Messages.NewStreaming(ctx, claudeReq)
	return newClaudeStream(stream), nil
}

func (a *Adapter) convertRequest(req *llm.Request) anthropic.MessageNewParams {
	messages := make([]anthropic.MessageParam, 0, len(req.Messages))
	var systemBlocks []anthropic.TextBlockParam

	for _, msg := range req.Messages {
		text := ""
		for _, part := range msg.Content {
			if part.Type == llm.ContentPartText {
				text += part.Text
			}
		}

		switch msg.Role {
		case llm.RoleSystem:
			// System messages are handled separately in Claude
			systemBlocks = append(systemBlocks, anthropic.TextBlockParam{Text: text})
		case llm.RoleUser:
			messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(text)))
		case llm.RoleAssistant:
			messages = append(messages, anthropic.NewAssistantMessage(anthropic.NewTextBlock(text)))
		case llm.RoleTool:
			// Handle tool results
			for _, tr := range req.ToolResults {
				messages = append(messages, anthropic.NewUserMessage(
					anthropic.NewToolResultBlock(tr.CallID, tr.Result, false),
				))
			}
		}
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		Messages:  messages,
		MaxTokens: int64(req.MaxTokens),
	}

	// Set default max tokens if not specified
	if req.MaxTokens == 0 {
		params.MaxTokens = 4096
	}

	if len(systemBlocks) > 0 {
		params.System = systemBlocks
	}

	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(float64(req.Temperature))
	}
	if req.TopP > 0 {
		params.TopP = anthropic.Float(float64(req.TopP))
	}
	if len(req.Stop) > 0 {
		params.StopSequences = req.Stop
	}

	// Convert tools
	if len(req.Tools) > 0 {
		tools := make([]anthropic.ToolUnionParam, len(req.Tools))
		for i, tool := range req.Tools {
			var schema map[string]any
			json.Unmarshal([]byte(tool.ParametersJSONSchema), &schema)

			// Build ToolInputSchemaParam from the JSON schema
			inputSchema := anthropic.ToolInputSchemaParam{
				Properties: schema["properties"],
			}

			// Extract required fields if present
			if req, ok := schema["required"].([]any); ok {
				required := make([]string, 0, len(req))
				for _, r := range req {
					if s, ok := r.(string); ok {
						required = append(required, s)
					}
				}
				inputSchema.Required = required
			}

			tools[i] = anthropic.ToolUnionParam{
				OfTool: &anthropic.ToolParam{
					Name:        tool.Name,
					Description: anthropic.String(tool.Description),
					InputSchema: inputSchema,
				},
			}
		}
		params.Tools = tools
	}

	return params
}

func (a *Adapter) convertResponse(resp *anthropic.Message, model string) *llm.Response {
	result := &llm.Response{
		ID:       resp.ID,
		Model:    model,
		Provider: llm.ProviderClaude,
		Raw:      resp,
		Usage: llm.Usage{
			InputTokens:  int(resp.Usage.InputTokens),
			OutputTokens: int(resp.Usage.OutputTokens),
			TotalTokens:  int(resp.Usage.InputTokens + resp.Usage.OutputTokens),
		},
		FinishReason: convertFinishReason(resp.StopReason),
	}

	// Convert content blocks
	for _, block := range resp.Content {
		switch block.Type {
		case "text":
			if block.Text != "" {
				result.Output = append(result.Output, llm.NewTextMessage(llm.RoleAssistant, block.Text))
			}
		case "tool_use":
			argsJSON, _ := json.Marshal(block.Input)
			result.ToolCalls = append(result.ToolCalls, llm.ToolCall{
				ID:        block.ID,
				Name:      block.Name,
				Arguments: string(argsJSON),
			})
		}
	}

	return result
}
