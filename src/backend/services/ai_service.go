package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ── Provider-agnostic types ───────────────────────────────────────────────────

// AIProvider is the interface for swappable AI providers.
type AIProvider interface {
	Chat(ctx context.Context, systemPrompt string, messages []AIMessage, tools []AITool) (*AIResponse, error)
}

// AIMessage represents a single message in the conversation.
// Role is "user" or "assistant".
// Content is a string for user messages; []ContentBlock for assistant tool-use messages.
type AIMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

// ContentBlock is a typed block within an assistant message (text or tool_use).
type ContentBlock struct {
	Type  string      `json:"type"`            // "text" | "tool_use" | "tool_result"
	ID    string      `json:"id,omitempty"`    // tool_use id
	Name  string      `json:"name,omitempty"`  // tool name
	Input interface{} `json:"input,omitempty"` // tool input map
	Text  string      `json:"text,omitempty"`  // text content
}

// ToolResultContent is used when appending tool results back to the message list.
type ToolResultContent struct {
	Type      string `json:"type"`       // always "tool_result"
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
}

// AITool describes a tool the AI can call.
type AITool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// AIResponse is the provider-agnostic response.
type AIResponse struct {
	StopReason    string           // "end_turn" | "tool_use"
	TextContent   string           // populated when StopReason == "end_turn"
	ToolUseBlocks []AIToolUseBlock // ALL tool_use blocks when StopReason == "tool_use"
	// RawBlocks holds all content blocks from the response for message history.
	RawBlocks []ContentBlock
}

// AIToolUseBlock holds a single tool call from the AI.
type AIToolUseBlock struct {
	ID    string
	Name  string
	Input map[string]interface{}
}

// ── Anthropic implementation ──────────────────────────────────────────────────

const (
	anthropicAPIURL = "https://api.anthropic.com/v1/messages"
	anthropicModel  = "claude-sonnet-4-5"
	anthropicVersion = "2023-06-01"
	anthropicMaxTokens = 4096
)

// AnthropicProvider calls the Anthropic Messages API via raw HTTP.
type AnthropicProvider struct {
	apiKey     string
	httpClient *http.Client
}

// NewAnthropicProvider creates an AnthropicProvider with the given API key.
func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

// anthropicRequest is the JSON body sent to the Anthropic Messages API.
type anthropicRequest struct {
	Model     string        `json:"model"`
	MaxTokens int           `json:"max_tokens"`
	System    string        `json:"system"`
	Messages  []interface{} `json:"messages"`
	Tools     []anthropicTool `json:"tools,omitempty"`
}

// anthropicTool is the Anthropic-specific tool definition shape.
type anthropicTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// anthropicResponse is the JSON body returned by the Anthropic Messages API.
type anthropicResponse struct {
	ID         string `json:"id"`
	Type       string `json:"type"`
	Role       string `json:"role"`
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type  string          `json:"type"`
		Text  string          `json:"text,omitempty"`
		ID    string          `json:"id,omitempty"`
		Name  string          `json:"name,omitempty"`
		Input json.RawMessage `json:"input,omitempty"`
	} `json:"content"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Chat sends a conversation to the Anthropic API and returns a provider-agnostic response.
func (p *AnthropicProvider) Chat(
	ctx context.Context,
	systemPrompt string,
	messages []AIMessage,
	tools []AITool,
) (*AIResponse, error) {
	// Convert AIMessage slice to the raw interface{} slice Anthropic expects.
	// User messages have string content; assistant messages have []ContentBlock.
	rawMessages := make([]interface{}, len(messages))
	for i, m := range messages {
		rawMessages[i] = m
	}

	// Convert tools.
	anthropicTools := make([]anthropicTool, len(tools))
	for i, t := range tools {
		anthropicTools[i] = anthropicTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		}
	}

	reqBody := anthropicRequest{
		Model:     anthropicModel,
		MaxTokens: anthropicMaxTokens,
		System:    systemPrompt,
		Messages:  rawMessages,
		Tools:     anthropicTools,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("ai: failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, anthropicAPIURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("ai: failed to create HTTP request: %w", err)
	}
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", anthropicVersion)
	req.Header.Set("content-type", "application/json")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ai: HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ai: failed to read response body: %w", err)
	}

	var apiResp anthropicResponse
	if err := json.Unmarshal(respBytes, &apiResp); err != nil {
		return nil, fmt.Errorf("ai: failed to parse response JSON: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if apiResp.Error != nil {
			errMsg = fmt.Sprintf("HTTP %d: %s — %s", resp.StatusCode, apiResp.Error.Type, apiResp.Error.Message)
		}
		return nil, fmt.Errorf("ai: Anthropic API error: %s", errMsg)
	}

	// Build provider-agnostic response.
	result := &AIResponse{
		StopReason: apiResp.StopReason,
	}

	rawBlocks := make([]ContentBlock, 0, len(apiResp.Content))

	for _, block := range apiResp.Content {
		switch block.Type {
		case "text":
			result.TextContent = block.Text
			rawBlocks = append(rawBlocks, ContentBlock{
				Type: "text",
				Text: block.Text,
			})
		case "tool_use":
			var inputMap map[string]interface{}
			if len(block.Input) > 0 {
				if err := json.Unmarshal(block.Input, &inputMap); err != nil {
					return nil, fmt.Errorf("ai: failed to parse tool input: %w", err)
				}
			}
			result.ToolUseBlocks = append(result.ToolUseBlocks, AIToolUseBlock{
				ID:    block.ID,
				Name:  block.Name,
				Input: inputMap,
			})
			rawBlocks = append(rawBlocks, ContentBlock{
				Type:  "tool_use",
				ID:    block.ID,
				Name:  block.Name,
				Input: inputMap,
			})
		}
	}

	result.RawBlocks = rawBlocks
	return result, nil
}
