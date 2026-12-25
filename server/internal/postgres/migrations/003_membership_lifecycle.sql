ALTER TABLE memberships ADD COLUMN IF NOT EXISTS frozen_at timestamptz;
ALTER TABLE memberships ADD COLUMN IF NOT EXISTS freeze_ends_on timestamptz;
ALTER TABLE memberships ADD COLUMN IF NOT EXISTS cancelled_at timestamptz;
