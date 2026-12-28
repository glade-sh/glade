package storage

import (
	"testing"
	"time"
)

// The names and errors are those of time.LoadLocation.
func TestLoadTimeZoneMatchesLoadLocation(t *testing.T) {
	for _, name := range []string{"America/Los_Angeles", "Europe/Berlin", "UTC", "", "Local", "GMT", "No/Such_Zone", "../etc/passwd"} {
		want, wantErr := time.LoadLocation(name)
		for range 2 {
			got, err := LoadTimeZone(name)
			if (err == nil) != (wantErr == nil) || err != nil && err.Error() != wantErr.Error() {
				t.Fatalf("%q: error %v, want %v", name, err, wantErr)
			}
			if err == nil && got.String() != want.String() {
				t.Fatalf("%q: %v, want %v", name, got, want)
			}
		}
	}
	first, _ := LoadTimeZone("America/Los_Angeles")
	allocs := testing.AllocsPerRun(50, func() {
		if again, _ := LoadTimeZone("America/Los_Angeles"); again != first {
			t.Fatal("the zone was loaded again")
		}
	})
	if allocs > 1 {
		t.Errorf("a known zone costs %.0f allocations", allocs)
	}
}
