-- +goose Up
CREATE TYPE user_role AS ENUM ('superadmin', 'user');

CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username      TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          user_role NOT NULL DEFAULT 'user',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tasks ADD COLUMN user_id UUID REFERENCES users(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE tasks DROP COLUMN user_id;
DROP TABLE users;
DROP TYPE user_role;
