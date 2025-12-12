package period

import (
	"time"
)

// PeriodType тип периода для аналитики
type PeriodType string

const (
	PeriodWeek   PeriodType = "week"
	PeriodMonth  PeriodType = "month"
	PeriodQuarter PeriodType = "quarter"
	PeriodYear   PeriodType = "year"
	PeriodCustom PeriodType = "custom"
)

// GetDateRange возвращает интервал дат для указанного периода от текущей даты
func GetDateRange(period PeriodType) (time.Time, time.Time) {
	today := time.Now().Truncate(24 * time.Hour)
	var start time.Time

	switch period {
	case PeriodWeek:
		// Понедельник текущей недели
		weekday := int(today.Weekday())
		if weekday == 0 {
			weekday = 7 // Воскресенье = 7
		}
		start = today.AddDate(0, 0, -(weekday - 1))
	case PeriodMonth:
		// Первый день текущего месяца
		start = time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	case PeriodQuarter:
		// Первый день текущего квартала
		quarterStartMonth := ((int(today.Month()) - 1) / 3) * 3
		start = time.Date(today.Year(), time.Month(quarterStartMonth+1), 1, 0, 0, 0, 0, today.Location())
	case PeriodYear:
		// Первый день текущего года
		start = time.Date(today.Year(), 1, 1, 0, 0, 0, 0, today.Location())
	default:
		// По умолчанию - последние 30 дней
		start = today.AddDate(0, 0, -30)
	}

	return start, today
}

// ParsePeriodType парсит строку в PeriodType
func ParsePeriodType(s string) PeriodType {
	switch s {
	case "week":
		return PeriodWeek
	case "month":
		return PeriodMonth
	case "quarter":
		return PeriodQuarter
	case "year":
		return PeriodYear
	case "custom":
		return PeriodCustom
	default:
		return PeriodCustom
	}
}

