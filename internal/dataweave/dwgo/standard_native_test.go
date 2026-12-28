package dwgo

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Replay the same source at each resource and caller API. Compare writer
// output byte for byte, including the final newline.
func TestDataWeaveModuleAndWriterRows(t *testing.T) {
	const dir = "testdata/standard"
	rows, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	scripts, err := filepath.Glob(filepath.Join(dir, "*.dwl"))
	if err != nil || len(scripts) == 0 {
		t.Fatalf("scripts: %v (%v)", scripts, err)
	}
	wantRows := map[string]bool{}
	for _, script := range scripts {
		for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
			wantRows[strings.TrimSuffix(filepath.Base(script), ".dwl")+"/"+api] = true
		}
	}
	for i, line := range strings.Split(strings.TrimSuffix(string(rows), "\n"), "\n")[1:] {
		cols := strings.Split(line, "\t")
		if len(cols) != 4 || cols[2] != "anonymous" {
			t.Fatalf("invalid row %d", i+2)
		}
		id := cols[0] + "/" + cols[1]
		if !wantRows[id] {
			t.Fatalf("unexpected row %q", id)
		}
		delete(wantRows, id)
		t.Run(id, func(t *testing.T) {
			script := cols[0] + ".dwl"
			if cols[0] == "mime" && cols[1] == "50.0" {
				script = "mime-import.txt"
			}
			src, err := os.ReadFile(filepath.Join(dir, script))
			if err != nil {
				t.Fatal(err)
			}
			got, err := Execute(t.Context(), dataweave.Request{Source: string(src), APIVersion: cols[1]})

			var want string
			if err := json.Unmarshal([]byte(cols[3]), &want); err != nil {
				t.Fatal(err)
			}
			if message, failed := strings.CutPrefix(want, "!!System.TypeException "); failed {
				var engine *dataweave.EngineError
				if !errors.As(err, &engine) || engine.Unsupported || engine.Type != "System.TypeException" || engine.Message != message {
					t.Fatalf("NATIVE org.tsv:%d: got %v, want TypeException %s", i+2, err, message)
				}
				return
			}
			if message, failed := strings.CutPrefix(want, "!!System.DataWeaveScriptException "); failed {
				var engine *dataweave.EngineError
				if !errors.As(err, &engine) || engine.Unsupported || engine.Message != message {
					t.Fatalf("NATIVE org.tsv:%d: got %v, want %s", i+2, err, message)
				}
				return
			}
			if err != nil {
				t.Fatalf("NATIVE org.tsv:%d: %v", i+2, err)
			}
			if string(got.Data) != want {
				t.Errorf("NATIVE org.tsv:%d: got %q, want %q", i+2, got.Data, want)
			}
		})
	}
	if len(wantRows) != 0 {
		t.Fatalf("missing observations: %v", wantRows)
	}
}

func TestDataWeaveModuleVersionDiagnostics(t *testing.T) {
	const dir = "testdata/standard"
	body, err := os.ReadFile(dir + "/deploy.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(body)), "\n")[1:]
	if len(rows) != 16 {
		t.Fatalf("got %d deployment failures", len(rows))
	}
	for _, line := range rows {
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			t.Fatal(line)
		}
		t.Run(f[0]+"/"+f[1], func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join(dir, f[0]+".txt"))
			if err != nil {
				t.Fatal(err)
			}
			_, err = Execute(t.Context(), dataweave.Request{Source: string(src), APIVersion: f[1]})
			var engine *dataweave.EngineError
			if !errors.As(err, &engine) || engine.Phase != "compile" || engine.Unsupported || !strings.Contains(engine.Message, f[3]) {
				t.Errorf("got %v, want native compile error %q", err, f[3])
			}
		})
	}
}

// Local controls for paths outside the native corpus. A missing capability
// must escape try instead of being mistaken for a script failure.
func TestStandardLibraryBoundaries(t *testing.T) {
	for _, tc := range []struct{ header, body string }{
		{"import * from dw::core::URL", `parseURI("a b")`},
		{"import * from dw::core::URL", `compose(["a"],["b"])`},
		{"import * from dw::core::Numbers", "toHex(1.75)"},
		{"import * from dw::util::Math", "sqrt(-1)"},
		{"import * from dw::util::Math", "decimalPow(7,1000000)"},
		{"import * from dw::util::Diff", "diff({}, {}, {})"},
		{"import * from dw::core::Dates", "missingDateFunction()"},
		{"import unsupportedExport from dw::core::Dates", "unsupportedExport()"},
	} {
		_, err := runCoreSpec(tc.header+"\nimport try from dw::Runtime", "try(() -> "+tc.body+")")
		var engine *dataweave.EngineError
		if !errors.As(err, &engine) || !engine.Unsupported {
			t.Errorf("%s: got %v, want an explicit gap", tc.body, err)
		}
	}
	for _, tc := range []struct{ header, body, want string }{
		{"import dw::core::Numbers as Radix", "Radix::fromHex(\"10\")", "16"},
		{"import toBinary as binaryText from dw::core::Numbers", "binaryText(6)", `"110"`},
		{"import * from dw::core::Numbers\nfun toHex(n) = n+1", "toHex(1)", "2"},
		{"", "dw::core::Numbers::toBinary(0)", `"0"`},
	} {
		result, err := runCoreSpec(tc.header, tc.body)
		if err != nil || string(result.Data) != tc.want {
			t.Errorf("%s: got %q, %v, want %q", tc.body, result.Data, err, tc.want)
		}
	}
}

// NATIVE writer_values/org.tsv:26-45. Only LF starts a new diagnostic
// line. Bare CR and the CR in a pair remain in the source snippet.
func TestWriterDiagnosticLineEndings(t *testing.T) {
	for _, tc := range []struct{ mime, body, snippet, column string }{
		{"application/apex", "{a:1}", "4| {a:1}", "37"},
		{"application/x-ndjson", "[]", "2| output application/x-ndjson", "16"},
		{"application/ndjson", "[]", "2| output application/ndjson", "16"},
	} {
		t.Run(tc.mime, func(t *testing.T) {
			var lf string
			for _, sep := range []string{"\n", "\r\n", "\r"} {
				src := strings.Join([]string{"%dw 2.0", "output " + tc.mime, "---", tc.body}, sep)
				_, err := Execute(t.Context(), dataweave.Request{Source: src, APIVersion: "68.0"})
				var diag *dataweave.EngineError
				if !errors.As(err, &diag) || diag.Unsupported || diag.Phase != "execute" {
					t.Fatalf("line break %q: %v", sep, err)
				}
				if sep == "\n" {
					lf = diag.Message
					if !strings.Contains(lf, tc.snippet) {
						t.Fatal(lf)
					}
					continue
				}
				want := lf
				if sep == "\r" {
					snippet := "1| " + src
					padding := 8
					if tc.mime == "application/apex" {
						padding = 36
					}
					want = strings.ReplaceAll(lf, tc.snippet+"\n", snippet+"\n"+strings.Repeat(" ", padding))
					want = want[:strings.LastIndex(want, "(line: ")] + "(line: 1, column: " + tc.column + ")"
				} else if tc.mime != "application/apex" {
					want = strings.ReplaceAll(lf, tc.snippet+"\n", tc.snippet+"\r\n")
				}
				if diag.Message != want {
					t.Errorf("line break %q: got %q, want %q", sep, diag.Message, want)
				}
			}
		})
	}
}
