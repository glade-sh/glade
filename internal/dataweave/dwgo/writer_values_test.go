package dwgo

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestWriterValuesNative(t *testing.T) {
	const dir = "testdata/writer_values/"
	read := func(name string) []string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:]
	}
	cases := make(map[string]string)
	for _, line := range read("cases.tsv") {
		f := strings.Split(line, "\t")
		var src string
		if len(f) != 3 || f[1] != "anonymous" || json.Unmarshal([]byte(f[2]), &src) != nil {
			t.Fatal(line)
		}
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			cases[f[0]+"/"+api] = src
		}
	}
	if len(cases) != 44 {
		t.Fatalf("got %d expected observations", len(cases))
	}
	for i, line := range read("org.tsv") {
		f := strings.Split(line, "\t")
		var want string
		if len(f) != 4 || f[2] != "anonymous" || json.Unmarshal([]byte(f[3]), &want) != nil {
			t.Fatal(line)
		}
		key := f[0] + "/" + f[1]
		src, ok := cases[key]
		if !ok {
			t.Fatal(key)
		}
		delete(cases, key)
		t.Run(key, func(t *testing.T) {
			got, err := Execute(t.Context(), dataweave.Request{Source: src, APIVersion: f[1]})
			if message, failed := strings.CutPrefix(want, "!!System.DataWeaveScriptException "); failed {
				var engine *dataweave.EngineError
				if !errors.As(err, &engine) || engine.Unsupported || engine.Phase != "execute" || engine.Message != message {
					t.Fatalf("NATIVE writer_values/org.tsv:%d: got %v, want %q", i+2, err, message)
				}
			} else if err != nil || string(got.Data) != want {
				t.Fatalf("NATIVE writer_values/org.tsv:%d: got %q (%v), want %q", i+2, got.Data, err, want)
			}
		})
	}
	if len(cases) != 0 {
		t.Fatalf("%d observations missing", len(cases))
	}
}

func TestDWLiteralRoundTrip(t *testing.T) {
	const body = `{"\$(1)": ["\$(1 + 2)", "\\\$(2)", "\$name", "plain"]}`
	encoded, err := Execute(t.Context(), dataweave.Request{Source: "output application/dw\n---\n" + body})
	if err != nil {
		t.Fatal(err)
	}
	got, err := dwRun(t, string(encoded.Data))
	if err != nil || got != `{"$(1)": ["$(1 + 2)","\\$(2)","$name","plain"]}` {
		t.Fatalf("DW reader returned %q (%v)", got, err)
	}
}
