package services

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const logIndexPath = "./logs/index_logs.json"
const logBaseDir = "./logs/"

// logEntry represents a single audit log entry.
type logEntry struct {
	Timestamp string                 `json:"timestamp"`
	Operation string                 `json:"operation"`
	Username  string                 `json:"username"`
	Before    map[string]interface{} `json:"before"`
	After     map[string]interface{} `json:"after"`
}

// LogService writes audit log entries for CRUD operations.
type LogService struct{}

// NewLogService creates a new LogService.
func NewLogService() *LogService {
	return &LogService{}
}

// LogOperation writes an audit entry for a CRUD operation.
// sheetName: the sheet being modified
// pkValue: the primary key value of the affected record
// operation: "CREATE" | "UPDATE" | "DELETE"
// before: the row data before the operation (nil for CREATE)
// after: the row data after the operation (nil for DELETE)
// username: from the JWT claims
func (s *LogService) LogOperation(sheetName, pkValue, operation string, before, after map[string]interface{}, username string) error {
	entry := logEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Operation: operation,
		Username:  username,
		Before:    before,
		After:     after,
	}

	// Ensure the per-sheet log directory exists.
	sheetLogDir := fmt.Sprintf("%s%s/", logBaseDir, sheetName)
	if err := os.MkdirAll(sheetLogDir, 0755); err != nil {
		return fmt.Errorf("log: cannot create log dir %s: %w", sheetLogDir, err)
	}

	logFilePath := fmt.Sprintf("%slog_%s.json", sheetLogDir, pkValue)

	// Load existing log entries for this record (or start fresh).
	var entries []logEntry
	data, err := os.ReadFile(logFilePath)
	if err == nil {
		_ = json.Unmarshal(data, &entries)
	}

	// Append new entry.
	entries = append(entries, entry)

	// Write back to log file.
	out, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("log: cannot marshal entries: %w", err)
	}
	if err := os.WriteFile(logFilePath, out, 0644); err != nil {
		return fmt.Errorf("log: cannot write log file %s: %w", logFilePath, err)
	}

	// Update the global index.
	return s.updateIndex(sheetName, pkValue, logFilePath, entry.Timestamp)
}

// updateIndex updates logs/index_logs.json with the latest modification info.
func (s *LogService) updateIndex(sheetName, pkValue, logFilePath, lastMod string) error {
	// Load existing index.
	index := make(map[string]map[string]map[string]string)
	data, err := os.ReadFile(logIndexPath)
	if err == nil {
		_ = json.Unmarshal(data, &index)
	}

	if index[sheetName] == nil {
		index[sheetName] = make(map[string]map[string]string)
	}
	index[sheetName][pkValue] = map[string]string{
		"log_file": logFilePath,
		"last_mod": lastMod,
	}

	out, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("log: cannot marshal index: %w", err)
	}
	return os.WriteFile(logIndexPath, out, 0644)
}
