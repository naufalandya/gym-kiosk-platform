CREATE TABLE IF NOT EXISTS shifts (
    id text PRIMARY KEY,
    staff_id text NOT NULL,
    staff_name text NOT NULL,
    branch_id text NOT NULL REFERENCES branches(id),
    role text NOT NULL DEFAULT '',
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    notes text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'SCHEDULED',
    created_by text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS shifts_branch_time_idx ON shifts(branch_id, starts_at);
CREATE INDEX IF NOT EXISTS shifts_staff_idx ON shifts(staff_id, starts_at);
