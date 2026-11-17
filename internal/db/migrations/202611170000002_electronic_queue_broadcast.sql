-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue ADD COLUMN broadcast INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue DROP COLUMN broadcast;
-- +goose StatementEnd
