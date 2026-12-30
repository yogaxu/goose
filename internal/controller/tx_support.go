package controller

import "github.com/pressly/goose/v3/database"

// SupportsTx reports whether the underlying store supports transaction operations. Stores that do
// not implement [database.TxSupporter] are assumed to support transactions.
func (c *StoreController) SupportsTx() bool {
	if t, ok := c.Store.(database.TxSupporter); ok {
		return t.SupportsTx()
	}
	return true
}
