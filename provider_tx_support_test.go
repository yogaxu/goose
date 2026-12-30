package goose

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/internal/controller"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

type noTxStore struct{ database.Store }

func (noTxStore) SupportsTx() bool { return false }

type txStore struct{ database.Store }

func (txStore) SupportsTx() bool { return true }

func TestProviderMigrationUseTx(t *testing.T) {
	noTxProvider := &Provider{store: controller.NewStoreController(noTxStore{})}

	sqlMigration := &Migration{Type: TypeSQL}
	sqlMigration.sql.Parsed = true
	sqlMigration.sql.UseTx = true
	useTx, err := noTxProvider.migrationUseTx(sqlMigration, true)
	require.NoError(t, err)
	require.False(t, useTx)

	emptyGoMigration := NewGoMigration(1, nil, nil)
	useTx, err = noTxProvider.migrationUseTx(emptyGoMigration, true)
	require.NoError(t, err)
	require.False(t, useTx)

	txGoMigration := NewGoMigration(2, &GoFunc{
		RunTx: func(context.Context, *sql.Tx) error { return nil },
	}, nil)
	_, err = noTxProvider.migrationUseTx(txGoMigration, true)
	require.ErrorContains(t, err, "requires a transaction")

	txProvider := &Provider{store: controller.NewStoreController(txStore{})}
	useTx, err = txProvider.migrationUseTx(sqlMigration, true)
	require.NoError(t, err)
	require.True(t, useTx)
}

func TestProviderNoTxDialect(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	baseStore, err := database.NewStore(database.DialectSQLite3, DefaultTablename)
	require.NoError(t, err)
	fsys := fstest.MapFS{
		"00001_users.sql": &fstest.MapFile{
			Data: []byte("-- +goose Up\nCREATE TABLE users (id INTEGER PRIMARY KEY);\n\n-- +goose Down\nDROP TABLE users;\n"),
		},
	}
	p, err := NewProvider(DialectCustom, db, fsys, WithStore(noTxStore{baseStore}))
	require.NoError(t, err)

	results, err := p.Up(context.Background())
	require.NoError(t, err)
	require.Len(t, results, 1)

	result, err := p.Down(context.Background())
	require.NoError(t, err)
	require.NotNil(t, result)
}
