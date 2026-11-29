-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue ADD COLUMN completed_at DATETIME;
UPDATE electronic_queue SET completed_at = updated_at WHERE status = 'done' AND completed_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue DROP COLUMN completed_at;
-- +goose StatementEnd
