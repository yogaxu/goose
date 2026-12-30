package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pressly/goose/v3"
)

func gooseInitForDriver(dir, driver string) error {
	if driver != "tdengine" {
		return gooseInit(dir)
	}
	if err := goose.SetDialect(driver); err != nil {
		return err
	}
	if dir == "" || dir == DefaultMigrationDir {
		dir = "migrations"
	}
	_, err := os.Stat(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err == nil, errors.Is(err, fs.ErrExist):
		return fmt.Errorf("directory already exists: %s", dir)
	default:
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return goose.CreateWithTemplate(nil, dir, nil, "initial", "sql")
}

func runCreateWithEnv(ctx context.Context, dir, driver string, args []string) error {
	if driver != "" {
		if err := goose.SetDialect(driver); err != nil {
			return err
		}
	}
	return goose.RunContext(ctx, "create", nil, dir, args...)
}
