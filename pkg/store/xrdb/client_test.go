package xrdb

import (
	"path/filepath"
	"testing"
)

func TestBuildSQLite(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Name = "test"
	cfg.Type = SQLiteRDB
	cfg.DSN = filepath.Join(t.TempDir(), "test.db")
	cfg.EnableTrace = false
	cfg.EnableMetric = false

	client, err := cfg.Build()
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	defer client.Close()

	if err := client.Exec("CREATE TABLE t (id INTEGER PRIMARY KEY)").Error; err != nil {
		t.Fatalf("exec: %v", err)
	}
}

func TestBuildEmptyDSN(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Name = "test"
	cfg.Type = SQLiteRDB

	if _, err := cfg.Build(); err == nil {
		t.Fatal("expected empty dsn error")
	}
}
