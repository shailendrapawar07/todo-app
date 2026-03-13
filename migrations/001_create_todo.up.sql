

CREATE TABLE IF NOT EXISTS todos (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task       VARCHAR(255) NOT NULL,
    status     VARCHAR(10) NOT NULL DEFAULT 'todo' CHECK (status IN ('todo', 'done')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);