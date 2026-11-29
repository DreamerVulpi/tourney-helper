-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue ADD COLUMN trial_flags TEXT NOT NULL DEFAULT '[false,false,false,false,false]';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue DROP COLUMN trial_flags;
-- +goose StatementEnd
