-- +goose Up
-- One message to one person on one channel. This is also the queue: workers take
-- the rows that are due. Phone numbers, email addresses and consent stay in users
-- and are read just before sending.
CREATE TABLE messages (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    campaign_id     BIGINT NOT NULL,
    user_id         BIGINT NOT NULL REFERENCES users (id),
    channel         TEXT NOT NULL CHECK (channel IN ('sms', 'email')),
    -- The final text, so every attempt sends exactly the same message.
    subject         TEXT NOT NULL,
    body            TEXT NOT NULL,
    status          TEXT NOT NULL CHECK (status IN ('queued', 'sending', 'sent', 'failed', 'skipped')),
    -- Why it failed, was skipped or has to be tried again.
    reason          TEXT NOT NULL DEFAULT '',
    attempts        INT NOT NULL DEFAULT 0,
    -- While a worker is sending, this is when another worker may take over.
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- A new random value each time a worker takes the message. A worker that was
    -- replaced has an old value, so it can't save its result.
    claim           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Approving a campaign twice can't queue the same message twice.
    CONSTRAINT messages_once_per_person UNIQUE (campaign_id, user_id, channel),
    CONSTRAINT messages_claimed_while_sending CHECK ((status = 'sending') = (claim IS NOT NULL)),
    CONSTRAINT messages_reason_given CHECK (status NOT IN ('failed', 'skipped') OR reason <> '')
);

-- For taking the next messages. Finished ones aren't in it, so it stays small.
CREATE INDEX messages_due_idx ON messages (channel, next_attempt_at, id) WHERE status IN ('queued', 'sending');

-- +goose Down
DROP TABLE messages;
