-- +goose Up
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
ALTER TABLE electronic_queue_lobby_current ADD COLUMN bouts TEXT NOT NULL DEFAULT '[]';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current ADD COLUMN bout_wins1 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current ADD COLUMN bout_wins2 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current ADD COLUMN current_bout INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches ADD COLUMN bouts TEXT NOT NULL DEFAULT '[]';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches ADD COLUMN bout_wins1 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches ADD COLUMN bout_wins2 INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current DROP COLUMN current_bout;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current DROP COLUMN bout_wins2;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current DROP COLUMN bout_wins1;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_current DROP COLUMN bouts;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches DROP COLUMN bout_wins2;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches DROP COLUMN bout_wins1;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_matches DROP COLUMN bouts;
-- +goose StatementEnd
