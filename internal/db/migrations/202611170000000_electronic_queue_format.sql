-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue ADD COLUMN format TEXT NOT NULL DEFAULT 'FT2';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue DROP COLUMN format;
-- +goose StatementEnd
