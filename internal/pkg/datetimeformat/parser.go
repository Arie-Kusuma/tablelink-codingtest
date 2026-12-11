package datetimeformat

import (
	"time"

	"tablelink/internal/adapter/repository/sqlx/querier"
)

// parse to comply response to FE
// parse DB layout (See : querier.DATE_FORMAT) to time.RFC3339
func ParseToRFC3339(dateStr string) (string, error) {
	if dateStr != "" {
		parsedDate, err := time.Parse(querier.DATE_FORMAT, dateStr)
		if err != nil {
			return "", err
		}

		return parsedDate.Format(time.RFC3339), nil
	}

	return "", nil
}

// parse string time.RFC3339 to time.Time
func ParseDate(dateStr string) (time.Time, error) {
	if dateStr != "" {
		parsedString, err := ParseToRFC3339(dateStr)
		if err != nil {
			return time.Time{}, err
		}

		return time.Parse(time.RFC3339, parsedString)
	}

	return time.Time{}, nil
}

// parse to comply DB date format
// parse time.RFC3339 to DB layout. See : querier.DATE_FORMAT
func ParseAndFormatDate(dateTime time.Time) (string, error) {
	if !dateTime.IsZero() {
		parsedDate, err := time.Parse(DATE_LAYOUT, dateTime.String())
		if err != nil {
			return "", err
		}

		return parsedDate.Format(querier.DATE_FORMAT), nil
	}

	return "", nil
}
