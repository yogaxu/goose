# TDengine Dialect

## Usage

Goose supports TDengine through the WebSocket driver `taosWS` from
`github.com/taosdata/driver-go/v3` (tested with TDengine 3.3.8.4 and
`driver-go v3.7.6`).

```shell
goose tdengine "root:taosdata@ws(localhost:6041)/mydb" status
goose tdengine "root:taosdata@ws(localhost:6041)/mydb" up
goose tdengine "root:taosdata@ws(localhost:6041)/mydb" create add_users sql
```

Or with environment variables:

```shell
export GOOSE_DRIVER=tdengine
export GOOSE_DBSTRING="root:taosdata@ws(localhost:6041)/mydb"
goose status
goose create add_users sql
```

To exclude the TDengine driver from a custom binary, build with the `no_tdengine`
build tag.

## Transactions

TDengine does not support transactions. Goose detects this through the dialect's
optional transaction capability and runs SQL migrations without a transaction.
Newly generated SQL migrations include the `-- +goose NO TRANSACTION` annotation:

```sql
-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE IF NOT EXISTS example (ts TIMESTAMP, name NCHAR(64));

-- +goose Down
DROP TABLE IF EXISTS example;
```

Go migrations on TDengine must use the no-transaction form, such as
`goose.AddMigrationNoTxContext` or `goose.NewGoMigration` with `GoFunc.RunDB`.
Go migrations that require `*sql.Tx` return an error on TDengine.

## Version Table

Goose stores migration history in a TDengine normal table whose first column is
the required `TIMESTAMP` primary key:

```sql
CREATE TABLE IF NOT EXISTS goose_db_version (
    version_id TIMESTAMP,
    is_applied BOOL,
    tstamp TIMESTAMP
)
```

Because TDengine only supports deleting rows by filtering on the first
timestamp column, goose deletes version records by filtering on `version_id`
and does not use an auto-increment identifier.

TDengine also rejects timestamps older than the database `KEEP` retention
window, including Unix epoch zero used by version 0 and sequential migrations.
To keep `version_id` as a `TIMESTAMP`, goose stores versions with a fixed
offset of `4102444800000` milliseconds (2100-01-01T00:00:00Z) and subtracts it
when reading versions. The Goose API continues to use normal migration
version numbers.

For `goose validate` and status operations, table existence is checked through
`information_schema.ins_tables`.

## Limitations

- TDengine cannot atomically apply a migration together with updating the goose
  version table. If a migration fails or the connection drops after a DDL
  statement succeeds but before the version row is recorded, the migration may
  be retried. Prefer idempotent DDL such as `CREATE TABLE IF NOT EXISTS` or use a
  carefully designed no-transaction Go migration.
- Transactional Go migrations (`RunTx` / `AddMigrationContext`) are not
  supported.
- Migration versions are stored in a `TIMESTAMP` column. Version encoding
  assumes the default millisecond timestamp precision (`PRECISION 'ms'`);
  verify the timestamp precision and value range for your TDengine deployment
  before using custom version numbering.
