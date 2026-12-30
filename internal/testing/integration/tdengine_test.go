package integration

import (
	"context"
	"testing"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/database"
	"github.com/pressly/goose/v3/internal/testing/testdb"
	"github.com/stretchr/testify/require"
)

func TestTDengine(t *testing.T) {
	t.Parallel()

	db, cleanup, err := testdb.NewTDengine()
	require.NoError(t, err)
	t.Cleanup(cleanup)
	require.NoError(t, db.Ping())

	ctx := context.Background()
	store, err := database.NewStore(database.DialectTDengine, goose.DefaultTablename)
	require.NoError(t, err)
	extender, ok := store.(database.StoreExtender)
	require.True(t, ok)
	exists, err := extender.TableExists(ctx, db)
	require.NoError(t, err)
	require.False(t, exists)

	testDatabase(t, database.DialectTDengine, db, "testdata/migrations/tdengine")

	exists, err = extender.TableExists(ctx, db)
	require.NoError(t, err)
	require.True(t, exists)

	const timestampVersion int64 = 20260414132807
	require.NoError(t, store.Insert(ctx, db, database.InsertRequest{Version: timestampVersion}))
	migration, err := store.GetMigration(ctx, db, timestampVersion)
	require.NoError(t, err)
	require.True(t, migration.IsApplied)
	require.False(t, migration.Timestamp.IsZero())
	latest, err := store.GetLatestVersion(ctx, db)
	require.NoError(t, err)
	require.Equal(t, timestampVersion, latest)
	require.NoError(t, store.Delete(ctx, db, timestampVersion))
	latest, err = store.GetLatestVersion(ctx, db)
	require.NoError(t, err)
	require.Equal(t, int64(2), latest)
}
