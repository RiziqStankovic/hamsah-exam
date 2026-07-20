package examengine

import "github.com/jackc/pgx/v5"

func scanCatalog(rows pgx.Rows, limit, offset int) (CatalogPage, error) {
	defer rows.Close()
	page := CatalogPage{Items: []CatalogExam{}, Limit: limit, Offset: offset}
	for rows.Next() {
		var e CatalogExam
		if err := rows.Scan(&e.ID, &e.TitleAR, &e.TitleEN, &e.TitleID, &e.Description, &e.CoverImageURL, &e.DurationMinutes, &e.PassingGrade, &e.PriceCents, &e.ParticipantQuota, &e.Mode, &e.ScheduledStartAt, &e.ScheduledEndAt, &e.QuestionCount, &e.Enrolled, &e.EnrollmentStatus, &e.PaymentStatus, &e.CanStart, &e.StartBlockedReason, &e.AttemptID, &page.Total); err != nil {
			return page, err
		}
		page.Items = append(page.Items, e)
	}
	return page, rows.Err()
}
