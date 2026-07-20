CREATE TABLE question_audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  entity_type text NOT NULL CHECK (entity_type IN ('question','category')),
  entity_id uuid NOT NULL,
  action text NOT NULL,
  actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
  before_data jsonb,
  after_data jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX question_audit_logs_entity_idx ON question_audit_logs(entity_type,entity_id,created_at DESC);
CREATE INDEX question_audit_logs_actor_idx ON question_audit_logs(actor_id,created_at DESC);
