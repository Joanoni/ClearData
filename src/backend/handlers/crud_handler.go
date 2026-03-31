package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"cleardata/models"
	"cleardata/repository"
	"cleardata/services"
)

// CRUDHandler holds the dependencies for all CRUD and dashboard endpoints.
type CRUDHandler struct {
	cfg    *models.AppConfig
	repo   *repository.ExcelRepository
	backup *services.BackupService
	logger *services.LogService
}

// NewCRUDHandler creates a CRUDHandler with all required dependencies.
func NewCRUDHandler(
	cfg *models.AppConfig,
	repo *repository.ExcelRepository,
	backup *services.BackupService,
	logger *services.LogService,
) *CRUDHandler {
	return &CRUDHandler{
		cfg:    cfg,
		repo:   repo,
		backup: backup,
		logger: logger,
	}
}

// findSheet returns the SheetConfig for the given name, or nil if not found.
func (h *CRUDHandler) findSheet(name string) *models.SheetConfig {
	for i := range h.cfg.Sheets {
		if h.cfg.Sheets[i].SheetName == name {
			return &h.cfg.Sheets[i]
		}
	}
	return nil
}

// pkColumnName returns the display_name of the primary key column for a sheet.
func pkColumnName(sc *models.SheetConfig) string {
	for _, col := range sc.Columns {
		if col.IsPrimaryKey {
			return col.DisplayName
		}
	}
	return ""
}

// filterListColumns returns a copy of the row containing only show_in_list columns.
func filterListColumns(sc *models.SheetConfig, row map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{})
	for _, col := range sc.Columns {
		if col.ShowInList {
			out[col.DisplayName] = row[col.DisplayName]
		}
	}
	return out
}

// validateRequired checks that all is_required columns are present and non-empty in data.
// Returns the name of the first missing field, or "" if all present.
func validateRequired(sc *models.SheetConfig, data map[string]interface{}) string {
	for _, col := range sc.Columns {
		if col.IsRequired {
			val, ok := data[col.DisplayName]
			if !ok {
				return col.DisplayName
			}
			if s, isStr := val.(string); isStr && strings.TrimSpace(s) == "" {
				return col.DisplayName
			}
		}
	}
	return ""
}

// isNotFound returns true when the repository error indicates a missing record.
func isNotFound(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "not_found:")
}

// isDuplicatePK returns true when the repository error indicates a PK conflict.
func isDuplicatePK(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "duplicate_pk:")
}

// afterWrite calls IncrementCounter + TriggerIfNeeded after every successful mutation.
func (h *CRUDHandler) afterWrite() {
	h.backup.IncrementCounter()
	_ = h.backup.TriggerIfNeeded()
}

// ── List rows ────────────────────────────────────────────────────────────────

// listRowsResponse is the paginated envelope returned by ListRows.
type listRowsResponse struct {
	Total    int                      `json:"total"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"page_size"`
	Rows     []map[string]interface{} `json:"rows"`
}

// ListRows handles GET /api/sheets/:sheet/rows
// Query params:
//   - page      int    1-based page number (default 1)
//   - page_size int    rows per page (default 20, max 200)
//   - filters   string URL-encoded JSON object {"ColumnName":"value",...}
func (h *CRUDHandler) ListRows(c *gin.Context) {
	sheetName := c.Param("sheet")
	sc := h.findSheet(sheetName)
	if sc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	// ── Parse pagination params ──────────────────────────────────────────────
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v >= 1 {
			page = v
		}
	}
	if ps := c.Query("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil && v >= 1 {
			if v > 200 {
				v = 200
			}
			pageSize = v
		}
	}

	// ── Parse filters param ──────────────────────────────────────────────────
	var filters map[string]string
	if f := c.Query("filters"); f != "" {
		if err := json.Unmarshal([]byte(f), &filters); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid filters JSON: " + err.Error()})
			return
		}
	}

	// ── Fetch all rows from repository ───────────────────────────────────────
	rows, err := h.repo.ListRows(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// ── Apply AND-logic multi-column filter ──────────────────────────────────
	filtered := rows
	if len(filters) > 0 {
		filtered = make([]map[string]interface{}, 0, len(rows))
		for _, row := range rows {
			match := true
			for col, val := range filters {
				cellVal := fmt.Sprintf("%v", row[col])
				if !strings.Contains(strings.ToLower(cellVal), strings.ToLower(val)) {
					match = false
					break
				}
			}
			if match {
				filtered = append(filtered, row)
			}
		}
	}

	total := len(filtered)

	// ── Paginate ─────────────────────────────────────────────────────────────
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageRows := filtered[start:end]

	// ── Apply show_in_list column filter ─────────────────────────────────────
	result := make([]map[string]interface{}, 0, len(pageRows))
	for _, row := range pageRows {
		result = append(result, filterListColumns(sc, row))
	}

	c.JSON(http.StatusOK, listRowsResponse{
		Total:    total,
		Page:     page,
		PageSize: pageSize,
		Rows:     result,
	})
}

