-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE tasks (
    id          UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    priority    TEXT        NOT NULL DEFAULT 'medium' CHECK (priority IN ('low','medium','high')),
    status      TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','in_progress','done')),
    due_date    TIMESTAMPTZ,
    category    TEXT        NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_status    ON tasks(status);
CREATE INDEX idx_tasks_priority  ON tasks(priority);
CREATE INDEX idx_tasks_due_date  ON tasks(due_date);
CREATE INDEX idx_tasks_search    ON tasks USING GIN (
    to_tsvector('simple', coalesce(title,'') || ' ' || coalesce(description,''))
);

-- +goose Down
DROP TABLE IF EXISTS tasks;
