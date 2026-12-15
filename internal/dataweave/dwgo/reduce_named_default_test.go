package dwgo

import (
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestReduceNamedFunctionAccumulatorDefault(t *testing.T) {
	for _, tc := range []struct {
		name, header, body, want string
	}{
		{"declared function", "fun r(item, acc = 10) = acc + item", "[1,2,3] reduce r", `16`},
		{"variable lambda", "var f = (item, acc = 10) -> acc + item", "[1,2,3] reduce f", `16`},
		{"variable lambda on an empty array", "var f = (item, acc = 10) -> acc + item", "[] reduce f", `10`},
		{"declared function on text", `fun r(ch, acc = ">") = acc ++ ch`, `"ab" reduce r`, `">ab"`},
		{"declared function without a default", "fun r(item, acc) = acc + item", "[1,2,3] reduce r", `6`},
		{"infix matches prefix", "fun r(item, acc = 10) = acc + item", "[[1,2,3] reduce r, reduce([1,2,3], r)]", `[16,16]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "%dw 2.0\noutput application/json indent=false\n" + tc.header + "\n---\n" + tc.body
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
