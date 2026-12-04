-- +goose Up
-- +goose StatementBegin
ALTER TABLE participant_accounts RENAME COLUMN dm_channel_id TO contact_data;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE participant_accounts RENAME COLUMN contact_data TO dm_channel_id;
-- +goose StatementEnd
