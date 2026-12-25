CREATE TABLE IF NOT EXISTS documents (
    code text NOT NULL,
    version integer NOT NULL,
    title text NOT NULL,
    category text NOT NULL DEFAULT '',
    body text NOT NULL DEFAULT '',
    required boolean NOT NULL DEFAULT false,
    checksum text NOT NULL DEFAULT '',
    active boolean NOT NULL DEFAULT true,
    published_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (code, version)
);

CREATE TABLE IF NOT EXISTS consent_records (
    id text PRIMARY KEY,
    member_id text NOT NULL REFERENCES members(id),
    document_code text NOT NULL,
    document_version integer NOT NULL,
    document_title text NOT NULL DEFAULT '',
    method text NOT NULL DEFAULT '',
    checksum text NOT NULL DEFAULT '',
    actor_id text NOT NULL,
    consented_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS consent_records_member_idx ON consent_records(member_id, consented_at DESC);
