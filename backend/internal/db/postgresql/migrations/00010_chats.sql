-- +goose Up
-- What the marketer and the AI said. A chat is saved with its first message, when
-- there is no campaign yet.
CREATE TABLE chats (
    -- The page chooses it, so that saving again can't make a second chat.
    id          TEXT PRIMARY KEY CHECK (id ~ '^[0-9a-f]{32}$'),
    campaign_id BIGINT REFERENCES campaigns (id),
    messages    JSONB NOT NULL CHECK (jsonb_array_length(messages) > 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX chats_campaign_idx ON chats (campaign_id, updated_at DESC);

-- +goose Down
DROP TABLE chats;
