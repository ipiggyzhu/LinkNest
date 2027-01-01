-- +goose Up
CREATE TABLE machine_discovery_snapshots (
    machine_id bigint PRIMARY KEY REFERENCES machines(id) ON DELETE CASCADE,
    scanned_at timestamptz NOT NULL,
    raw text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE machine_discovery_snapshots;
