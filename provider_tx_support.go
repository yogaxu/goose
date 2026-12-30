package goose

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (p *Provider) supportsTx() bool {
	return p.store.SupportsTx()
}

// migrationUseTx reports whether the migration should run inside a transaction. Dialects that do
// not support transactions always run SQL migrations without one. Go migrations that explicitly
// require a transaction cannot be adapted and return an error.
func (p *Provider) migrationUseTx(m *Migration, direction bool) (bool, error) {
	if p.supportsTx() {
		return useTx(m, direction)
	}
	switch m.Type {
	case TypeGo:
		if m.goUp.Mode == 0 || m.goDown.Mode == 0 {
			return false, errors.New("go migrations must have a mode set")
		}
		var fn func(context.Context, *sql.Tx) error
		if direction {
			fn = m.goUp.RunTx
		} else {
			fn = m.goDown.RunTx
		}
		if fn != nil {
			return false, fmt.Errorf("go migration %s requires a transaction, which is not supported by this dialect", m.ref())
		}
		return false, nil
	case TypeSQL:
		if !m.sql.Parsed {
			return false, errors.New("sql migrations must be parsed")
		}
		return false, nil
	}
	return false, fmt.Errorf("use tx: invalid migration type: %q", m.Type)
}
