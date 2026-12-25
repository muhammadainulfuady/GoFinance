package timezone

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedName string
	}{
		{name: "WIB Asia/Jakarta", input: "Asia/Jakarta", expectedName: "Asia/Jakarta"},
		{name: "WITA Asia/Makassar", input: "Asia/Makassar", expectedName: "Asia/Makassar"},
		{name: "WIT Asia/Jayapura", input: "Asia/Jayapura", expectedName: "Asia/Jayapura"},
		{name: "trimmed input", input: "  Asia/Makassar  ", expectedName: "Asia/Makassar"},
		{name: "empty string falls back to Asia/Jakarta", input: "", expectedName: "Asia/Jakarta"},
		{name: "Local keyword falls back to Asia/Jakarta", input: "Local", expectedName: "Asia/Jakarta"},
		{name: "invalid timezone falls back to Asia/Jakarta", input: "Mars/Olympus", expectedName: "Asia/Jakarta"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			loc, name := Resolve(tc.input)
			require.NotNil(t, loc)
			assert.Equal(t, tc.expectedName, name)
			assert.Equal(t, tc.expectedName, loc.String())
		})
	}
}

func TestLocalDate(t *testing.T) {
	// 2026-12-25 16:30 UTC:
	// - WIB (UTC+7): 2026-12-25 23:30
	// - WITA (UTC+8): 2026-12-26 00:30
	// - WIT (UTC+9): 2026-12-26 01:30
	momentUTC := time.Date(2026, 12, 25, 16, 30, 0, 0, time.UTC)

	wib, _ := Resolve("Asia/Jakarta")
	wita, _ := Resolve("Asia/Makassar")
	wit, _ := Resolve("Asia/Jayapura")

	assert.Equal(t, "2026-12-25", LocalDate(momentUTC, wib))
	assert.Equal(t, "2026-12-26", LocalDate(momentUTC, wita))
	assert.Equal(t, "2026-12-26", LocalDate(momentUTC, wit))
}

func TestNextMidnightUTC(t *testing.T) {
	wib, _ := Resolve("Asia/Jakarta")
	wita, _ := Resolve("Asia/Makassar")
	wit, _ := Resolve("Asia/Jayapura")

	tests := []struct {
		name        string
		sessionDate string
		loc         *time.Location
		expectedUTC time.Time
	}{
		{
			name:        "normal day in WIB (UTC+7)",
			sessionDate: "2026-12-25",
			loc:         wib,
			expectedUTC: time.Date(2026, 12, 25, 17, 0, 0, 0, time.UTC),
		},
		{
			name:        "normal day in WITA (UTC+8)",
			sessionDate: "2026-12-25",
			loc:         wita,
			expectedUTC: time.Date(2026, 12, 25, 16, 0, 0, 0, time.UTC),
		},
		{
			name:        "normal day in WIT (UTC+9)",
			sessionDate: "2026-12-25",
			loc:         wit,
			expectedUTC: time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC),
		},
		{
			name:        "year rollover 2026-12-31 -> 2027-01-01 00:00 WIB",
			sessionDate: "2026-12-31",
			loc:         wib,
			expectedUTC: time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC),
		},
		{
			name:        "leap year 2024-02-28 -> 2024-02-29 00:00 WIB",
			sessionDate: "2024-02-28",
			loc:         wib,
			expectedUTC: time.Date(2024, 2, 28, 17, 0, 0, 0, time.UTC),
		},
		{
			name:        "non-leap year 2026-02-28 -> 2026-03-01 00:00 WIB",
			sessionDate: "2026-02-28",
			loc:         wib,
			expectedUTC: time.Date(2026, 2, 28, 17, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NextMidnightUTC(tc.sessionDate, tc.loc)
			require.NoError(t, err)
			assert.Equal(t, tc.expectedUTC, got)
		})
	}

	t.Run("invalid session date returns error", func(t *testing.T) {
		_, err := NextMidnightUTC("25-12-2026", wib)
		require.Error(t, err)
	})
}
