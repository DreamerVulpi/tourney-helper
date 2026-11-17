-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_lobby_players (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    tag TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL DEFAULT '',
    points INTEGER NOT NULL DEFAULT 0,
    win_streak INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'waiting',
    position INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_electronic_queue_lobby_players_position
    ON electronic_queue_lobby_players (position, id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_lobby_matches (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    format TEXT NOT NULL DEFAULT '',
    player1_tag TEXT NOT NULL DEFAULT '',
    player1_name TEXT NOT NULL DEFAULT '',
    player2_tag TEXT NOT NULL DEFAULT '',
    player2_name TEXT NOT NULL DEFAULT '',
    rounds1 TEXT NOT NULL DEFAULT '[0,0,0,0,0]',
    rounds2 TEXT NOT NULL DEFAULT '[0,0,0,0,0]',
    result1 INTEGER NOT NULL DEFAULT 0,
    result2 INTEGER NOT NULL DEFAULT 0,
    winner_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_lobby_current (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    format TEXT NOT NULL DEFAULT 'FT2',
    player1_id INTEGER,
    player2_id INTEGER,
    rounds1 TEXT NOT NULL DEFAULT '[0,0,0,0,0]',
    rounds2 TEXT NOT NULL DEFAULT '[0,0,0,0,0]',
    result1 TEXT NOT NULL DEFAULT '0',
    result2 TEXT NOT NULL DEFAULT '0',
    status TEXT NOT NULL DEFAULT 'waiting',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose StatementBegin
INSERT OR IGNORE INTO electronic_queue_lobby_current (id, format, rounds1, rounds2, result1, result2, status)
VALUES (1, 'FT2', '[0,0,0,0,0]', '[0,0,0,0,0]', '0', '0', 'waiting');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_lobby_current;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_lobby_matches;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_lobby_players;
-- +goose StatementEnd
