-- +goose Up
-- What the mock provider has sent. Only the mock provider uses this table, because
-- with a real provider it would be another company's database.
CREATE TABLE provider_messages (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- A repeated key is never sent again, even after the provider restarts.
    idempotency_key TEXT NOT NULL UNIQUE,
    channel         TEXT NOT NULL,
    recipient       TEXT NOT NULL,
    subject         TEXT NOT NULL,
    body            TEXT NOT NULL,
    accepted_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE provider_messages;
