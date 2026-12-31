package storage

import (
	"strings"
	"time"
)

// PageTimeValue reads the text that a page sends for a datetime or a time, in
// the form of the field. A datetime without a zone is in zone, and a day alone
// starts in UTC, as REST reads it. A time has no zone. ok is false for text that
// is neither, and empty text is null.
func PageTimeValue(field Field, text string, zone *time.Location) (value Value, ok bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return NullValue(), true
	}
	if field.Type == FieldTime {
		clock, ok := pageClock(text)
		if !ok {
			return value, false
		}
		return StringValue(clock.Format("15:04:05.000Z")), true
	}
	instant, err := time.Parse(time.RFC3339Nano, text)
	for _, layout := range []string{"2006-01-02T15:04:05.999999999Z0700", "2006-01-02T15:04Z07:00", time.DateOnly} {
		if err != nil {
			instant, err = time.Parse(layout, text)
		}
	}
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04", "2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if err != nil {
			instant, err = time.ParseInLocation(layout, text, zone)
		}
	}
	if err != nil || !fieldHoldsYear(instant) {
		return value, false
	}
	return DateTimeValue(instant.UTC().Format(time.RFC3339)), true
}

func pageClock(text string) (time.Time, bool) {
	text = strings.ToUpper(strings.ReplaceAll(text, "\u202f", " "))
	for _, layout := range []string{time.TimeOnly, "15:04", "3:04 PM", "3:04:05 PM"} {
		if clock, err := time.Parse(layout, strings.TrimSuffix(text, "Z")); err == nil {
			return clock, true
		}
	}
	return time.Time{}, false
}
