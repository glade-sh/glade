package vm

import (
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDateMapKeyRoundTripAndDatetimeOverload(t *testing.T) {
	machine := New(nil)
	for _, tc := range []struct {
		seconds int64
		want    string
	}{
		{0, "2026-12-02T00:00:00Z"},
		{45296, "2026-12-02T12:34:56Z"},
	} {
		date := vmValueFromStorage(storage.Value{
			Kind: storage.ValueDate, String: "2026-12-02", Integer: tc.seconds,
		})
		key := mapKey(date)
		decoded := valueFromMapKey(key)
		day, err := platformScalarText(decoded, "Date")
		if err != nil || day != "2026-12-02" || mapKey(decoded) != key {
			t.Errorf("Date key %q decoded as %q (%v)", key, day, err)
		}
		entries := Map()
		entries.Coll.GetMap()[key] = String("value")
		if !machine.mapEntriesAssignable("Map<Datetime,String>", entries) {
			t.Errorf("Date key %q was rejected by Datetime overload resolution", key)
		}
		got, err := machine.coerceAssignable("Datetime", decoded)
		if err != nil {
			t.Fatal(err)
		}
		instant, err := parsePlatformDatetime(got)
		if err != nil || instant.Format(time.RFC3339Nano) != tc.want {
			t.Errorf("Date key %q coerced to %v (%v), want %s", key, got, err, tc.want)
		}
	}
}
