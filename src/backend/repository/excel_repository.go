package repository

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/xuri/excelize/v2"

	"cleardata/models"
)

// ExcelRepository provides thread-safe CRUD operations on the target Excel file.
// Every public method locks the shared mutex before touching the file.
type ExcelRepository struct {
	mu       sync.Mutex
	filePath string
	cfg      *models.AppConfig
}

// NewExcelRepository creates a new ExcelRepository bound to the given config.
func NewExcelRepository(cfg *models.AppConfig) *ExcelRepository {
	return &ExcelRepository{
		filePath: cfg.TargetExcelPath,
		cfg:      cfg,
	}
}

// GetMu returns a pointer to the internal mutex so that services (e.g. BackupService)
// that also read the xlsx file can share the same lock.
func (r *ExcelRepository) GetMu() *sync.Mutex {
	return &r.mu
}

// sheetConfig returns the SheetConfig for the given sheet name, or an error if not found.
func (r *ExcelRepository) sheetConfig(sheetName string) (*models.SheetConfig, error) {
	for i := range r.cfg.Sheets {
		if r.cfg.Sheets[i].SheetName == sheetName {
			return &r.cfg.Sheets[i], nil
		}
	}
	return nil, fmt.Errorf("sheet %q not found in config", sheetName)
}

// pkColumn returns the ColumnConfig that is marked as primary key for the sheet.
func pkColumn(sc *models.SheetConfig) (*models.ColumnConfig, int, error) {
	for i := range sc.Columns {
		if sc.Columns[i].IsPrimaryKey {
			return &sc.Columns[i], i, nil
		}
	}
	return nil, -1, fmt.Errorf("no primary key column defined for sheet %q", sc.SheetName)
}

// colNameToNum converts an Excel column name (e.g. "A", "B", "AA") to a 1-based number.
func colNameToNum(name string) (int, error) {
	if name == "" {
		return 0, fmt.Errorf("empty column name")
	}
	result := 0
	for _, ch := range name {
		if ch < 'A' || ch > 'Z' {
			return 0, fmt.Errorf("invalid column name character: %c", ch)
		}
		result = result*26 + int(ch-'A'+1)
	}
	return result, nil
}

// colNumToName converts a 1-based column number to an Excel column name.
func colNumToName(n int) (string, error) {
	if n <= 0 {
		return "", fmt.Errorf("column number must be positive, got %d", n)
	}
	name := ""
	for n > 0 {
		n--
		name = string(rune('A'+n%26)) + name
		n /= 26
	}
	return name, nil
}

// cellAddr returns the Excel cell address for a given row (1-based) and column offset.
func cellAddr(sc *models.SheetConfig, rowIdx int, colOffset int) (string, error) {
	startNum, err := colNameToNum(sc.DataStartColumn)
	if err != nil {
		return "", fmt.Errorf("invalid data_start_column %q: %w", sc.DataStartColumn, err)
	}
	colName, err := colNumToName(startNum + colOffset)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%d", colName, rowIdx), nil
}

// castValue converts a raw string cell value to the appropriate Go type based on column config.
func castValue(col models.ColumnConfig, raw string) interface{} {
	switch col.Type {
	case "number":
		if f, err := strconv.ParseFloat(raw, 64); err == nil {
			return f
		}
		return raw
	default:
		return raw
	}
}

// readAllRows reads every data row from the sheet and returns them as a slice of maps.
// Keys are column display_names. The file is opened fresh on every call.
// Caller MUST hold the mutex.
func (r *ExcelRepository) readAllRows(sc *models.SheetConfig) ([]map[string]interface{}, error) {
	f, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("excel: cannot open file %q: %w", r.filePath, err)
	}
	defer f.Close()

	_, pkColIdx, err := pkColumn(sc)
	if err != nil {
		return nil, err
	}

	var rows []map[string]interface{}
	rowIdx := sc.DataStartRow

	for {
		// Check if the row has any data by reading the PK cell.
		pkCellAddr, err := cellAddr(sc, rowIdx, pkColIdx)
		if err != nil {
			return nil, err
		}
		pkVal, err := f.GetCellValue(sc.SheetName, pkCellAddr)
		if err != nil {
			return nil, fmt.Errorf("excel: cannot read cell %s: %w", pkCellAddr, err)
		}
		if pkVal == "" {
			break // no more data rows
		}

		row := make(map[string]interface{})
		for colOffset, col := range sc.Columns {
			addr, err := cellAddr(sc, rowIdx, colOffset)
			if err != nil {
				return nil, err
			}
			val, err := f.GetCellValue(sc.SheetName, addr)
			if err != nil {
				return nil, fmt.Errorf("excel: cannot read cell %s: %w", addr, err)
			}
			row[col.DisplayName] = castValue(col, val)
		}
		rows = append(rows, row)
		rowIdx++
	}
	return rows, nil
}

