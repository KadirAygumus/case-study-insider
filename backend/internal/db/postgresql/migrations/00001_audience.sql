-- +goose Up
CREATE TABLE users (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name   TEXT NOT NULL,
    last_name    TEXT NOT NULL,
    -- Both are stored in one format, so that UNIQUE catches every duplicate. Two
    -- users with the same email or phone would mean one person is messaged twice.
    email        TEXT NOT NULL UNIQUE CHECK (email = lower(email)),
    phone        TEXT NOT NULL UNIQUE CHECK (phone ~ '^\+[1-9][0-9]{7,14}$'),
    city         TEXT NOT NULL,
    sms_opt_in   BOOLEAN NOT NULL DEFAULT false,
    email_opt_in BOOLEAN NOT NULL DEFAULT false
);

CREATE TABLE user_events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT NOT NULL REFERENCES users (id),
    type        TEXT NOT NULL CHECK (type IN ('cart_add', 'purchase')),
    occurred_at TIMESTAMPTZ NOT NULL
);

-- For "did or didn't do X in the last N days".
CREATE INDEX user_events_user_type_time_idx ON user_events (user_id, type, occurred_at);

-- +goose Down
DROP TABLE user_events;
DROP TABLE users;
