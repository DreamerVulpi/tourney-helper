-- +goose Up
-- +goose StatementBegin
ALTER TABLE teams ADD COLUMN tag TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE teams DROP COLUMN tag;
-- +goose StatementEnd
