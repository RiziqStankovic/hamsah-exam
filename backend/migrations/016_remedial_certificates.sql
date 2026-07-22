CREATE TABLE IF NOT EXISTS exam_certificates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id uuid NOT NULL REFERENCES exams(id) ON DELETE RESTRICT,
  attempt_id uuid NOT NULL REFERENCES exam_attempts(id) ON DELETE RESTRICT,
  participant_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  certificate_no text NOT NULL UNIQUE,
  score numeric(6,2) NOT NULL,
  status text NOT NULL DEFAULT 'issued' CHECK (status IN ('issued','revoked')),
  verify_url text NOT NULL DEFAULT '',
  file_url text NOT NULL DEFAULT '',
  storage_driver text NOT NULL DEFAULT 'local',
  issued_at timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (attempt_id)
);

CREATE INDEX IF NOT EXISTS exam_certificates_participant_idx ON exam_certificates(participant_id, issued_at DESC);
CREATE INDEX IF NOT EXISTS exam_certificates_exam_idx ON exam_certificates(exam_id, issued_at DESC);
