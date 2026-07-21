ALTER TABLE exam_attempts DROP CONSTRAINT IF EXISTS exam_attempts_exam_id_participant_id_status_key;
CREATE UNIQUE INDEX IF NOT EXISTS exam_attempts_one_in_progress_idx ON exam_attempts(exam_id, participant_id) WHERE status='in_progress';
