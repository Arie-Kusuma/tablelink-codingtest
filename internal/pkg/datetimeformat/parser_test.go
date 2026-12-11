package datetimeformat

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDateTimeFormat(t *testing.T) {
	t.Run("Parse custom date format", TestParseCustomDateFormat)
	t.Run("Parse parse date", TestParseDate)
	t.Run("Parse and format date", TestParseAndFormatDate)
}

func TestParseCustomDateFormat(t *testing.T) {
	tests := []struct {
		name      string
		dateStr   string
		expected  string
		expectErr bool
	}{
		{
			name:      "Valid date string",
			dateStr:   "202311270830",
			expected:  "2023-11-27T08:30:00Z",
			expectErr: false,
		},
		{
			name:      "Empty date string",
			dateStr:   "",
			expected:  "",
			expectErr: false,
		},
		{
			name:      "Invalid date string format",
			dateStr:   "27-11-2023 08:30",
			expected:  "",
			expectErr: true,
		},
		{
			name:      "Partial date string",
			dateStr:   "202311",
			expected:  "",
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseToRFC3339(tt.dateStr)

			if tt.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name      string
		dateStr   string
		expected  time.Time
		expectErr bool
	}{
		{
			name:      "Valid RFC3339 date string",
			dateStr:   "202311270830",
			expected:  time.Date(2023, 11, 27, 8, 30, 0, 0, time.UTC),
			expectErr: false,
		},
		{
			name:      "Empty RFC3339 date string",
			dateStr:   "",
			expected:  time.Time{},
			expectErr: false,
		},
		{
			name:      "Invalid RFC3339 date string format",
			dateStr:   "27-11-2023 08:30:00",
			expected:  time.Time{},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseDate(tt.dateStr)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expected, result) // Ensure the result is zero value on error
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestParseAndFormatDate(t *testing.T) {
	tests := []struct {
		name      string
		dateTime  time.Time
		expected  string
		expectErr bool
	}{
		{
			name:      "Valid date time",
			dateTime:  time.Date(2023, 11, 27, 8, 30, 0, 0, time.UTC),
			expected:  "202311270830",
			expectErr: false,
		},
		{
			name:      "Zero date time",
			dateTime:  time.Time{},
			expected:  "",
			expectErr: false,
		},
		{
			name:      "Invalid DATE_LAYOUT",
			dateTime:  time.Date(2023, 11, 27, 15, 0, 0, 0, time.UTC),
			expected:  "",
			expectErr: true, // Assuming DATE_LAYOUT mismatch would cause parsing error
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectErr && tt.name == "Invalid DATE_LAYOUT" {
				DATE_LAYOUT = "invalid_layout"
			} else {
				DATE_LAYOUT = "2006-01-02 15:04:05 +0000 UTC"
			}

			result, err := ParseAndFormatDate(tt.dateTime)

			if tt.expectErr {
				assert.Error(t, err)
				assert.Empty(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}
