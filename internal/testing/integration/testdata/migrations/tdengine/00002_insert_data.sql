-- +goose NO TRANSACTION
-- +goose Up
INSERT INTO goose_tdengine_test VALUES (NOW, 'goose');

-- +goose Down
DELETE FROM goose_tdengine_test WHERE ts <= NOW;
