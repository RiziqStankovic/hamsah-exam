package questionbank

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

type ImportPreview struct {
	Rows       []ImportRow `json:"rows"`
	ValidCount int         `json:"valid_count"`
	ErrorCount int         `json:"error_count"`
}
type ImportRow struct {
	Row      int           `json:"row"`
	Valid    bool          `json:"valid"`
	Errors   []string      `json:"errors"`
	Question QuestionInput `json:"question"`
}

func ParseExcelImport(reader io.Reader, categories []Category) (ImportPreview, error) {
	file, err := excelize.OpenReader(reader)
	if err != nil {
		return ImportPreview{}, errors.New("invalid Excel file")
	}
	defer file.Close()
	sheet := file.GetSheetName(0)
	if sheet == "" {
		return ImportPreview{}, errors.New("Excel file has no sheet")
	}
	rows, err := file.GetRows(sheet)
	if err != nil {
		return ImportPreview{}, errors.New("unable to read Excel rows")
	}
	preview := ImportPreview{Rows: []ImportRow{}}
	if len(rows) < 2 {
		return preview, nil
	}
	categoryIDs := map[string]string{}
	for _, category := range categories {
		categoryIDs[strings.ToLower(category.ID)] = category.ID
		categoryIDs[strings.ToLower(category.Slug)] = category.ID
	}
	for index, row := range rows[1:] {
		line := index + 2
		if rowIsBlank(row) {
			continue
		}
		item := ImportRow{Row: line, Valid: true, Errors: []string{}}
		categoryKey := strings.ToLower(strings.TrimSpace(cell(row, 0)))
		categoryID := categoryIDs[categoryKey]
		if categoryID == "" {
			item.Errors = append(item.Errors, "category_id/category_slug tidak ditemukan")
		}
		weight := 1.0
		if value := strings.TrimSpace(cell(row, 6)); value != "" {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				item.Errors = append(item.Errors, "weight harus angka")
			} else {
				weight = parsed
			}
		}
		options, errs := parseOptions(cell(row, 8), QuestionType(strings.TrimSpace(cell(row, 1))))
		item.Errors = append(item.Errors, errs...)
		item.Question = QuestionInput{CategoryID: categoryID, Type: QuestionType(strings.TrimSpace(cell(row, 1))), Difficulty: Difficulty(strings.TrimSpace(cell(row, 2))), Language: strings.TrimSpace(cell(row, 3)), Stem: strings.TrimSpace(cell(row, 4)), StemImageURL: strings.TrimSpace(cell(row, 5)), Weight: weight, Explanation: strings.TrimSpace(cell(row, 7)), Options: options}
		if err := ValidateQuestion(item.Question); err != nil {
			item.Errors = append(item.Errors, err.Error())
		}
		item.Valid = len(item.Errors) == 0
		if item.Valid {
			preview.ValidCount++
		} else {
			preview.ErrorCount++
		}
		preview.Rows = append(preview.Rows, item)
	}
	return preview, nil
}

func parseOptions(raw string, kind QuestionType) ([]Option, []string) {
	parts := strings.Split(raw, "|")
	options := []Option{}
	errs := []string{}
	for index, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		option := Option{ID: uuid.NewString()}
		segments := strings.Split(part, "::")
		switch kind {
		case TypeMatching:
			if len(segments) < 2 {
				errs = append(errs, fmt.Sprintf("option %d matching harus format soal::pasangan", index+1))
				continue
			}
			option.Text = strings.TrimSpace(segments[0])
			option.MatchText = strings.TrimSpace(segments[1])
		case TypeOrdering:
			option.Text = strings.TrimSpace(segments[0])
			position := index + 1
			if len(segments) >= 2 {
				parsed, err := strconv.Atoi(strings.TrimSpace(segments[1]))
				if err != nil {
					errs = append(errs, fmt.Sprintf("position option %d harus angka", index+1))
				} else {
					position = parsed
				}
			}
			option.CorrectPosition = &position
		default:
			option.Text = strings.TrimSpace(segments[0])
			if len(segments) >= 2 {
				marker := strings.ToLower(strings.TrimSpace(segments[1]))
				option.IsCorrect = marker == "true" || marker == "1" || marker == "yes" || marker == "benar" || marker == "correct"
			}
		}
		if len(segments) >= 3 {
			option.ImageURL = strings.TrimSpace(segments[2])
		}
		options = append(options, option)
	}
	return options, errs
}
func rowIsBlank(row []string) bool {
	for _, value := range row {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}
func cell(row []string, index int) string {
	if index >= len(row) {
		return ""
	}
	return row[index]
}
