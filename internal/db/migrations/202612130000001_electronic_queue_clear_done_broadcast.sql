-- +goose Up
-- +goose StatementBegin
UPDATE electronic_queue_online SET broadcast = 0 WHERE status = 'done';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE electronic_queue_offline SET broadcast = 0 WHERE status = 'done';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE electronic_queue_duels SET broadcast = 0 WHERE status = 'done';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE electronic_queue_trial SET broadcast = 0 WHERE status = 'done';
-- +goose StatementEnd

-- +goose Down
-- Data cleanup is irreversible; no-op.
