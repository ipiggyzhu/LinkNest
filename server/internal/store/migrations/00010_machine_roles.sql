-- +goose Up
CREATE TABLE machine_roles (
    host       text        PRIMARY KEY,
    roles      text[]      NOT NULL DEFAULT '{}',
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (roles <@ ARRAY['front', 'landing']::text[])
);

-- +goose Down
DROP TABLE machine_roles;
