package services

import (
	"fmt"
	"strings"

	"cleardata/models"
	"cleardata/repository"
)

// SearchResult holds a single matching row with its sheet context.
type SearchResult struct {
	SheetName  string                 `json:"sheet_name"`
	SheetLabel string                 `json:"sheet_label"`
	Row        map[string]interface{} `json:"row"`
}

// SearchService provides cross-sheet search functionality.
type SearchService struct {
	cfg  *models.AppConfig
	repo *repository.ExcelRepository
}

// NewSearchService creates a SearchService with the given config and repository.
func NewSearchService(cfg *models.AppConfig, repo *repository.ExcelRepository) *SearchService {
	return &SearchService{cfg: cfg, repo: repo}
}

// GlobalSearch searches all configured sheets for rows where any column value
// contains the query string (case-insensitive). Returns all matching rows with
// their sheet context. Uses ExcelRepository.ListRows which holds the mutex.
func (s *SearchService) GlobalSearch(query string) ([]SearchResult, error) {
	if query == "" {
		return []SearchResult{}, nil
	}

	lowerQuery := strings.ToLower(query)
	var results []SearchResult

	for i := range s.cfg.Sheets {
		sc := &s.cfg.Sheets[i]

		rows, err := s.repo.ListRows(sc.SheetName)
		if err != nil {
			return nil, fmt.Errorf("search: failed to list rows for sheet %q: %w", sc.SheetName, err)
		}

		for _, row := range rows {
			if rowMatchesQuery(row, lowerQuery) {
				results = append(results, SearchResult{
					SheetName:  sc.SheetName,
					SheetLabel: sc.SheetName, // label equals sheet name; UI may override
					Row:        row,
				})
			}
		}
	}

	if results == nil {
		results = []SearchResult{}
	}
	return results, nil
}

// rowMatchesQuery returns true if any value in the row contains the query string
// (case-insensitive comparison).
func rowMatchesQuery(row map[string]interface{}, lowerQuery string) bool {
	for _, v := range row {
		cell := strings.ToLower(fmt.Sprintf("%v", v))
		if strings.Contains(cell, lowerQuery) {
			return true
		}
	}
	return false
}
