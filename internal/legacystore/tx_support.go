package legacystore

import (
	"context"
	"database/sql"
)

// TxSupporter is an optional interface that a Store may implement to declare whether the database
// supports transaction operations.
type TxSupporter interface {
	SupportsTx() bool
}

// SupportsTx reports whether the underlying querier supports transactions. Queriers that do not
// implement this optional method are assumed to support transactions.
func (s *store) SupportsTx() bool {
	if t, ok := s.querier.(interface{ SupportsTx() bool }); ok {
		return t.SupportsTx()
	}
	return true
}

// CreateVersionTableNoTx creates the version table without a transaction.
func (s *store) CreateVersionTableNoTx(ctx context.Context, db *sql.DB, tableName string) error {
	q := s.querier.CreateTable(tableName)
	_, err := db.ExecContext(ctx, q)
	return err
}
