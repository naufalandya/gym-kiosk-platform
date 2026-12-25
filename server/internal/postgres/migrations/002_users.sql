CREATE TABLE IF NOT EXISTS users (
    id text PRIMARY KEY,
    name text NOT NULL,
    email text NOT NULL UNIQUE,
    password_hash bytea NOT NULL,
    role text NOT NULL,
    branch_scope jsonb NOT NULL DEFAULT '[]'::jsonb,
    mfa_enabled boolean NOT NULL DEFAULT false,
    mfa_secret text NOT NULL DEFAULT '',
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS users_role_idx ON users(role);
