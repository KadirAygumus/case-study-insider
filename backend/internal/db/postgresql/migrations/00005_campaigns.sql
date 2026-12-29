-- +goose Up
CREATE TABLE campaigns (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Goes up with every edit, so that nobody overwrites or approves a campaign that
    -- they haven't seen.
    version       BIGINT NOT NULL DEFAULT 1,
    rule          JSONB NOT NULL,
    channels      TEXT NOT NULL CHECK (channels IN ('both', 'sms_only', 'email_only', 'sms_first', 'email_first')),
    -- With {{first_name}} still in them. Texts of an unused channel are empty.
    sms           TEXT NOT NULL,
    email_subject TEXT NOT NULL,
    email_body    TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- A campaign without it is a draft.
    approved_at   TIMESTAMPTZ
);

-- +goose Down
DROP TABLE campaigns;
