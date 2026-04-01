package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"cleardata/models"
	"cleardata/repository"
	"cleardata/services"
)

const maxAgentIterations = 10

// AIHandler handles the AI chat endpoint.
type AIHandler struct {
	cfg       *models.AppConfig
	repo      *repository.ExcelRepository
	searchSvc *services.SearchService
	ai        services.AIProvider
}

// NewAIHandler creates an AIHandler with all required dependencies.
func NewAIHandler(
	cfg *models.AppConfig,
	repo *repository.ExcelRepository,
	searchSvc *services.SearchService,
	ai services.AIProvider,
) *AIHandler {
	return &AIHandler{
		cfg:       cfg,
		repo:      repo,
		searchSvc: searchSvc,
		ai:        ai,
	}
}

// ── Request / Response types ──────────────────────────────────────────────────

type chatRequest struct {
	Messages []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type tablePayload struct {
	Columns []string                 `json:"columns"`
	Rows    []map[string]interface{} `json:"rows"`
}

type chatResponse struct {
	Reply string        `json:"reply"`
	Table *tablePayload `json:"table"`
}

// ── Tool definitions ──────────────────────────────────────────────────────────

func buildTools() []services.AITool {
	return []services.AITool{
		{
			Name:        "get_config",
			Description: "Returns the full data configuration: all sheet names, column names, field types, and display names available in the system.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{},
				"required":   []string{},
			},
		},
		{
			Name:        "list_rows",
			Description: "List all rows from a specific sheet. Returns every record in the sheet.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"sheet_name": map[string]interface{}{
						"type":        "string",
						"description": "The exact sheet_name value from the configuration.",
					},
				},
				"required": []string{"sheet_name"},
			},
		},
		{
			Name:        "get_row",
			Description: "Get a single row by its primary key value from a specific sheet.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"sheet_name": map[string]interface{}{
						"type":        "string",
						"description": "The exact sheet_name value from the configuration.",
					},
					"pk_value": map[string]interface{}{
						"type":        "string",
						"description": "The primary key value of the row to retrieve.",
					},
				},
				"required": []string{"sheet_name", "pk_value"},
			},
		},
		{
			Name:        "global_search",
			Description: "Search all configured sheets for rows where any column value contains the query string (case-insensitive).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{
						"type":        "string",
						"description": "The text to search for across all sheets and columns.",
					},
				},
				"required": []string{"query"},
			},
		},
	}
}

// ── System prompt ─────────────────────────────────────────────────────────────

func (h *AIHandler) buildSystemPrompt() string {
	return `You are ClearData Assistant, an AI that helps users query and understand data stored in Excel spreadsheets managed by the ClearData system.

You have access to tools to read data from the configured spreadsheets. You are READ-ONLY — you cannot create, update, or delete any data.

Use the get_config tool first to discover available sheets and columns before calling list_rows, get_row, or global_search.

When presenting data results, be concise and helpful. If the user asks for a list of items, use the appropriate tool and summarize the results.

Speak in portuguese and be as concise as possible in your responses.`
}

// ── Tool execution ────────────────────────────────────────────────────────────

// toolResult holds the raw result of a tool call for table extraction.
type toolResult struct {
	toolName  string
	sheetName string
	rows      []map[string]interface{}
	searchRes []services.SearchResult
}

// executeTool dispatches a tool call and returns the JSON string result plus metadata.
func (h *AIHandler) executeTool(tool *services.AIToolUseBlock) (string, *toolResult) {
	switch tool.Name {
	case "get_config":
		b, err := json.Marshal(h.cfg)
		if err != nil {
			return fmt.Sprintf(`{"error": %q}`, err.Error()), nil
		}
		return string(b), nil

	case "list_rows":
		sheetName, _ := tool.Input["sheet_name"].(string)
		rows, err := h.repo.ListRows(sheetName)
		if err != nil {
			return fmt.Sprintf(`{"error": %q}`, err.Error()), nil
		}
		b, _ := json.Marshal(rows)
		return string(b), &toolResult{toolName: "list_rows", sheetName: sheetName, rows: rows}

	case "get_row":
		sheetName, _ := tool.Input["sheet_name"].(string)
		pkValue, _ := tool.Input["pk_value"].(string)
		row, err := h.repo.GetRow(sheetName, pkValue)
		if err != nil {
			return fmt.Sprintf(`{"error": %q}`, err.Error()), nil
		}
		b, _ := json.Marshal(row)
		return string(b), &toolResult{toolName: "get_row", sheetName: sheetName, rows: []map[string]interface{}{row}}

	case "global_search":
		query, _ := tool.Input["query"].(string)
		results, err := h.searchSvc.GlobalSearch(query)
		if err != nil {
			return fmt.Sprintf(`{"error": %q}`, err.Error()), nil
		}
		b, _ := json.Marshal(results)
		return string(b), &toolResult{toolName: "global_search", searchRes: results}

	default:
		return fmt.Sprintf(`{"error": "unknown tool: %s"}`, tool.Name), nil
	}
}

