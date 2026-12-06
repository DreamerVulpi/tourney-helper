-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS monitoring (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_started_at DATETIME NOT NULL,
    session_stopped_at DATETIME NOT NULL,
    channel_ref TEXT NOT NULL DEFAULT '',
    channel_label TEXT NOT NULL DEFAULT '',
    platform TEXT NOT NULL DEFAULT '',
    slot INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    last_error TEXT NOT NULL DEFAULT '',
    limit_per_minute INTEGER NOT NULL DEFAULT 0,
    limit_per_second INTEGER NOT NULL DEFAULT 0,
    sent INTEGER NOT NULL DEFAULT 0,
    total INTEGER NOT NULL DEFAULT 0,
    success_rate REAL NOT NULL DEFAULT 0,
    average_time_ms INTEGER NOT NULL DEFAULT 0,
    eta_ms INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS monitoring;
-- +goose StatementEnd
