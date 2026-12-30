package goose

import (
	"context"
	"database/sql"
	"testing"
)

func TestLegacyTxSupport(t *testing.T) {
	t.Cleanup(func() {
		_ = SetDialect("postgres")
	})
	if err := SetDialect("tdengine"); err != nil {
		t.Fatalf("set dialect: %v", err)
	}
	if legacyStoreSupportsTx(store) {
		t.Fatal("expected tdengine legacy store not to support transactions")
	}
	if legacySQLUseTx(true) {
		t.Fatal("expected tdengine SQL migrations to run without transactions")
	}
	err := runGoMigrationNoTxDialect(
		context.Background(),
		nil,
		func(context.Context, *sql.Tx) error { return nil },
		1,
		true,
		true,
	)
	if err == nil {
		t.Fatal("expected error for Go migration requiring a transaction")
	}

	if err := SetDialect("postgres"); err != nil {
		t.Fatalf("set dialect: %v", err)
	}
	if !legacyStoreSupportsTx(store) {
		t.Fatal("expected postgres legacy store to support transactions")
	}
	if !legacySQLUseTx(true) {
		t.Fatal("expected postgres SQL migrations to use transactions")
	}
}
