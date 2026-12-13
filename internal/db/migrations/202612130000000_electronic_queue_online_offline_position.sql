-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue_online ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_offline ADD COLUMN position INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
WITH ordered AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            ORDER BY
                CASE status
                    WHEN 'late' THEN 0
                    WHEN 'in_progress' THEN 1
                    WHEN 'waiting' THEN 2
                    WHEN 'done' THEN 3
                    ELSE 4
                END,
                created_at DESC,
                id DESC
        ) AS pos
    FROM electronic_queue_online
)
UPDATE electronic_queue_online
SET position = (
    SELECT pos FROM ordered WHERE ordered.id = electronic_queue_online.id
);
-- +goose StatementEnd

-- +goose StatementBegin
WITH ordered AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            ORDER BY
                CASE status
                    WHEN 'late' THEN 0
                    WHEN 'in_progress' THEN 1
                    WHEN 'waiting' THEN 2
                    WHEN 'done' THEN 3
                    ELSE 4
                END,
                created_at DESC,
                id DESC
        ) AS pos
    FROM electronic_queue_offline
)
UPDATE electronic_queue_offline
SET position = (
    SELECT pos FROM ordered WHERE ordered.id = electronic_queue_offline.id
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue_online DROP COLUMN position;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_offline DROP COLUMN position;
-- +goose StatementEnd
