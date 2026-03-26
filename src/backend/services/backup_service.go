package services

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"cleardata/models"
	"cleardata/repository"
)

const backupIndexPath = "./backups/index_backups.json"
const backupDir = "./backups/"

// backupEntry represents a single entry in the backup index.
type backupEntry struct {
	Filename  string `json:"filename"`
	Timestamp string `json:"timestamp"`
}

// BackupService manages backup rotation for the Excel file.
type BackupService struct {
	mu      *sync.Mutex
	cfg     *models.AppConfig
	repo    *repository.ExcelRepository
	counter int
}

// NewBackupService creates a BackupService that shares the repository's mutex.
func NewBackupService(cfg *models.AppConfig, repo *repository.ExcelRepository) *BackupService {
	return &BackupService{
		mu:   repo.GetMu(),
		cfg:  cfg,
		repo: repo,
	}
}

// IncrementCounter increments the in-memory modification counter by 1.
func (s *BackupService) IncrementCounter() {
	s.counter++
}

// TriggerIfNeeded checks the modification counter. If it has reached
// modifications_threshold, creates a timestamped backup, updates the index,
// enforces max_backups_to_keep, and resets the counter.
func (s *BackupService) TriggerIfNeeded() error {
	if s.counter < s.cfg.BackupPolicy.ModificationsThreshold {
		return nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Generate backup filename.
	now := time.Now()
	filename := fmt.Sprintf("backup_%s.xlsx", now.Format("20060102_150405"))
	destPath := backupDir + filename

	// Ensure backup directory exists.
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("backup: cannot create backup dir: %w", err)
	}

	// Copy the xlsx file.
	if err := copyFile(s.cfg.TargetExcelPath, destPath); err != nil {
		return fmt.Errorf("backup: cannot copy xlsx: %w", err)
	}

	// Load existing index.
	index, err := loadBackupIndex()
	if err != nil {
		return fmt.Errorf("backup: cannot load index: %w", err)
	}

	// Append new entry.
	index = append(index, backupEntry{
		Filename:  filename,
		Timestamp: now.UTC().Format(time.RFC3339),
	})

	// Enforce max_backups_to_keep — delete oldest entries from disk and index.
	maxKeep := s.cfg.BackupPolicy.MaxBackupsToKeep
	for len(index) > maxKeep {
		oldest := index[0]
		_ = os.Remove(backupDir + oldest.Filename)
		index = index[1:]
	}

	// Save updated index.
	if err := saveBackupIndex(index); err != nil {
		return fmt.Errorf("backup: cannot save index: %w", err)
	}

	// Reset counter.
	s.counter = 0
	return nil
}

// loadBackupIndex reads and parses backups/index_backups.json.
func loadBackupIndex() ([]backupEntry, error) {
	data, err := os.ReadFile(backupIndexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []backupEntry{}, nil
		}
		return nil, err
	}
	var index []backupEntry
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, err
	}
	return index, nil
}

// saveBackupIndex writes the backup index to disk.
func saveBackupIndex(index []backupEntry) error {
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(backupIndexPath, data, 0644)
}

// copyFile copies src to dst.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
