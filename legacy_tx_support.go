package goose

import (
	"context"
	"database/sql"
	"errors"

	"github.com/pressly/goose/v3/internal/legacystore"
)

func legacyStoreSupportsTx(s legacystore.Store) bool {
	if supporter, ok := s.(legacystore.TxSupporter); ok {
		return supporter.SupportsTx()
	}
	return true
}

func legacySQLUseTx(useTx bool) bool {
	return useTx && legacyStoreSupportsTx(store)
}

type legacyNoTxStore interface {
	CreateVersionTableNoTx(ctx context.Context, db *sql.DB, tableName string) error
}

func createVersionTableNoTx(ctx context.Context, db *sql.DB) error {
	noTx, ok := store.(legacyNoTxStore)
	if !ok {
		return errors.New("dialect does not support creating the version table without a transaction")
	}
	if err := noTx.CreateVersionTableNoTx(ctx, db, TableName()); err != nil {
		return err
	}
	return store.InsertVersionNoTx(ctx, db, TableName(), 0)
}

func runGoMigrationNoTxDialect(
	ctx context.Context,
	db *sql.DB,
	fn GoMigrationContext,
	version int64,
	direction bool,
	recordVersion bool,
) error {
	if fn != nil {
		return errors.New("go migrations requiring a transaction are not supported by this dialect")
	}
	if recordVersion {
		return insertOrDeleteVersionNoTx(ctx, db, version, direction)
	}
	return nil
}
