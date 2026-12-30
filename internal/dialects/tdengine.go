package dialects

import (
	"fmt"
	"strings"

	"github.com/pressly/goose/v3/database/dialect"
)

const (
	// tdengineVersionOffset maps goose versions away from the Unix epoch. TDengine rejects
	// timestamps older than the database retention window (KEEP). The offset corresponds to
	// 2100-01-01T00:00:00Z in milliseconds, keeping version 0 and sequential versions valid
	// while remaining below TDengine's maximum supported timestamp for timestamp-based versions.
	tdengineVersionOffset int64 = 4102444800000
)

// NewTDengine returns a [dialect.Querier] for TDengine dialect.
func NewTDengine() dialect.Querier {
	return &tdengine{}
}

type tdengine struct{}

var (
	_ dialect.Querier     = (*tdengine)(nil)
	_ dialect.TxSupporter = (*tdengine)(nil)
)

func (t *tdengine) SupportsTx() bool {
	return false
}

func (t *tdengine) CreateTable(tableName string) string {
	q := `CREATE TABLE IF NOT EXISTS %s (
		version_id TIMESTAMP,
		is_applied BOOL,
		tstamp TIMESTAMP
	)`
	return fmt.Sprintf(q, tableName)
}

func (t *tdengine) InsertVersion(tableName string) string {
	q := `INSERT INTO %s SELECT CAST(? AS BIGINT) + %d, ?, now()`
	return fmt.Sprintf(q, tableName, tdengineVersionOffset)
}

func (t *tdengine) DeleteVersion(tableName string) string {
	q := `DELETE FROM %s WHERE version_id = ? + %d`
	return fmt.Sprintf(q, tableName, tdengineVersionOffset)
}

func (t *tdengine) GetMigrationByVersion(tableName string) string {
	q := `SELECT tstamp, is_applied FROM %s WHERE version_id = ? + %d ORDER BY tstamp DESC LIMIT 1`
	return fmt.Sprintf(q, tableName, tdengineVersionOffset)
}

func (t *tdengine) ListMigrations(tableName string) string {
	q := `SELECT CAST(CAST(version_id AS BIGINT) - %d AS BIGINT), is_applied FROM %s ORDER BY version_id DESC`
	return fmt.Sprintf(q, tdengineVersionOffset, tableName)
}

func (t *tdengine) GetLatestVersion(tableName string) string {
	q := `SELECT CAST(MAX(CAST(version_id AS BIGINT)) - %d AS BIGINT) FROM %s`
	return fmt.Sprintf(q, tdengineVersionOffset, tableName)
}

func (t *tdengine) TableExists(tableName string) string {
	databaseName := "DATABASE()"
	if schema, name, ok := strings.Cut(tableName, "."); ok && schema != "" {
		databaseName = "'" + escapeTDengineString(schema) + "'"
		tableName = name
	}
	q := `SELECT COUNT(*) > 0 FROM information_schema.ins_tables WHERE db_name = %s AND table_name = '%s'`
	return fmt.Sprintf(q, databaseName, escapeTDengineString(tableName))
}

func escapeTDengineString(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}
