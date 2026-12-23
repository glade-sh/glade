package apextest

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestGridAPI67PermissionInventoryNativeConformance(t *testing.T) {
	// Native archived-grid chunk 10, fixture-418450f2cfca9a7d1a7d, API 67.0.
	// Counts from two captures of 2026-12-21: PermissionsShowPlannedRoute is gone.
	// The native log collector repeats the same two lines. The digest in each
	// expected line covers the complete sorted list of enabled permissions.
	classes := tier2ProbeClasses(t, "testdata/conformance/profile_permissions_system_administrator/grid_api67")
	lines, problem := runTier2SavedProbe(t, "67.0", classes, "VersionProbe4f6d57e5c44d", "probe")
	if problem != nil {
		t.Fatalf("permission inventory query failed: %v", problem)
	}
	want := []string{
		"R5|profile|name=System Administrator|count=428|nullCount=0|trues=d550c7cde6c4075edcae951da964e8b9c995e11cfdf2d36dc2803580d70c26e9",
		"R5|permset|owned=true|count=429|nullCount=1|trues=e5cd07238bf1bfb6fb6361983dd45daa936beb53b4c6af22fb3091f67a08899a",
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d inventory lines, want %d", len(lines), len(want))
	}
	for i, line := range lines {
		header, enabled, ok := strings.Cut(line, "|trues=")
		if !ok {
			t.Errorf("inventory line %d lacks enabled permissions", i+1)
			continue
		}
		got := fmt.Sprintf("%s|trues=%x", header, sha256.Sum256([]byte(enabled)))
		if got != want[i] {
			t.Errorf("inventory line %d = %s, native = %s", i+1, got, want[i])
		}
	}
}
