-- +goose Up
-- The page sends the same key when it repeats a save that got no answer, so that one
-- campaign never becomes two drafts. A save without a key is always a new draft.
ALTER TABLE campaigns ADD COLUMN save_key TEXT CONSTRAINT campaigns_save_key_unique UNIQUE;

-- +goose Down
ALTER TABLE campaigns DROP COLUMN save_key;
