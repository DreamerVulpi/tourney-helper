-- +goose Up
-- +goose StatementBegin
ALTER TABLE sent_sets RENAME COLUMN messenger_platform TO delivery_method;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sent_sets RENAME COLUMN delivery_method TO messenger_platform;
-- +goose StatementEnd
