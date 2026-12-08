package testreport

import (
	"strings"
	"testing"
)

// Native named test results hold at most 4000 characters of
// "<exception type>: <message>". A System.AssertException result keeps 3976
// message characters, and a cut that ends on a space loses that trailing
// space too (grid captures at API 50.0 through 68.0: 80 rows at 3976 and an
// approval-process probe at 3975 whose next character was a space).
func TestNativeResultMessageKeepsNativeLength(t *testing.T) {
	const assertType = "System.AssertException"
	head := "Assertion Failed: " + strings.Repeat("x", 3976-len("Assertion Failed: ")-len("First exception"))
	compileDiagnostics := strings.Repeat("Variable does not exist\n", 180) + "Final diagnostic"
	cases := []struct {
		name, typ, message, want string
	}{
		{"exact fit", assertType, head + "First exception", head + "First exception"},
		{"cut mid word", assertType, head + "First exception on row 0", head + "First exception"},
		{"cut before space", assertType, head + "First exceptio on row 0", head + "First exceptio"},
		{"short keeps trailing trim", assertType, "short  ", "short"},
		{"compile diagnostics remain complete", "CompileError", compileDiagnostics, compileDiagnostics},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			problem := &Problem{Type: tc.typ, Message: tc.message}
			if got := problem.NativeResultMessage(); got != tc.want {
				t.Fatalf("NativeResultMessage() length %d, want %d; tail %q", len(got), len(tc.want), tail(got))
			}
			// Reports keep the full text: only trailing spaces go.
			if got, want := problem.ResultMessage(), strings.TrimRight(tc.message, " "); got != want {
				t.Fatalf("ResultMessage() length %d, want the full %d", len(got), len(want))
			}
			if problem.Message != tc.message {
				t.Fatalf("the raw message changed")
			}
		})
	}
}

func tail(s string) string {
	if len(s) > 40 {
		return s[len(s)-40:]
	}
	return s
}
