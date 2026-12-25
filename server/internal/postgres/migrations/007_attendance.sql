CREATE TABLE IF NOT EXISTS devices (
    id text PRIMARY KEY,
    branch_id text NOT NULL REFERENCES branches(id),
    name text NOT NULL,
    token_hash bytea NOT NULL,
    active boolean NOT NULL DEFAULT true,
    last_seen_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS devices_branch_idx ON devices(branch_id, active);

CREATE TABLE IF NOT EXISTS biometric_subjects (
    reference text PRIMARY KEY,
    member_id text NOT NULL REFERENCES members(id),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz
);

CREATE INDEX IF NOT EXISTS biometric_subjects_member_idx ON biometric_subjects(member_id, active);

CREATE TABLE IF NOT EXISTS visits (
    id text PRIMARY KEY,
    member_id text NOT NULL REFERENCES members(id),
    branch_id text NOT NULL REFERENCES branches(id),
    device_id text NOT NULL REFERENCES devices(id),
    event_id text NOT NULL UNIQUE,
    check_in_at timestamptz NOT NULL,
    source text NOT NULL
);

CREATE INDEX IF NOT EXISTS visits_member_branch_idx ON visits(member_id, branch_id, check_in_at DESC);
CREATE INDEX IF NOT EXISTS visits_branch_time_idx ON visits(branch_id, check_in_at DESC);

CREATE TABLE IF NOT EXISTS access_attempts (
    event_id text PRIMARY KEY,
    device_id text NOT NULL REFERENCES devices(id),
    branch_id text NOT NULL REFERENCES branches(id),
    subject_reference text NOT NULL,
    member_id text,
    score_band text NOT NULL,
    offline boolean NOT NULL DEFAULT false,
    occurred_at timestamptz NOT NULL,
    recorded_at timestamptz NOT NULL,
    granted boolean NOT NULL,
    decision_code text NOT NULL,
    safe_message text NOT NULL,
    support_code text NOT NULL DEFAULT '',
    visit_id text NOT NULL DEFAULT '',
    display_name text NOT NULL DEFAULT '',
    membership_label text NOT NULL DEFAULT '',
    server_time timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS access_attempts_device_time_idx ON access_attempts(device_id, recorded_at DESC);
