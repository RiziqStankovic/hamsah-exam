CREATE TYPE exam_mode AS ENUM ('scheduled','anytime');
CREATE TYPE exam_status AS ENUM ('draft','published','closed','archived');

CREATE TABLE exams (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title_ar text NOT NULL,
  title_en text NOT NULL DEFAULT '',
  title_id text NOT NULL DEFAULT '',
  description text NOT NULL DEFAULT '',
  duration_minutes int NOT NULL CHECK (duration_minutes > 0),
  passing_grade numeric(5,2) NOT NULL CHECK (passing_grade >= 0 AND passing_grade <= 100),
  price_cents bigint NOT NULL DEFAULT 0 CHECK (price_cents >= 0),
  participant_quota int CHECK (participant_quota IS NULL OR participant_quota > 0),
  mode exam_mode NOT NULL DEFAULT 'anytime',
  scheduled_start_at timestamptz,
  scheduled_end_at timestamptz,
  status exam_status NOT NULL DEFAULT 'draft',
  randomize_questions boolean NOT NULL DEFAULT false,
  randomize_options boolean NOT NULL DEFAULT false,
  created_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  updated_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  source_exam_id uuid REFERENCES exams(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  archived_at timestamptz,
  CONSTRAINT scheduled_window_required CHECK (mode <> 'scheduled' OR (scheduled_start_at IS NOT NULL AND scheduled_end_at IS NOT NULL AND scheduled_end_at > scheduled_start_at))
);

CREATE TABLE exam_questions (
  exam_id uuid NOT NULL REFERENCES exams(id) ON DELETE CASCADE,
  question_id uuid NOT NULL REFERENCES questions(id) ON DELETE RESTRICT,
  position int NOT NULL CHECK (position > 0),
  points numeric(8,2) NOT NULL DEFAULT 1 CHECK (points > 0),
  PRIMARY KEY (exam_id, question_id),
  UNIQUE (exam_id, position)
);

CREATE INDEX exams_status_created_idx ON exams(status,created_at DESC);
CREATE INDEX exams_creator_idx ON exams(created_by,created_at DESC);
