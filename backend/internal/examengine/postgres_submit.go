package examengine

import (
	"context"
	"encoding/json"
	"log/slog"
)

type saved map[string]json.RawMessage

func (s *PostgresStore) SaveAnswers(ctx context.Context, id, user string, answers []byte) error {
	_, err := s.pool.Exec(ctx, `UPDATE exam_attempts SET answers=$3 WHERE id=$1 AND participant_id=$2 AND status='in_progress'`, id, user, answers)
	return err
}

func (s *PostgresStore) Submit(ctx context.Context, id, user string) (Attempt, error) {
	detail, err := s.GetAttempt(ctx, id, user)
	if err != nil {
		return Attempt{}, err
	}
	if detail.Attempt.Status != StatusProgress {
		return detail.Attempt, nil
	}
	var answers saved
	_ = json.Unmarshal(detail.Answers, &answers)
	score, total := 0.0, 0.0
	for _, q := range detail.Questions {
		total += q.Points
		if isCorrect(q.Snapshot, answers[q.ID]) {
			score += q.Points
		}
	}
	pct := 0.0
	if total > 0 {
		pct = score / total * 100
	}
	passed := false
	_ = s.pool.QueryRow(ctx, `SELECT $2 >= passing_grade FROM exams WHERE id=$1`, detail.Attempt.ExamID, pct).Scan(&passed)
	attempt, err := scanAttempt(s.pool.QueryRow(ctx, `UPDATE exam_attempts a SET status='submitted',submitted_at=now(),score=$3,passed=$4 FROM exams e WHERE a.id=$1 AND a.participant_id=$2 AND a.status='in_progress' AND e.id=a.exam_id RETURNING `+attemptCols, id, user, pct, passed))
	if err != nil {
		return Attempt{}, err
	}
	if passed {
		if _, certErr := s.EnsureCertificateForAttempt(ctx, attempt.ID); certErr != nil {
			slog.WarnContext(ctx, "failed to issue certificate", "attempt_id", attempt.ID, "error", certErr)
		}
	}
	return attempt, nil
}

func isCorrect(snapshot, answer json.RawMessage) bool {
	if len(answer) == 0 {
		return false
	}
	var s struct {
		Type    string `json:"type"`
		Options []struct {
			Text            string `json:"text"`
			IsCorrect       bool   `json:"is_correct"`
			CorrectPosition *int   `json:"correct_position"`
			MatchText       string `json:"match_text"`
		} `json:"options"`
	}
	if json.Unmarshal(snapshot, &s) != nil {
		return false
	}
	var selected []int
	if json.Unmarshal(answer, &selected) == nil {
		return checkSelected(s.Options, selected)
	}
	var one int
	if json.Unmarshal(answer, &one) == nil {
		return checkSelected(s.Options, []int{one})
	}
	return false
}

func checkSelected(options []struct {
	Text            string `json:"text"`
	IsCorrect       bool   `json:"is_correct"`
	CorrectPosition *int   `json:"correct_position"`
	MatchText       string `json:"match_text"`
}, selected []int) bool {
	want := map[int]bool{}
	for i, o := range options {
		if o.IsCorrect {
			want[i] = true
		}
	}
	if len(want) != len(selected) {
		return false
	}
	for _, index := range selected {
		if !want[index] {
			return false
		}
	}
	return true
}
