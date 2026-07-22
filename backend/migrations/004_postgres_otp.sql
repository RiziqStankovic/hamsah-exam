CREATE TABLE auth_otps (
  purpose text NOT NULL,
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code_hash text NOT NULL,
  attempts integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL,
  expires_at timestamptz NOT NULL,
  locked_until timestamptz,
  last_sent_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (purpose, user_id),
  CONSTRAINT auth_otps_attempts_valid CHECK (attempts >= 0 AND max_attempts > 0)
);

CREATE INDEX auth_otps_expiry_idx ON auth_otps (expires_at);

