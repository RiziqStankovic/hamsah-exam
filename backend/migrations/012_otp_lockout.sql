ALTER TABLE auth_otps ADD COLUMN IF NOT EXISTS locked_until timestamptz;
