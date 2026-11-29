-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_id TEXT NOT NULL DEFAULT '',
    match_id TEXT NOT NULL DEFAULT '',
    start_at TEXT NOT NULL DEFAULT '',
    participants TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT '',
    results TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue;
-- +goose StatementEnd
