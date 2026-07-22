ALTER TABLE exams
  ADD COLUMN violation_flag_threshold int NOT NULL DEFAULT 3 CHECK (violation_flag_threshold > 0);
