CREATE TYPE attempt_violation_type AS ENUM (
  'tab_switch',
  'window_blur',
  'fullscreen_exit',
  'copy',
  'cut',
  'paste',
  'context_menu',
  'devtools_shortcut',
  'print_shortcut'
);

CREATE TABLE attempt_violations (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  attempt_id uuid NOT NULL REFERENCES exam_attempts(id) ON DELETE CASCADE,
  participant_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  exam_id uuid NOT NULL REFERENCES exams(id) ON DELETE RESTRICT,
  type attempt_violation_type NOT NULL,
  note text NOT NULL DEFAULT '',
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX attempt_violations_attempt_idx ON attempt_violations(attempt_id, occurred_at DESC);
CREATE INDEX attempt_violations_exam_idx ON attempt_violations(exam_id, occurred_at DESC);
CREATE INDEX attempt_violations_participant_idx ON attempt_violations(participant_id, occurred_at DESC);
