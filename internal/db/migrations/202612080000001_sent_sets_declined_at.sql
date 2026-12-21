-- +goose Up
-- +goose StatementBegin
ALTER TABLE sent_sets ADD COLUMN declined_at_p1 DATETIME;
ALTER TABLE sent_sets ADD COLUMN declined_at_p2 DATETIME;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE sent_sets DROP COLUMN declined_at_p1;
ALTER TABLE sent_sets DROP COLUMN declined_at_p2;
-- +goose StatementEnd
