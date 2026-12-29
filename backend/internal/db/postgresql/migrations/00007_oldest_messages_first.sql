-- Workers now take the message that was queued first, so the index needs that order.
-- With only the id, PostgreSQL may use the primary key instead and read every
-- finished message.

-- +goose Up
DROP INDEX messages_due_idx;
CREATE INDEX messages_unfinished_idx ON messages (channel, created_at, id) WHERE status IN ('queued', 'sending');

-- +goose Down
DROP INDEX messages_unfinished_idx;
CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at, id) WHERE status IN ('queued', 'sending');
