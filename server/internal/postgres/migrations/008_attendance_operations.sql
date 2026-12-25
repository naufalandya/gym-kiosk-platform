ALTER TABLE devices ADD COLUMN IF NOT EXISTS app_version integer NOT NULL DEFAULT 1;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS minimum_app_version integer NOT NULL DEFAULT 1;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS scanner_status text NOT NULL DEFAULT 'UNKNOWN';
ALTER TABLE devices ADD COLUMN IF NOT EXISTS last_heartbeat_at timestamptz;

ALTER TABLE visits ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'VALID';
ALTER TABLE visits ADD COLUMN IF NOT EXISTS correction_reason text NOT NULL DEFAULT '';
ALTER TABLE visits ADD COLUMN IF NOT EXISTS corrected_by text NOT NULL DEFAULT '';
ALTER TABLE visits ADD COLUMN IF NOT EXISTS corrected_at timestamptz;

ALTER TABLE access_attempts ADD COLUMN IF NOT EXISTS match_score integer NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS access_codes (
    id text PRIMARY KEY,
    member_id text NOT NULL REFERENCES members(id),
    branch_id text NOT NULL REFERENCES branches(id),
    code_hash bytea NOT NULL UNIQUE,
    created_by text NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at timestamptz
);

CREATE INDEX IF NOT EXISTS access_codes_expiry_idx ON access_codes(branch_id, expires_at DESC);
