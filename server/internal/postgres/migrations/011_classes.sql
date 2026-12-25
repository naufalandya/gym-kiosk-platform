CREATE TABLE IF NOT EXISTS classes (
    id text PRIMARY KEY,
    title text NOT NULL,
    branch_id text NOT NULL REFERENCES branches(id),
    trainer_id text NOT NULL DEFAULT '',
    trainer_name text NOT NULL DEFAULT '',
    capacity integer NOT NULL CHECK (capacity > 0),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'SCHEDULED',
    notes text NOT NULL DEFAULT '',
    created_by text NOT NULL,
    created_at timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS classes_branch_time_idx ON classes(branch_id, starts_at);

CREATE TABLE IF NOT EXISTS class_bookings (
    id text PRIMARY KEY,
    class_id text NOT NULL REFERENCES classes(id),
    member_id text NOT NULL REFERENCES members(id),
    member_name text NOT NULL,
    status text NOT NULL,
    position integer NOT NULL DEFAULT 0,
    booked_at timestamptz NOT NULL,
    decided_by text NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS class_bookings_class_idx ON class_bookings(class_id, booked_at);
CREATE INDEX IF NOT EXISTS class_bookings_member_idx ON class_bookings(member_id);
