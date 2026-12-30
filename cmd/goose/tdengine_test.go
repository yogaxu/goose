package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGooseInitForTDengine(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "migrations")
	if err := gooseInitForDriver(dir, "tdengine"); err != nil {
		t.Fatalf("init: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	content, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !strings.Contains(string(content), "-- +goose NO TRANSACTION") {
		t.Fatalf("expected tdengine init template to include NO TRANSACTION annotation")
	}
}

func TestRunCreateWithEnvTDengine(t *testing.T) {
	dir := t.TempDir()
	if err := runCreateWithEnv(context.Background(), dir, "tdengine", []string{"add_users", "sql"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	content, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if !strings.Contains(string(content), "-- +goose NO TRANSACTION") {
		t.Fatalf("expected tdengine create template to include NO TRANSACTION annotation")
	}
}