// ── Table extraction ──────────────────────────────────────────────────────────

// extractTable builds a tablePayload from the last tool result, if applicable.
func (h *AIHandler) extractTable(last *toolResult) *tablePayload {
	if last == nil {
		return nil
	}

	switch last.toolName {
	case "list_rows":
		sc := h.findSheetConfig(last.sheetName)
		if sc == nil || len(last.rows) == 0 {
			return nil
		}
		cols := make([]string, 0)
		for _, col := range sc.Columns {
			if col.ShowInList {
				cols = append(cols, col.DisplayName)
			}
		}
		filteredRows := make([]map[string]interface{}, 0, len(last.rows))
		for _, row := range last.rows {
			filtered := make(map[string]interface{})
			for _, c := range cols {
				filtered[c] = row[c]
			}
			filteredRows = append(filteredRows, filtered)
		}
		return &tablePayload{Columns: cols, Rows: filteredRows}

	case "get_row":
		if len(last.rows) == 0 {
			return nil
		}
		row := last.rows[0]
		cols := make([]string, 0, len(row))
		for k := range row {
			cols = append(cols, k)
		}
		return &tablePayload{Columns: cols, Rows: last.rows}

	case "global_search":
		if len(last.searchRes) == 0 {
			return nil
		}
		colSet := make(map[string]struct{})
		rows := make([]map[string]interface{}, 0, len(last.searchRes))
		for _, sr := range last.searchRes {
			enriched := make(map[string]interface{})
			enriched["_sheet"] = sr.SheetName
			for k, v := range sr.Row {
				enriched[k] = v
				colSet[k] = struct{}{}
			}
			rows = append(rows, enriched)
		}
		cols := []string{"_sheet"}
		for k := range colSet {
			cols = append(cols, k)
		}
		return &tablePayload{Columns: cols, Rows: rows}
	}

	return nil
}

// findSheetConfig returns the SheetConfig for the given name, or nil.
func (h *AIHandler) findSheetConfig(name string) *models.SheetConfig {
	for i := range h.cfg.Sheets {
		if h.cfg.Sheets[i].SheetName == name {
			return &h.cfg.Sheets[i]
		}
	}
	return nil
}

// ── Chat handler ──────────────────────────────────────────────────────────────

// Chat handles POST /api/ai/chat
func (h *AIHandler) Chat(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if len(req.Messages) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "messages array must not be empty"})
		return
	}

	// Convert incoming messages to AIMessage slice.
	messages := make([]services.AIMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		messages = append(messages, services.AIMessage{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	systemPrompt := h.buildSystemPrompt()
	tools := buildTools()
	ctx := c.Request.Context()

	var lastToolResult *toolResult
	var finalText string

	for iteration := 0; iteration < maxAgentIterations; iteration++ {
		resp, err := h.ai.Chat(ctx, systemPrompt, messages, tools)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "AI provider error: " + err.Error()})
			return
		}

		// Append the assistant's response blocks to the message history.
		messages = append(messages, services.AIMessage{
			Role:    "assistant",
			Content: resp.RawBlocks,
		})

		if resp.StopReason == "end_turn" {
			finalText = resp.TextContent
			break
		}

		if resp.StopReason == "tool_use" && len(resp.ToolUseBlocks) > 0 {
			// Build a single user message containing one tool_result per tool_use block.
			// The Anthropic protocol requires that every tool_use id from the assistant
			// message is answered by a corresponding tool_result in the very next user message.
			toolResultContent := make([]services.ToolResultContent, 0, len(resp.ToolUseBlocks))
			for i := range resp.ToolUseBlocks {
				toolBlock := &resp.ToolUseBlocks[i]
				toolJSON, tr := h.executeTool(toolBlock)
				if tr != nil {
					lastToolResult = tr
				}
				toolResultContent = append(toolResultContent, services.ToolResultContent{
					Type:      "tool_result",
					ToolUseID: toolBlock.ID,
					Content:   toolJSON,
				})
			}
			messages = append(messages, services.AIMessage{
				Role:    "user",
				Content: toolResultContent,
			})
			continue
		}

		// Unexpected stop reason — treat as end.
		finalText = resp.TextContent
		break
	}

	if finalText == "" {
		finalText = "I was unable to generate a response. Please try again."
	}

	table := h.extractTable(lastToolResult)

	c.JSON(http.StatusOK, chatResponse{
		Reply: finalText,
		Table: table,
	})
}

// ── Global search standalone handler ─────────────────────────────────────────

// GlobalSearchHandler returns a Gin handler for GET /api/search?q=<query>.
// It is a standalone function (not a method) so it can close over SearchService
// without requiring it to be added to CRUDHandler.
func GlobalSearchHandler(searchSvc *services.SearchService) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := strings.TrimSpace(c.Query("q"))

		results, err := searchSvc.GlobalSearch(query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"query":   query,
			"results": results,
		})
	}
}
