package dwgo

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestSequenceSource(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"numeric", "[3,1,2] orderBy ($)", "[1,2,3]"},
		{"exact and stable", `[{key: 9007199254740993, id: "a"}, {key: 9007199254740992, id: "b"}, {key: 9007199254740993.0, id: "c"}] orderBy $.key map $.id`, `["b","a","c"]`},
		{"index", `["a","b","c"] orderBy (-$$)`, `["c","b","a"]`},
		{"function", `orderBy(["b","a"], (item) -> item)`, `["a","b"]`},
		{"empty", "[] orderBy missing", "[]"},
		{"null", "null orderBy missing", "null"},
		{"range", "1 to 3", "[1,2,3]"},
		{"range singleton", "3 to 3", "[3]"},
		{"arithmetic and map", "-2 + 1 to 2 * 2 - 2 map ($ + 1)", "[0,1,2,3]"},
		{"range selector", `(["b","c","a"] orderBy $)[-1 to 0]`, `["c","b","a"]`},
		{"selector endpoints", `["a","b","c"][1 - 1 to null default 1]`, `["a","b"]`},
		{"conditional selector endpoint", `["a","b","c"][if (true) 0 else 1 to 1]`, `["a","b"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Execute(t.Context(), dataweave.Request{
				Source: "output application/json indent=false\n---\n" + tc.source,
			})
			if err != nil || string(result.Data) != tc.want {
				t.Fatalf("%s = %s, %v; want %s", tc.source, result.Data, err, tc.want)
			}
		})
	}
}

func TestSequenceErrors(t *testing.T) {
	for _, tc := range []struct{ source, diagnostic string }{
		{"42 orderBy $", "expects an array"},
		{`[1,"2"] orderBy $`, "same type"},
		{"[1] orderBy [$]", "Number or String"},
		{"[1] orderBy missing", "missing"},
		{"0 to 500000", "collection limit"},
		{"-9223372036854775808 to 9223372036854775807", "collection limit"},
		{"1.5 to 3", "must be an integer"},
		{"null to 3", "expects Number"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			_, err := Execute(t.Context(), dataweave.Request{Source: tc.source})
			var d *dataweave.EngineError
			if !errors.As(err, &d) || d.Phase != "execute" || !strings.Contains(d.Message, tc.diagnostic) {
				t.Fatalf("error = %v; want execute diagnostic containing %q", err, tc.diagnostic)
			}
		})
	}
}

func TestSequenceMetadataDeclarationLanguageLevel(t *testing.T) {
	const source = `%dw 2.8
@Metadata(key="tag")
annotation Tag(value: String)
---
"owned"`
	for _, api := range []string{"61.0", "62.0"} {
		t.Run(api, func(t *testing.T) {
			result, err := Execute(t.Context(), dataweave.Request{Source: source, APIVersion: api})
			if api == "61.0" {
				var d *dataweave.EngineError
				if !errors.As(err, &d) || d.Phase != "compile" || !strings.Contains(d.Message, "Metadata") {
					t.Fatalf("error = %v; want metadata declaration compile diagnostic", err)
				}
				return
			}
			if err != nil || string(result.Data) != `"owned"` {
				t.Fatalf("result = %s, %v", result.Data, err)
			}
		})
	}
	const plain = "%dw 2.5\n@Deprecated()\nfun old() = 1\n---\nold()"
	if _, err := Execute(t.Context(), dataweave.Request{Source: plain, APIVersion: "61.0"}); err != nil {
		t.Fatalf("ordinary declaration decoration rejected: %v", err)
	}
}
