-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_online (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    match_id TEXT NOT NULL DEFAULT '',
    format TEXT NOT NULL DEFAULT 'FT2',
    participants TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT '',
    results TEXT NOT NULL DEFAULT '[]',
    broadcast INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_offline (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_id TEXT NOT NULL DEFAULT '',
    match_id TEXT NOT NULL DEFAULT '',
    start_at TEXT NOT NULL DEFAULT '',
    format TEXT NOT NULL DEFAULT 'FT2',
    participants TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT '',
    results TEXT NOT NULL DEFAULT '[]',
    broadcast INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_duels (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    format TEXT NOT NULL DEFAULT 'FT2',
    participants TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT '',
    results TEXT NOT NULL DEFAULT '[]',
    broadcast INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS electronic_queue_trial (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    format TEXT NOT NULL DEFAULT 'FT2',
    participants TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT '',
    trial_flags TEXT NOT NULL DEFAULT '[0,0,0,0,0]',
    broadcast INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    completed_at DATETIME
);
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO electronic_queue_trial (format, participants, status, trial_flags, broadcast, created_at, updated_at, completed_at)
SELECT format, participants, status, trial_flags, broadcast, created_at, updated_at, completed_at
FROM electronic_queue
WHERE trial_flags LIKE '%true%'
   OR trial_flags LIKE '%1%'
   OR trial_flags LIKE '%-1%';
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO electronic_queue_offline (table_id, match_id, start_at, format, participants, status, results, broadcast, created_at, updated_at, completed_at)
SELECT table_id, match_id, start_at, format, participants, status, results, broadcast, created_at, updated_at, completed_at
FROM electronic_queue
WHERE NOT (trial_flags LIKE '%true%' OR trial_flags LIKE '%1%' OR trial_flags LIKE '%-1%')
  AND (TRIM(table_id) <> '' OR TRIM(start_at) <> '');
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO electronic_queue_duels (format, participants, status, results, broadcast, created_at, updated_at, completed_at)
SELECT format, participants, status, results, broadcast, created_at, updated_at, completed_at
FROM electronic_queue
WHERE NOT (trial_flags LIKE '%true%' OR trial_flags LIKE '%1%' OR trial_flags LIKE '%-1%')
  AND TRIM(table_id) = ''
  AND TRIM(start_at) = ''
  AND TRIM(match_id) = '';
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO electronic_queue_online (match_id, format, participants, status, results, broadcast, created_at, updated_at, completed_at)
SELECT match_id, format, participants, status, results, broadcast, created_at, updated_at, completed_at
FROM electronic_queue
WHERE NOT (trial_flags LIKE '%true%' OR trial_flags LIKE '%1%' OR trial_flags LIKE '%-1%')
  AND TRIM(table_id) = ''
  AND TRIM(start_at) = ''
  AND TRIM(match_id) <> '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_trial;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_duels;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_offline;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS electronic_queue_online;
-- +goose StatementEnd
