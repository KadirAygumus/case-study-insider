-- +goose Up
ALTER TABLE messages ADD CONSTRAINT messages_campaign_id_fkey FOREIGN KEY (campaign_id) REFERENCES campaigns (id);

-- +goose Down
ALTER TABLE messages DROP CONSTRAINT messages_campaign_id_fkey;
