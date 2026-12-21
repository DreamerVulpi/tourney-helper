-- +goose Up
-- +goose StatementBegin
ALTER TABLE teams RENAME COLUMN temp TO temp_legacy;
ALTER TABLE teams ADD COLUMN temp INTEGER NOT NULL DEFAULT 0;
UPDATE teams SET temp = CASE WHEN temp_legacy = 1 THEN 1 ELSE 0 END;
ALTER TABLE teams DROP COLUMN temp_legacy;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE teams RENAME COLUMN temp TO temp_enum;
ALTER TABLE teams ADD COLUMN temp BOOLEAN NOT NULL DEFAULT 0;
UPDATE teams SET temp = CASE WHEN temp_enum = 1 THEN 1 ELSE 0 END;
ALTER TABLE teams DROP COLUMN temp_enum;
-- +goose StatementEnd
