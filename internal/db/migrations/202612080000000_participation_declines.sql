-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS participation_declines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    participant_id INTEGER NOT NULL,
    participant_nickname TEXT NOT NULL DEFAULT '',
    tournament_platform TEXT NOT NULL,
    tournament_slug TEXT NOT NULL,
    set_id INTEGER NOT NULL,
    side INTEGER NOT NULL,
    delivery_method TEXT NOT NULL,
    delivery_ref TEXT NOT NULL DEFAULT '',
    set_state INTEGER,
    received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(participant_id, tournament_platform, tournament_slug),
    FOREIGN KEY (participant_id) REFERENCES participants(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_participation_declines_tournament
    ON participation_declines(tournament_platform, tournament_slug);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS participation_declines;
-- +goose StatementEnd
