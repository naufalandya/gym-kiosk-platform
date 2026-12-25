CREATE TABLE IF NOT EXISTS pt_packages (
    code text PRIMARY KEY,
    name text NOT NULL,
    sessions integer NOT NULL CHECK (sessions > 0),
    price_idr bigint NOT NULL DEFAULT 0 CHECK (price_idr >= 0),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS pt_sessions (
    id text PRIMARY KEY,
    member_id text NOT NULL REFERENCES members(id),
    member_name text NOT NULL,
    trainer_id text NOT NULL,
    trainer_name text NOT NULL,
    branch_id text NOT NULL REFERENCES branches(id),
    package_code text NOT NULL DEFAULT '',
    package_name text NOT NULL DEFAULT '',
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'SCHEDULED',
    notes text NOT NULL DEFAULT '',
    created_by text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS pt_sessions_branch_time_idx ON pt_sessions(branch_id, starts_at);
CREATE INDEX IF NOT EXISTS pt_sessions_trainer_idx ON pt_sessions(trainer_id, starts_at);
CREATE INDEX IF NOT EXISTS pt_sessions_member_idx ON pt_sessions(member_id, starts_at);
