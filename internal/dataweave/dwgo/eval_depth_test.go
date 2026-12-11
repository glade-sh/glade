package dwgo

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestEvaluationDepthAllowsLongExpressionsAndRecursion(t *testing.T) {
	const count = "fun count(n) = if (n <= 0) 0 else 1 + count(n - 1)\n---\n"
	for _, tc := range []struct {
		name, source, want string
	}{
		{"301-term sum", "---\n" + strings.TrimSuffix(strings.Repeat("1 + ", 301), " + "), `301`},
		{"recursion 100 calls deep", count + "count(100)", `100`},
		{"recursion 1000 calls deep", count + "count(1000)", `1000`},
		{"factorial of 100", "fun fact(n) = if (n <= 1) 1 else n * fact(n - 1)\n---\nfact(100) > 0", `true`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "%dw 2.0\noutput application/json indent=false\n" + tc.source
			result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
			if err != nil {
				t.Fatal(err)
			}
			if string(result.Data) != tc.want {
				t.Fatalf("output = %s, want %s", result.Data, tc.want)
			}
		})
	}
}

func TestEvaluationDepthStopsRunawayRecursion(t *testing.T) {
	const source = "%dw 2.0\noutput application/json\nfun loop(n) = 1 + loop(n + 1)\n---\nloop(0)"
	_, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"})
	if err == nil || !strings.Contains(err.Error(), "depth limit") {
		t.Fatalf("runaway recursion error = %v, want depth limit", err)
	}
}