// ListRows returns all data rows for a given sheet as []map[string]interface{}.
func (r *ExcelRepository) ListRows(sheetName string) ([]map[string]interface{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	sc, err := r.sheetConfig(sheetName)
	if err != nil {
		return nil, err
	}
	return r.readAllRows(sc)
}

// GetRow returns a single row by primary key value for a given sheet.
func (r *ExcelRepository) GetRow(sheetName string, pkValue string) (map[string]interface{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	sc, err := r.sheetConfig(sheetName)
	if err != nil {
		return nil, err
	}

	pkCol, _, err := pkColumn(sc)
	if err != nil {
		return nil, err
	}

	rows, err := r.readAllRows(sc)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if fmt.Sprintf("%v", row[pkCol.DisplayName]) == pkValue {
			return row, nil
		}
	}
	return nil, fmt.Errorf("not_found: row with pk=%q not found in sheet %q", pkValue, sheetName)
}

// CreateRow inserts a new row at the end of the data range.
// Returns an error if the primary key already exists.
func (r *ExcelRepository) CreateRow(sheetName string, data map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sc, err := r.sheetConfig(sheetName)
	if err != nil {
		return err
	}

	pkCol, _, err := pkColumn(sc)
	if err != nil {
		return err
	}

	pkValue := fmt.Sprintf("%v", data[pkCol.DisplayName])

	// Validate PK uniqueness.
	existing, err := r.readAllRows(sc)
	if err != nil {
		return err
	}
	for _, row := range existing {
		if fmt.Sprintf("%v", row[pkCol.DisplayName]) == pkValue {
			return fmt.Errorf("duplicate_pk: primary key %q already exists in sheet %q", pkValue, sheetName)
		}
	}

	// Open file, write new row, save.
	f, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return fmt.Errorf("excel: cannot open file: %w", err)
	}
	defer f.Close()

	newRowIdx := sc.DataStartRow + len(existing)
	for colOffset, col := range sc.Columns {
		addr, err := cellAddr(sc, newRowIdx, colOffset)
		if err != nil {
			return err
		}
		val := fmt.Sprintf("%v", data[col.DisplayName])
		if err := f.SetCellValue(sc.SheetName, addr, val); err != nil {
			return fmt.Errorf("excel: cannot set cell %s: %w", addr, err)
		}
	}

	return f.Save()
}

// UpdateRow updates an existing row identified by pkValue.
// Returns an error if the primary key does not exist.
func (r *ExcelRepository) UpdateRow(sheetName string, pkValue string, data map[string]interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sc, err := r.sheetConfig(sheetName)
	if err != nil {
		return err
	}

	pkCol, pkColIdx, err := pkColumn(sc)
	if err != nil {
		return err
	}

	existing, err := r.readAllRows(sc)
	if err != nil {
		return err
	}

	targetRowIdx := -1
	for i, row := range existing {
		if fmt.Sprintf("%v", row[pkCol.DisplayName]) == pkValue {
			targetRowIdx = sc.DataStartRow + i
			break
		}
	}
	if targetRowIdx == -1 {
		return fmt.Errorf("not_found: row with pk=%q not found in sheet %q", pkValue, sheetName)
	}

	f, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return fmt.Errorf("excel: cannot open file: %w", err)
	}
	defer f.Close()

	for colOffset, col := range sc.Columns {
		// Skip PK column — do not allow PK mutation.
		if colOffset == pkColIdx {
			continue
		}
		if val, ok := data[col.DisplayName]; ok {
			addr, err := cellAddr(sc, targetRowIdx, colOffset)
			if err != nil {
				return err
			}
			if err := f.SetCellValue(sc.SheetName, addr, fmt.Sprintf("%v", val)); err != nil {
				return fmt.Errorf("excel: cannot set cell %s: %w", addr, err)
			}
		}
	}

	return f.Save()
}

// DeleteRow removes a row by PK value by shifting subsequent rows up.
func (r *ExcelRepository) DeleteRow(sheetName string, pkValue string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	sc, err := r.sheetConfig(sheetName)
	if err != nil {
		return err
	}

	pkCol, _, err := pkColumn(sc)
	if err != nil {
		return err
	}

	existing, err := r.readAllRows(sc)
	if err != nil {
		return err
	}

	targetIdx := -1
	for i, row := range existing {
		if fmt.Sprintf("%v", row[pkCol.DisplayName]) == pkValue {
			targetIdx = i
			break
		}
	}
	if targetIdx == -1 {
		return fmt.Errorf("not_found: row with pk=%q not found in sheet %q", pkValue, sheetName)
	}

	f, err := excelize.OpenFile(r.filePath)
	if err != nil {
		return fmt.Errorf("excel: cannot open file: %w", err)
	}
	defer f.Close()

	// Shift all rows after the deleted one up by one position.
	for i := targetIdx + 1; i < len(existing); i++ {
		srcRowIdx := sc.DataStartRow + i
		dstRowIdx := sc.DataStartRow + i - 1
		for colOffset := range sc.Columns {
			srcAddr, err := cellAddr(sc, srcRowIdx, colOffset)
			if err != nil {
				return err
			}
			dstAddr, err := cellAddr(sc, dstRowIdx, colOffset)
			if err != nil {
				return err
			}
			val, err := f.GetCellValue(sc.SheetName, srcAddr)
			if err != nil {
				return fmt.Errorf("excel: cannot read cell %s: %w", srcAddr, err)
			}
			if err := f.SetCellValue(sc.SheetName, dstAddr, val); err != nil {
				return fmt.Errorf("excel: cannot set cell %s: %w", dstAddr, err)
			}
		}
	}

	// Clear the last row (now a duplicate after the shift).
	lastRowIdx := sc.DataStartRow + len(existing) - 1
	for colOffset := range sc.Columns {
		addr, err := cellAddr(sc, lastRowIdx, colOffset)
		if err != nil {
			return err
		}
		if err := f.SetCellValue(sc.SheetName, addr, ""); err != nil {
			return fmt.Errorf("excel: cannot clear cell %s: %w", addr, err)
		}
	}

	return f.Save()
}
