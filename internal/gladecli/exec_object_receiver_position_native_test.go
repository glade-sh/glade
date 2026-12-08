package gladecli

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestExecObjectReceiverPositionNativeConformance(t *testing.T) {
	for _, row := range testutil.ObjectAddDaysDiagnostics(t) {
		t.Run(row.API, func(t *testing.T) {
			t.Log(row.Citation)
			code, stderr := runNeighborAnonymous(t, row.API, testutil.ReceiverFixture, filepath.Join("08", "two-calls.anonymous.apex"), "")
			want := fmt.Sprintf("glade: GLADESEMA008: %d:%d %s\n", row.Line, row.Column, row.Problem)
			if code == 0 || stderr != want {
				t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr, want)
			}
		})
	}
}