// ── Get single row ───────────────────────────────────────────────────────────

// GetRow handles GET /api/sheets/:sheet/rows/:pk
func (h *CRUDHandler) GetRow(c *gin.Context) {
	sheetName := c.Param("sheet")
	pkValue := c.Param("pk")

	sc := h.findSheet(sheetName)
	if sc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	row, err := h.repo.GetRow(sheetName, pkValue)
	if err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, row)
}

// ── Create row ───────────────────────────────────────────────────────────────

// CreateRow handles POST /api/sheets/:sheet/rows
func (h *CRUDHandler) CreateRow(c *gin.Context) {
	sheetName := c.Param("sheet")
	sc := h.findSheet(sheetName)
	if sc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	if missing := validateRequired(sc, data); missing != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required field: " + missing})
		return
	}

	if err := h.repo.CreateRow(sheetName, data); err != nil {
		if isDuplicatePK(err) {
			c.JSON(http.StatusConflict, gin.H{"error": "primary key already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	pkVal := fmt.Sprintf("%v", data[pkColumnName(sc)])
	username := c.GetString("username")
	_ = h.logger.LogOperation(sheetName, pkVal, "CREATE", nil, data, username)
	h.afterWrite()

	c.JSON(http.StatusCreated, gin.H{"message": "row created"})
}

// ── Update row ───────────────────────────────────────────────────────────────

// UpdateRow handles PUT /api/sheets/:sheet/rows/:pk
func (h *CRUDHandler) UpdateRow(c *gin.Context) {
	sheetName := c.Param("sheet")
	pkValue := c.Param("pk")

	sc := h.findSheet(sheetName)
	if sc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	var data map[string]interface{}
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}

	if missing := validateRequired(sc, data); missing != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing required field: " + missing})
		return
	}

	// Capture before state for audit log.
	before, _ := h.repo.GetRow(sheetName, pkValue)

	if err := h.repo.UpdateRow(sheetName, pkValue, data); err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Capture after state.
	after, _ := h.repo.GetRow(sheetName, pkValue)

	username := c.GetString("username")
	_ = h.logger.LogOperation(sheetName, pkValue, "UPDATE", before, after, username)
	h.afterWrite()

	c.JSON(http.StatusOK, gin.H{"message": "row updated"})
}

// ── Delete row ───────────────────────────────────────────────────────────────

// DeleteRow handles DELETE /api/sheets/:sheet/rows/:pk
func (h *CRUDHandler) DeleteRow(c *gin.Context) {
	sheetName := c.Param("sheet")
	pkValue := c.Param("pk")

	sc := h.findSheet(sheetName)
	if sc == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	// Capture before state for audit log.
	before, _ := h.repo.GetRow(sheetName, pkValue)

	if err := h.repo.DeleteRow(sheetName, pkValue); err != nil {
		if isNotFound(err) {
			c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	username := c.GetString("username")
	_ = h.logger.LogOperation(sheetName, pkValue, "DELETE", before, nil, username)
	h.afterWrite()

	c.JSON(http.StatusOK, gin.H{"message": "row deleted"})
}

// ── Row audit logs ───────────────────────────────────────────────────────────

// GetRowLogs handles GET /api/sheets/:sheet/rows/:pk/logs
// Returns the full audit log for a single record.
// Returns 200 [] when no log file exists yet.
// Returns 404 when the sheet name is not in the config.
func (h *CRUDHandler) GetRowLogs(c *gin.Context) {
	sheetName := c.Param("sheet")
	pkValue := c.Param("pk")

	if h.findSheet(sheetName) == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "sheet not found: " + sheetName})
		return
	}

	entries, err := h.logger.GetRowLogs(sheetName, pkValue)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, entries)
}

// ── Dashboard ────────────────────────────────────────────────────────────────

// sheetDashboard is the per-sheet payload for the dashboard response.
type sheetDashboard struct {
	SheetName   string                   `json:"sheet_name"`
	RecentItems []map[string]interface{} `json:"recent_items"`
}

// Dashboard handles GET /api/dashboard
func (h *CRUDHandler) Dashboard(c *gin.Context) {
	n := h.cfg.HomeDashboard.RecentItemsCount
	result := make([]sheetDashboard, 0, len(h.cfg.Sheets))

	for i := range h.cfg.Sheets {
		sc := &h.cfg.Sheets[i]
		rows, err := h.repo.ListRows(sc.SheetName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Take the last N rows.
		start := len(rows) - n
		if start < 0 {
			start = 0
		}
		recent := rows[start:]

		filtered := make([]map[string]interface{}, 0, len(recent))
		for _, row := range recent {
			filtered = append(filtered, filterListColumns(sc, row))
		}

		result = append(result, sheetDashboard{
			SheetName:   sc.SheetName,
			RecentItems: filtered,
		})
	}

	c.JSON(http.StatusOK, gin.H{"sheets": result})
}
