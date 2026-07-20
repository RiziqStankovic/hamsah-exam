CREATE TYPE enrollment_status AS ENUM ('active','cancelled');
CREATE TYPE payment_status AS ENUM ('free','paid','pending');

CREATE TABLE exam_enrollments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id uuid NOT NULL REFERENCES exams(id) ON DELETE RESTRICT,
  participant_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  status enrollment_status NOT NULL DEFAULT 'active',
  payment_status payment_status NOT NULL DEFAULT 'free',
  amount_cents bigint NOT NULL DEFAULT 0 CHECK (amount_cents >= 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  activated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (exam_id, participant_id)
);

CREATE INDEX exam_enrollments_participant_idx ON exam_enrollments(participant_id,created_at DESC);
