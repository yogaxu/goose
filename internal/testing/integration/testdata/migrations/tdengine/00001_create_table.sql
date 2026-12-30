-- +goose NO TRANSACTION
-- +goose Up
CREATE TABLE IF NOT EXISTS goose_tdengine_test (
    ts TIMESTAMP,
    name NCHAR(64)
);

-- +goose Down
DROP TABLE IF EXISTS goose_tdengine_test;
