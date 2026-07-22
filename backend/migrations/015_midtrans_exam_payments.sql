ALTER TYPE payment_status ADD VALUE IF NOT EXISTS 'failed';

ALTER TABLE exam_enrollments
  ADD COLUMN IF NOT EXISTS payment_gateway text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS gateway_order_id text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS gateway_token text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS payment_redirect_url text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS paid_at timestamptz;

CREATE UNIQUE INDEX IF NOT EXISTS exam_enrollments_gateway_order_uidx ON exam_enrollments(gateway_order_id) WHERE gateway_order_id <> '';
CREATE INDEX IF NOT EXISTS exam_enrollments_payment_status_idx ON exam_enrollments(payment_status);
