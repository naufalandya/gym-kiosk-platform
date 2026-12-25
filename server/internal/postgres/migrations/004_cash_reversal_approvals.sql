ALTER TABLE cash_confirmations ADD COLUMN IF NOT EXISTS reversed_at timestamptz;
ALTER TABLE cash_confirmations ADD COLUMN IF NOT EXISTS reversed_by text NOT NULL DEFAULT '';
ALTER TABLE cash_confirmations ADD COLUMN IF NOT EXISTS reversal_reason text NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS approval_requests (
    id text PRIMARY KEY,
    type text NOT NULL,
    status text NOT NULL,
    subject_id text NOT NULL,
    branch_id text NOT NULL,
    target_id text NOT NULL,
    reason text NOT NULL DEFAULT '',
    requested_by text NOT NULL,
    requested_at timestamptz NOT NULL,
    decided_by text NOT NULL DEFAULT '',
    decided_at timestamptz,
    decision_reason text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS approval_requests_status_idx ON approval_requests(status, requested_at DESC);
CREATE INDEX IF NOT EXISTS approval_requests_target_idx ON approval_requests(target_id);
