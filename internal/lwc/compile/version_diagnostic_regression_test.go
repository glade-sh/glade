package compile

import (
	"fmt"
	"testing"
)

func TestLWCSourceVersionUncapturedDiagnostics(t *testing.T) {
	for _, raw := range []string{"bad", "vbad", "68.x", "69.0", "v69.0", "999.0"} {
		t.Run(raw, func(t *testing.T) {
			_, got := resolveLWCSourceAPIVersion(raw)
			want := fmt.Sprintf("unsupported LWC source API version %q; supported versions: 49.0 through 68.0", raw)
			if got == nil || got.Error() != want {
				t.Fatalf("diagnostic = %v; want %q", got, want)
			}
		})
	}
}
