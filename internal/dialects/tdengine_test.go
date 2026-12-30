package dialects

import (
	"testing"

	"github.com/pressly/goose/v3/database/dialect"
	"github.com/stretchr/testify/require"
)

func TestTDengineDialect(t *testing.T) {
	q := NewTDengine()
	supporter, ok := q.(dialect.TxSupporter)
	require.True(t, ok)
	require.False(t, supporter.SupportsTx())

	require.Contains(t, q.CreateTable("goose_db_version"), "CREATE TABLE IF NOT EXISTS goose_db_version")
	require.Contains(t, q.CreateTable("goose_db_version"), "version_id TIMESTAMP")
	require.Equal(t, "INSERT INTO goose_db_version SELECT CAST(? AS BIGINT) + 4102444800000, ?, now()", q.InsertVersion("goose_db_version"))
	require.Equal(t, "DELETE FROM goose_db_version WHERE version_id = ? + 4102444800000", q.DeleteVersion("goose_db_version"))
	require.Equal(t, "SELECT tstamp, is_applied FROM goose_db_version WHERE version_id = ? + 4102444800000 ORDER BY tstamp DESC LIMIT 1", q.GetMigrationByVersion("goose_db_version"))
	require.Equal(t, "SELECT CAST(CAST(version_id AS BIGINT) - 4102444800000 AS BIGINT), is_applied FROM goose_db_version ORDER BY version_id DESC", q.ListMigrations("goose_db_version"))
	require.Equal(t, "SELECT CAST(MAX(CAST(version_id AS BIGINT)) - 4102444800000 AS BIGINT) FROM goose_db_version", q.GetLatestVersion("goose_db_version"))

	extender, ok := q.(interface{ TableExists(string) string })
	require.True(t, ok)
	require.Equal(t, "SELECT COUNT(*) > 0 FROM information_schema.ins_tables WHERE db_name = DATABASE() AND table_name = 'goose_db_version'", extender.TableExists("goose_db_version"))
	require.Equal(t, "SELECT COUNT(*) > 0 FROM information_schema.ins_tables WHERE db_name = 'testdb' AND table_name = 'goose_db_version'", extender.TableExists("testdb.goose_db_version"))
}
