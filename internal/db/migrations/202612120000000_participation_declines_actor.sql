-- +goose Up
-- +goose StatementBegin
ALTER TABLE participation_declines ADD COLUMN decliner_platform TEXT NOT NULL DEFAULT '';
ALTER TABLE participation_declines ADD COLUMN decliner_platform_id TEXT NOT NULL DEFAULT '';
ALTER TABLE participation_declines ADD COLUMN decliner_nickname TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE participation_declines DROP COLUMN decliner_nickname;
ALTER TABLE participation_declines DROP COLUMN decliner_platform_id;
ALTER TABLE participation_declines DROP COLUMN decliner_platform;
-- +goose StatementEnd
