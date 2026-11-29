-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue_duels ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE electronic_queue_duels
SET position = (
    SELECT COUNT(*)
    FROM electronic_queue_duels AS q2
    WHERE q2.id <= electronic_queue_duels.id
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue_duels DROP COLUMN position;
-- +goose StatementEnd
