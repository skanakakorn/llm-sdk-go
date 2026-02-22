// Package openai provides the OpenAI provider adapter.
package openai

import (
	"context"
	"encoding/json"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"github.com/skanakakorn/llm-sdk-go"
)

// Adapter implements the provider adapter for OpenAI.
type Adapter struct {
	client *openai.Client
}

// NewAdapter creates a new OpenAI adapter.
func NewAdapter(apiKey string, baseURL string) *Adapter {
	opts := []option.RequestOption{
		option.WithAPIKey(apiKey),
	}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}

	client := openai.NewClient(opts...)
	return &Adapter{client: &client}
}

// Generate performs a synchronous generation request.
func (a *Adapter) Generate(ctx context.Context, req *llm.Request) (*llm.Response, error) {
	openaiReq := a.convertRequest(req)

	resp, err := a.client.Chat.Completions.New(ctx, openaiReq)
	if err != nil {
		return nil, a.convertError(err)
	}

	return a.convertResponse(resp), nil
}

// Stream performs a streaming generation request.
func (a *Adapter) Stream(ctx context.Context, req *llm.Request) (llm.Stream, error) {
	openaiReq := a.convertRequest(req)

	stream := a.client.Chat.Completions.NewStreaming(ctx, openaiReq)
	return newOpenAIStream(stream), nil
}

func (a *Adapter) convertRequest(req *llm.Request) openai.ChatCompletionNewParams {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(req.Messages))

	for _, msg := range req.Messages {
		text := ""
		for _, part := range msg.Content {
			if part.Type == llm.ContentPartText {
				text += part.Text
			}
		}

		switch msg.Role {
		case llm.RoleSystem:
			messages = append(messages, openai.DeveloperMessage(text))
		case llm.RoleUser:
			messages = append(messages, openai.UserMessage(text))
		case llm.RoleAssistant:
			messages = append(messages, openai.AssistantMessage(text))
		case llm.RoleTool:
			// Handle tool results
			for _, tr := range req.ToolResults {
				messages = append(messages, openai.ToolMessage(tr.CallID, tr.Result))
			}
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    req.Model,
		Messages: messages,
	}

	if req.MaxTokens > 0 {
		params.MaxCompletionTokens = openai.Int(int64(req.MaxTokens))
	}
	if req.Temperature > 0 {
		params.Temperature = openai.Float(float64(req.Temperature))
	}
	if req.TopP > 0 {
		params.TopP = openai.Float(float64(req.TopP))
	}
	if len(req.Stop) > 0 {
		params.Stop = openai.ChatCompletionNewParamsStopUnion{OfStringArray: req.Stop}
	}

	// Convert tools
	if len(req.Tools) > 0 {
		tools := make([]openai.ChatCompletionToolUnionParam, len(req.Tools))
		for i, tool := range req.Tools {
			var schema map[string]interface{}
			json.Unmarshal([]byte(tool.ParametersJSONSchema), &schema)
			tools[i] = openai.ChatCompletionFunctionTool(shared.FunctionDefinitionParam{
				Name:        tool.Name,
				Description: openai.String(tool.Description),
				Parameters:  schema,
			})
		}
		params.Tools = tools
	}

	return params
}

func (a *Adapter) convertResponse(resp *openai.ChatCompletion) *llm.Response {
	result := &llm.Response{
		ID:       resp.ID,
		Model:    resp.Model,
		Provider: llm.ProviderOpenAI,
		Raw:      resp,
		Usage: llm.Usage{
			InputTokens:  int(resp.Usage.PromptTokens),
			OutputTokens: int(resp.Usage.CompletionTokens),
			TotalTokens:  int(resp.Usage.TotalTokens),
		},
	}

	if len(resp.Choices) > 0 {
		choice := resp.Choices[0]
		result.FinishReason = convertFinishReason(choice.FinishReason)

		// Convert message content
		if choice.Message.Content != "" {
			result.Output = []llm.Message{
				llm.NewTextMessage(llm.RoleAssistant, choice.Message.Content),
			}
		}

		// Convert tool calls
		for _, tc := range choice.Message.ToolCalls {
			result.ToolCalls = append(result.ToolCalls, llm.ToolCall{
				ID:        tc.ID,
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			})
		}
	}

	return result
}
