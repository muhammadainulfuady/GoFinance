package timezone

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

const DefaultTimezone = "Asia/Jakarta"

// Resolve validates tzName as an IANA timezone and falls back to DefaultTimezone ("Asia/Jakarta") if empty or invalid.
func Resolve(tzName string) (*time.Location, string) {
	return ResolveWithDefault(tzName, DefaultTimezone)
}

// ResolveWithDefault validates tzName and falls back to defaultTZ (or DefaultTimezone) if empty or invalid.
func ResolveWithDefault(tzName, defaultTZ string) (*time.Location, string) {
	if loc, name, ok := tryLoadIANA(tzName); ok {
		return loc, name
	}
	if loc, name, ok := tryLoadIANA(defaultTZ); ok {
		return loc, name
	}
	loc, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		// Fixed WIB fallback if tzdata were somehow unavailable.
		return time.FixedZone("WIB", 7*3600), DefaultTimezone
	}
	return loc, DefaultTimezone
}

// IsValid checks whether tzName is a valid non-empty IANA timezone (excluding "Local").
func IsValid(tzName string) (string, bool) {
	_, name, ok := tryLoadIANA(tzName)
	return name, ok
}

func tryLoadIANA(raw string) (*time.Location, string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.EqualFold(trimmed, "Local") {
		return nil, "", false
	}
	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return nil, "", false
	}
	return loc, loc.String(), true
}

// LocalDate returns the YYYY-MM-DD calendar date of nowUTC in loc.
func LocalDate(nowUTC time.Time, loc *time.Location) string {
	if loc == nil {
		loc, _ = Resolve(DefaultTimezone)
	}
	return nowUTC.In(loc).Format("2006-01-02")
}

// NextMidnightUTC calculates the exact UTC instant of 00:00:00 on the day after sessionDate in loc.
func NextMidnightUTC(sessionDate string, loc *time.Location) (time.Time, error) {
	if loc == nil {
		loc, _ = Resolve(DefaultTimezone)
	}

	parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(sessionDate), loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid session date %q: %w", sessionDate, err)
	}

	// AddDate advances calendar days safely across month-ends, leap years, year boundaries, and DST.
	nextMidnightLocal := parsed.AddDate(0, 0, 1)
	return nextMidnightLocal.UTC(), nil
}
