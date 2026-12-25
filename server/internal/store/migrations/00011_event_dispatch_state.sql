-- +goose Up
ALTER TABLE events ADD COLUMN automation_dispatched_at timestamptz;

-- +goose Down
ALTER TABLE events DROP COLUMN automation_dispatched_at;
