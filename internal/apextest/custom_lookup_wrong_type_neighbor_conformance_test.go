package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestCustomLookupWrongTypeNeighborNativeConformance(t *testing.T) {
	runDMLEdgesNeighborNativeConformance(t, "testdata/conformance/custom_lookup_missing_insert/neighbor-g5-11", contactLookupNeighborFixture+"/project", func(t *testing.T, observations []string) string {
		if len(observations) != 4 {
			t.Fatalf("expected two pairs of reference and error observations, got %q", observations)
		}
		for i := 0; i < len(observations); i += 2 {
			reference, ok := strings.CutPrefix(observations[i], "reference:")
			if !ok || storage.ValidateID(storage.ID(reference)) != nil {
				t.Fatalf("invalid source reference observation %q", observations[i])
			}
			// Use the source ID to correlate each diagnostic with its input. The
			// diagnostic preserves the observed width, including a 15-char failure.
			observations[i] = "reference:[ID18]"
			observations[i+1] = maskDMLNeighborID(observations[i+1], storage.ID18(reference))
		}
		return strings.Join(observations, "; ")
	})
}
