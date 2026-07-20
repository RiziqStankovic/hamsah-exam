CREATE TYPE attempt_status AS ENUM ('in_progress','submitted','expired');

CREATE TABLE exam_attempts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  exam_id uuid NOT NULL REFERENCES exams(id) ON DELETE RESTRICT,
  participant_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  status attempt_status NOT NULL DEFAULT 'in_progress',
  started_at timestamptz NOT NULL DEFAULT now(),
  ends_at timestamptz NOT NULL,
  submitted_at timestamptz,
  answers jsonb NOT NULL DEFAULT '{}'::jsonb,
  score numeric(6,2),
  passed boolean,
  UNIQUE (exam_id, participant_id, status)
);

CREATE TABLE attempt_questions (
  attempt_id uuid NOT NULL REFERENCES exam_attempts(id) ON DELETE CASCADE,
  question_id uuid NOT NULL REFERENCES questions(id) ON DELETE RESTRICT,
  position int NOT NULL CHECK (position > 0),
  points numeric(8,2) NOT NULL DEFAULT 1,
  snapshot jsonb NOT NULL,
  PRIMARY KEY (attempt_id, question_id),
  UNIQUE (attempt_id, position)
);

CREATE INDEX exam_attempts_participant_idx ON exam_attempts(participant_id,started_at DESC);
CREATE INDEX attempt_questions_attempt_idx ON attempt_questions(attempt_id,position);
