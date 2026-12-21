-- +goose Up
-- +goose StatementBegin
ALTER TABLE sent_sets RENAME TO sent_sets_old;

CREATE TABLE sent_sets (
    set_id INTEGER NOT NULL,
    tournament_platform TEXT NOT NULL,
    delivery_method TEXT NOT NULL,
    delivery_ref TEXT NOT NULL DEFAULT '',
    tournament_slug TEXT NOT NULL,
    state INTEGER NOT NULL,
    sent_at_p1 DATETIME,
    sent_at_p2 DATETIME,
    UNIQUE(set_id, tournament_platform, delivery_ref)
);

INSERT INTO sent_sets (
    set_id,
    tournament_platform,
    delivery_method,
    delivery_ref,
    tournament_slug,
    state,
    sent_at_p1,
    sent_at_p2
)
SELECT
    set_id,
    tournament_platform,
    delivery_method,
    LOWER(COALESCE(NULLIF(delivery_method, ''), 'unknown')),
    tournament_slug,
    state,
    sent_at_p1,
    sent_at_p2
FROM sent_sets_old;

DROP TABLE sent_sets_old;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sent_sets RENAME TO sent_sets_new;

CREATE TABLE sent_sets (
    set_id INTEGER NOT NULL,
    tournament_platform TEXT NOT NULL,
    delivery_method TEXT NOT NULL,
    tournament_slug TEXT NOT NULL,
    state INTEGER NOT NULL,
    sent_at_p1 DATETIME,
    sent_at_p2 DATETIME,
    UNIQUE(set_id, tournament_platform, delivery_method)
);

INSERT INTO sent_sets (
    set_id,
    tournament_platform,
    delivery_method,
    tournament_slug,
    state,
    sent_at_p1,
    sent_at_p2
)
SELECT
    set_id,
    tournament_platform,
    delivery_method,
    tournament_slug,
    state,
    MAX(sent_at_p1),
    MAX(sent_at_p2)
FROM sent_sets_new
GROUP BY set_id, tournament_platform, delivery_method;

DROP TABLE sent_sets_new;
-- +goose StatementEnd
