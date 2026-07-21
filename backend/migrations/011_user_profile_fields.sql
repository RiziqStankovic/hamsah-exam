ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_number text;
ALTER TABLE users ADD COLUMN IF NOT EXISTS gender text;
ALTER TABLE users ADD COLUMN IF NOT EXISTS birth_date date;
ALTER TABLE users ADD COLUMN IF NOT EXISTS address text;

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_gender_supported;
ALTER TABLE users ADD CONSTRAINT users_gender_supported CHECK (gender IS NULL OR gender IN ('male','female'));
