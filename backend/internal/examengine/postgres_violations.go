package examengine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

var allowedViolationTypes = map[ViolationType]bool{
	ViolationTabSwitch:        true,
	ViolationWindowBlur:       true,
	ViolationFullscreenExit:   true,
	ViolationCopy:             true,
	ViolationCut:              true,
	ViolationPaste:            true,
	ViolationContextMenu:      true,
	ViolationDevtoolsShortcut: true,
	ViolationPrintShortcut:    true,
}

func (s *PostgresStore) LogViolation(ctx context.Context, id, user string, input ViolationInput) (ViolationSummary, error) {
	if !allowedViolationTypes[input.Type] {
		return ViolationSummary{}, fmt.Errorf("invalid violation type")
	}
	metadata := input.Metadata
	if len(metadata) == 0 || !json.Valid(metadata) {
		metadata = []byte(`{}`)
	}
	if len(input.Note) > 240 {
		input.Note = input.Note[:240]
	}
	var examID string
	err := s.pool.QueryRow(ctx, `SELECT exam_id::text FROM exam_attempts WHERE id=$1 AND participant_id=$2 AND status='in_progress'`, id, user).Scan(&examID)
	if err != nil {
		return ViolationSummary{}, err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO attempt_violations(attempt_id,participant_id,exam_id,type,note,metadata)VALUES($1,$2,$3,$4,$5,$6)`, id, user, examID, input.Type, input.Note, metadata)
	if err != nil {
		return ViolationSummary{}, err
	}
	return s.violationSummary(ctx, id, 0)
}

func (s *PostgresStore) violationSummary(ctx context.Context, attemptID string, threshold int) (ViolationSummary, error) {
	if threshold <= 0 {
		_ = s.pool.QueryRow(ctx, `SELECT e.violation_flag_threshold FROM exam_attempts a JOIN exams e ON e.id=a.exam_id WHERE a.id=$1`, attemptID).Scan(&threshold)
	}
	rows, err := s.pool.Query(ctx, `SELECT type::text,count(*)::int FROM attempt_violations WHERE attempt_id=$1 GROUP BY type`, attemptID)
	if err != nil {
		return ViolationSummary{}, err
	}
	defer rows.Close()
	summary := ViolationSummary{AttemptID: attemptID, ByType: map[string]int{}, FlagThreshold: threshold}
	for rows.Next() {
		var typ string
		var count int
		if err := rows.Scan(&typ, &count); err != nil {
			return summary, err
		}
		summary.ByType[typ] = count
		summary.Total += count
	}
	if err := rows.Err(); err != nil {
		return summary, err
	}
	if threshold <= 0 {
		threshold = 3
		summary.FlagThreshold = threshold
	}
	summary.Flagged = summary.Total >= threshold
	return summary, nil
}

func (s *PostgresStore) ViolationReports(ctx context.Context, userID, role string) ([]ViolationReport, error) {
	where := ``
	args := []any{}
	if role == "teacher" {
		where = `WHERE e.created_by=$1`
		args = append(args, userID)
	}
	query := `SELECT a.id::text,a.exam_id::text,COALESCE(NULLIF(e.title_id,''),NULLIF(e.title_en,''),e.title_ar) exam_title,u.id::text,COALESCE(NULLIF(u.full_name,''),u.email) participant_name,u.email,a.status::text,a.started_at,a.submitted_at,count(v.id)::int,e.violation_flag_threshold,
		count(*) FILTER (WHERE v.type='tab_switch')::int,
		count(*) FILTER (WHERE v.type='window_blur')::int,
		count(*) FILTER (WHERE v.type='fullscreen_exit')::int,
		count(*) FILTER (WHERE v.type IN ('copy','cut','paste','context_menu','devtools_shortcut','print_shortcut'))::int,
		string_agg(to_char(v.occurred_at,'YYYY-MM-DD HH24:MI:SS')||' - '||v.type::text||CASE WHEN v.note<>'' THEN ': '||v.note ELSE '' END,E'\n' ORDER BY v.occurred_at) notes,
		max(v.occurred_at)
	FROM attempt_violations v JOIN exam_attempts a ON a.id=v.attempt_id JOIN exams e ON e.id=a.exam_id JOIN users u ON u.id=a.participant_id ` + where + `
	GROUP BY a.id,e.violation_flag_threshold,e.title_id,e.title_en,e.title_ar,u.id,u.full_name,u.email ORDER BY max(v.occurred_at) DESC`
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ViolationReport{}
	for rows.Next() {
		var r ViolationReport
		var threshold int
		if err := rows.Scan(&r.AttemptID, &r.ExamID, &r.ExamTitle, &r.ParticipantID, &r.ParticipantName, &r.ParticipantEmail, &r.AttemptStatus, &r.StartedAt, &r.SubmittedAt, &r.Total, &threshold, &r.TabSwitch, &r.WindowBlur, &r.FullscreenExit, &r.BlockedAction, &r.Notes, &r.LastOccurredAt); err != nil {
			return items, err
		}
		r.Flagged = r.Total >= threshold
		r.Notes = strings.TrimSpace(r.Notes)
		items = append(items, r)
	}
	return items, rows.Err()
}
