package storage

import (
	"testing"
	"time"
)

func TestPageTimeValue(t *testing.T) {
	zone := time.FixedZone("west", -8*3600)
	for _, tc := range []struct {
		kind       FieldType
		text, want string
	}{
		{FieldDateTime, "2026-12-28T10:11:12.345Z", "2026-12-28T10:11:12Z"}, {FieldDateTime, "2026-12-28T10:11:12.000+0000", "2026-12-28T10:11:12Z"},
		{FieldDateTime, "2026-12-28T10:11+02:00", "2026-12-28T08:11:00Z"}, {FieldDateTime, " 2026-12-28T10:11 ", "2026-12-28T18:11:00Z"},
		{FieldDateTime, "2026-12-28T10:11:12", "2026-12-28T18:11:12Z"}, {FieldDateTime, "2026-12-28 10:11", "2026-12-28T18:11:00Z"},
		{FieldDateTime, "2026-12-28", "2026-12-28T00:00:00Z"}, {FieldTime, "09:30", "09:30:00.000Z"}, {FieldTime, "9:30\u202fpm", "21:30:00.000Z"},
		{FieldTime, "10:11:12.345", "10:11:12.345Z"}, {FieldTime, "10:11:12.000Z", "10:11:12.000Z"},
		{FieldDateTime, "12/28/2026, 9:30 AM", ""}, {FieldDateTime, "Dec 28, 2026", ""}, {FieldDateTime, "2026-02-30T10:11", ""}, {FieldDateTime, "1600-01-01T00:00", ""},
		{FieldTime, "25:00", ""}, {FieldTime, "soon", ""},
	} {
		value, ok := PageTimeValue(Field{Type: tc.kind}, tc.text, zone)
		if ok != (tc.want != "") || value.String != tc.want {
			t.Errorf("%s %q = %+v, %t, want %q", tc.kind, tc.text, value, ok, tc.want)
		}
	}
	for _, kind := range []FieldType{FieldDateTime, FieldTime} {
		if value, ok := PageTimeValue(Field{Type: kind}, " ", zone); !ok || value.Kind != ValueNull {
			t.Errorf("empty %s = %+v, %t", kind, value, ok)
		}
	}
}
