-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS debug_participation_declines (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    participant_nickname TEXT NOT NULL DEFAULT '',
    tournament_platform TEXT NOT NULL,
    tournament_slug TEXT NOT NULL,
    set_id INTEGER NOT NULL,
    side INTEGER NOT NULL,
    delivery_method TEXT NOT NULL,
    delivery_ref TEXT NOT NULL DEFAULT '',
    set_state INTEGER,
    decliner_platform TEXT NOT NULL DEFAULT '',
    decliner_platform_id TEXT NOT NULL DEFAULT '',
    decliner_nickname TEXT NOT NULL DEFAULT '',
    received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (
        participant_nickname,
        tournament_platform,
        tournament_slug,
        set_id,
        side,
        delivery_ref
    )
);

CREATE INDEX IF NOT EXISTS idx_debug_participation_declines_tournament
    ON debug_participation_declines(tournament_platform, tournament_slug);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS debug_participation_declines;
-- +goose StatementEnd
