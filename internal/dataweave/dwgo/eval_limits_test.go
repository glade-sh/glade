package dwgo

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Scale up the JSON array and numeric range examples from the DataWeave
// JSON format and range selector documentation.
func TestEvaluationAllowsLargeCollections(t *testing.T) {
	t.Run("JSON array", func(t *testing.T) {
		payload := "[" + strings.Repeat("1,", 100_000) + "2]"
		result, err := Execute(t.Context(), dataweave.Request{
			Source: "output application/json indent=false\n---\npayload",
			Inputs: map[string]dataweave.Input{
				"payload": {MIMEType: "application/json", Data: []byte(payload)},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if string(result.Data) != payload {
			t.Fatalf("array round trip returned %d bytes, want %d bytes with the original values", len(result.Data), len(payload))
		}
	})
	t.Run("numeric range", func(t *testing.T) {
		result, err := Execute(t.Context(), dataweave.Request{
			Source: "output application/json indent=false\n---\n(0 to 100000)[-1]",
		})
		if err != nil || string(result.Data) != "100000" {
			t.Fatalf("last value = %s, %v; want 100000", result.Data, err)
		}
	})
}

func TestEvaluationEliminatesSelfTailCalls(t *testing.T) {
	for _, tc := range []struct{ name, body, call, want string }{
		{"sum in else", "if (n <= 0) acc else s(n - 1, acc + n)", "s(100000)", "5000050000"},
		{"sum in if", "if (n > 0) s(n - 1, acc + n) else acc", "s(100000, 3)", "5000050003"},
		{"default per call", "if (n <= 0) acc else s(n - 1)", "s(100000, 3)", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Execute(t.Context(), dataweave.Request{
				Source: "%dw 2.0\noutput application/json indent=false\nfun s(n, acc = 0) = " + tc.body + "\n---\n" + tc.call,
			})
			if err != nil || string(result.Data) != tc.want {
				t.Fatalf("sum = %s, %v; want %s", result.Data, err, tc.want)
			}
		})
	}
}

func TestEvaluationBoundsTailRecursion(t *testing.T) {
	const source = "fun loop(n) = if (n < 0) n else loop(n)\n---\nloop(1)"
	_, err := Execute(t.Context(), dataweave.Request{Source: source})
	var diagnostic *dataweave.EngineError
	if !errors.As(err, &diagnostic) || diagnostic.Phase != "execute" ||
		!strings.Contains(diagnostic.Message, "evaluation work limit exceeded") {
		t.Fatalf("runaway tail recursion error = %v, want execution work-limit error", err)
	}
}
