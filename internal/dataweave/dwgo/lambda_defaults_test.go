package dwgo

import (
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestParameterDefaultValues(t *testing.T) {
	for _, tc := range []struct {
		name, source, want string
	}{
		{"reduce seeds the accumulator from its default", `[1,2,3] reduce ((item, acc = 10) -> acc + item)`, `16`},
		{"reduce without a default seeds from the first item", `[1,2,3] reduce ((item, acc) -> acc + item)`, `6`},
		{"empty reduce returns the accumulator default", `[] reduce ((item, acc = 0) -> acc + item)`, `0`},
		{"empty reduce without a default is null", `[] reduce ((item, acc) -> acc + item)`, `null`},
		{"object accumulator default", `["a","b"] reduce ((item, acc = {}) -> acc ++ {(item): true})`, `{"a": true,"b": true}`},
		{"typed parameters with a default", `[1,2] reduce ((item: Number, acc: Array = []) -> acc ++ [item * 2])`, `[2,4]`},
		{"default containing a call and nested brackets", `[1] reduce ((item, acc = sizeOf([1, (2)])) -> acc + item)`, `3`},
		{"prefix reduce call", `reduce([1,2,3], (item, acc = 10) -> acc + item)`, `16`},
		{"text reduce seeds from the default", `"abc" reduce ((ch, acc = ">") -> acc ++ ch)`, `">abc"`},
		{"empty text reduce returns the default", `"" reduce ((ch, acc = 7) -> acc)`, `7`},
		{"declared function default", "fun add(a, b = 2) = a + b\n---\n[add(1), add(1, 5)]", `[3,6]`},
		{"local function default", "do {\n fun twice(a, b: Number = 2) = a * b\n ---\n twice(4)\n}", `8`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "%dw 2.0\noutput application/json indent=false\n"
			if tc.source[0] == 'f' {
				source += tc.source
			} else {
				source += "---\n" + tc.source
			}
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

func TestParameterDefaultsKeepRequiredArity(t *testing.T) {
	const source = "%dw 2.0\noutput application/json\nfun add(a, b = 2) = a + b\n---\nadd()"
	if _, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: "68.0"}); err == nil {
		t.Fatal("calling a function without its required parameter succeeded")
	}
}
