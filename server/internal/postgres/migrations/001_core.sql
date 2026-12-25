CREATE TABLE IF NOT EXISTS branches (
    id text PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    city text NOT NULL DEFAULT '',
    timezone text NOT NULL DEFAULT 'Asia/Jakarta',
    status text NOT NULL,
    capacity integer NOT NULL CHECK (capacity >= 0),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS members (
    id text PRIMARY KEY,
    member_number text NOT NULL UNIQUE,
    full_name text NOT NULL,
    preferred_name text NOT NULL DEFAULT '',
    phone text NOT NULL,
    email text NOT NULL DEFAULT '',
    home_branch_id text NOT NULL REFERENCES branches(id),
    status text NOT NULL,
    registered_at timestamptz NOT NULL,
    first_activated_at timestamptz,
    current_active_since timestamptz,
    last_visit_at timestamptz,
    visits_30_days integer NOT NULL DEFAULT 0,
    retention_risk text NOT NULL DEFAULT 'NEW',
    fingerprint_state text NOT NULL DEFAULT 'NOT_ENROLLED',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS members_home_branch_idx ON members(home_branch_id);
CREATE INDEX IF NOT EXISTS members_name_search_idx ON members(lower(full_name));

CREATE TABLE IF NOT EXISTS memberships (
    id text PRIMARY KEY,
    member_id text NOT NULL UNIQUE REFERENCES members(id) ON DELETE CASCADE,
    plan_code text NOT NULL,
    plan_name text NOT NULL,
    status text NOT NULL,
    starts_on timestamptz NOT NULL,
    expires_on timestamptz NOT NULL,
    cash_confirmed boolean NOT NULL DEFAULT false,
    cash_confirmed_at timestamptz,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS memberships_status_idx ON memberships(status);

CREATE TABLE IF NOT EXISTS cash_confirmations (
    id text PRIMARY KEY,
    idempotency_key text NOT NULL UNIQUE,
    member_id text NOT NULL REFERENCES members(id),
    membership_id text NOT NULL REFERENCES memberships(id),
    branch_id text NOT NULL REFERENCES branches(id),
    actor_id text NOT NULL,
    amount_idr bigint NOT NULL DEFAULT 0 CHECK (amount_idr >= 0),
    receipt_number text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    received_at timestamptz NOT NULL,
    recorded_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS cash_confirmations_member_idx ON cash_confirmations(member_id, recorded_at DESC);

CREATE TABLE IF NOT EXISTS audit_events (
    id text PRIMARY KEY,
    actor_id text NOT NULL,
    action text NOT NULL,
    subject_id text NOT NULL,
    branch_id text NOT NULL,
    reason text NOT NULL DEFAULT '',
    occurred_at timestamptz NOT NULL,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS audit_events_subject_idx ON audit_events(subject_id, occurred_at DESC);
