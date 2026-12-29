-- +goose Up
-- True once an attempt ended without a clear answer from the provider. It stays true,
-- so a message that fails in the end can still be shown as "may have arrived".
ALTER TABLE messages ADD COLUMN unclear_attempt BOOLEAN NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE messages DROP COLUMN unclear_attempt;
