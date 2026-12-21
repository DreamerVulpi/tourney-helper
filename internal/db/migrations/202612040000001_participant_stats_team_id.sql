-- +goose Up
-- +goose StatementBegin
ALTER TABLE participant_stats ADD COLUMN team_id INTEGER DEFAULT NULL REFERENCES teams(id) ON DELETE SET NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE participant_stats DROP COLUMN team_id;
-- +goose StatementEnd
