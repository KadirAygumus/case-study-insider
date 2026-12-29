-- +goose Up
-- What all workers need to know about a channel, so that they share its speed limit
-- and its pauses.
CREATE TABLE channels (
    name          TEXT PRIMARY KEY CHECK (name IN ('sms', 'email')),
    -- When the next message may be sent.
    next_send_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- The provider asked us to wait until then, with a 429.
    paused_until  TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Only set while the provider can't be reached: when to try one message again.
    next_probe_at TIMESTAMPTZ
);
INSERT INTO channels (name) VALUES ('sms'), ('email');

-- +goose Down
DROP TABLE channels;
