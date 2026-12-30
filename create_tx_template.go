package goose

import "text/template"

var sqlNoTxMigrationTemplate = template.Must(template.New("goose.sql-migration-no-tx").Parse(`-- +goose NO TRANSACTION

-- +goose Up
SELECT 'up SQL query';

-- +goose Down
SELECT 'down SQL query';
`))

func sqlMigrationTemplateForStore() *template.Template {
	if legacyStoreSupportsTx(store) {
		return sqlMigrationTemplate
	}
	return sqlNoTxMigrationTemplate
}
