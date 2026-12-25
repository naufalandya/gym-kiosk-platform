CREATE TABLE IF NOT EXISTS plans (
    code text PRIMARY KEY,
    name text NOT NULL,
    duration_days integer NOT NULL CHECK (duration_days > 0),
    price_idr bigint NOT NULL DEFAULT 0 CHECK (price_idr >= 0),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
