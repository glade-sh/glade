package dwgo

import (
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Keep the existing JSON and language behavior. An unsupported writer or
// an unresolved export must return an error without crashing the worker.
func TestResourceErrorAndLiteralControls(t *testing.T) {
	for _, src := range []string{
		"%dw 2.0\routput application/x-ndjson\r---\r[]\r",
		"%dw 2.0\routput application/ndjson\r---\r[]\r",
		"import * from dw::util::Math\noutput application/json\n---\nif (true) 0 else exp(1)",
		"import * from dw::module::Mime\noutput application/json\n---\nif (true) 0 else fromString(\"text/plain\")",
	} {
		if got, err := Execute(t.Context(), dataweave.Request{Source: src, APIVersion: "50.0"}); err == nil || len(got.Data) != 0 {
			t.Errorf("expected a failed transformation, got %s %v", got.Data, err)
		}
	}
	for _, tc := range []struct{ expr, want string }{
		{`["\$(1 + 2)", "$(1 + 2)", " a\n  b"]`, `["$(1 + 2)","3"," a\n  b"]`},
		{`[1000, 1+2, 1/4]`, `[1000,3,0.25]`},
		{`do {fun exp(x) = x + 1 --- exp(2)}`, "3"},
	} {
		if got, err := dwRun(t, tc.expr); err != nil || got != tc.want {
			t.Errorf("%s = %s (%v), want %s", tc.expr, got, err, tc.want)
		}
	}
}
