package database_test

import (
	"testing"

	"github.com/pressly/goose/v3/database"
	"github.com/stretchr/testify/require"
)

func TestTDengineStoreCapabilities(t *testing.T) {
	store, err := database.NewStore(database.DialectTDengine, "goose_db_version")
	require.NoError(t, err)
	supporter, ok := store.(database.TxSupporter)
	require.True(t, ok)
	require.False(t, supporter.SupportsTx())
	_, ok = store.(database.StoreExtender)
	require.True(t, ok)

	defaultStore, err := database.NewStore(database.DialectSQLite3, "goose_db_version")
	require.NoError(t, err)
	supporter, ok = defaultStore.(database.TxSupporter)
	require.True(t, ok)
	require.True(t, supporter.SupportsTx())
}
