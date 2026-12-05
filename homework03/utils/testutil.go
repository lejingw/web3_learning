package testutil

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func NewTestDB(t *testing.T, filename string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(getDBFile(filename)), &gorm.Config{
		// Logger configuration
		Logger: logger.Default.LogMode(logger.Info), // Silent for tests, use logger.Info for development

		// NamingStrategy: Customize how GORM names tables and columns
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   "",    // Prefix for all table names (e.g., "app_")
			SingularTable: false, // Use singular table names (ture -> user instead of users)
			NoLowerCase:   false, // Disable automatic lowercasing
			NameReplacer:  nil,   // Custom name replacer function
		},
	})
	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}
	return db
}

func getDBFile(filename string) string {
	dbDir, err := getDBDir()
	if err != nil {
		return ""
	}

	// Ensure filename contains "sqlite"
	if filename == "" {
		filename = "test.sqlite.db"
	} else {
		// Extract base name and extension
		ext := filepath.Ext(filename)
		if ext == "" {
			ext = ".db"
		}
		base := filename[:len(filename)-len(ext)]
		if base == "" {
			base = "test"
		}
		// Check if "sqlite" is already in the filename (case-insensitive check)
		baseLower := strings.ToLower(base)
		if !strings.Contains(baseLower, "sqlite") {
			filename = base + "_sqlite" + ext
		} else {
			filename = base + ext
		}
	}

	// Database file will be stored in db directory (examples/db)
	return filepath.Join(dbDir, filename)
}

// getDBDir returns the db directory path where SQLite files should be stored
// This function locates the examples/db directory relative to the examples directory
func getDBDir() (string, error) {
	// Get the directory where this file (helpers.go) is located
	// This file is in examples/testutil directory
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", os.ErrInvalid
	}

	// Get the examples directory (parent of testutil)
	testutilDir := filepath.Dir(currentFile)
	examplesDir := filepath.Dir(testutilDir)

	// The db directory is examples/db
	dbDir := filepath.Join(examplesDir, "db")

	// Ensure db directory exists
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return "", err
	}

	return dbDir, nil
}
