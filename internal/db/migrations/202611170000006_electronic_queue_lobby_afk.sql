-- +goose Up
-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_players ADD COLUMN afk INTEGER NOT NULL DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE electronic_queue_lobby_players DROP COLUMN afk;
-- +goose StatementEnd
