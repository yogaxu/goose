package database

import "github.com/pressly/goose/v3/database/dialect"

// TxSupporter is an optional interface that a [Store] may implement to declare whether the
// database supports transaction operations.
//
// Stores that do not implement this interface are assumed to support transactions.
type TxSupporter interface {
	SupportsTx() bool
}

func (s *store) SupportsTx() bool {
	return s.querier.SupportsTx()
}

func (c *queryController) SupportsTx() bool {
	if t, ok := c.Querier.(dialect.TxSupporter); ok {
		return t.SupportsTx()
	}
	return true
}
