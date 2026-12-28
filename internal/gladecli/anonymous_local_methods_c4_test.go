package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The rows in ../apextest/testdata/conformance/anonymous_local_methods_c4
// (captured with Salesforce executeAnonymous at APIs 50.0 through 68.0): anonymous blocks
// that declare methods (static, void, returning, overloaded, recursive,
// forward-referenced, with modifiers, reading and writing top-level
// variables, beside a local class) and call them. DEBUG rows list the CAP|lm|
// debug values in order; COMPILE rows give the native line, column and text.
func TestAnonymousLocalMethodsC4OrgRows(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "anonymous_local_methods_c4")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*25 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	for _, row := range rows[1:] {
		api, name, outcome := row[0], row[1], row[2]
		t.Run(api+"/"+name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(dir, "anon", "lm_"+name+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			if err := os.MkdirAll(filepath.Join(root, "force-app"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"exec", "--project", root, "--json", string(source)}, &stdout, &stderr)
			kind, detail, _ := strings.Cut(outcome, "|")
			switch kind {
			case "DEBUG":
				if code != 0 {
					t.Fatalf("native %s; Glade code=%d stderr=%s", outcome, code, stderr.String())
				}
				var envelope struct {
					Data struct {
						Debug []string `json:"debug"`
					} `json:"data"`
				}
				if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
					t.Fatalf("%v: %s", err, stdout.String())
				}
				var got []string
				for _, line := range envelope.Data.Debug {
					if rest, ok := strings.CutPrefix(line, "CAP|lm|"); ok {
						got = append(got, rest)
					}
				}
				encoded, _ := json.Marshal(got)
				if string(encoded) != detail {
					t.Fatalf("native %s; Glade %s", detail, encoded)
				}
			case "COMPILE":
				if code == 0 {
					t.Fatalf("native %s; Glade compiled and ran: %s", outcome, stdout.String())
				}
				parts := strings.SplitN(detail, "|", 3)
				line, _ := strconv.Atoi(parts[0])
				column, _ := strconv.Atoi(parts[1])
				analysis := sema.AnalyzeAnonymous(typesys.Index{Project: typesys.ProjectInfo{SourceAPIVersion: api}}, string(source), api)
				if len(analysis.Diagnostics) == 0 {
					t.Fatalf("native %s; Glade sema reports nothing (exec stderr %s)", outcome, stderr.String())
				}
				first := analysis.Diagnostics[0]
				if first.NativeMessage != parts[2] || first.Range == nil || first.Range.Start.Line != line || first.Range.Start.Column != column {
					t.Fatalf("native %s; Glade %+v range %+v", outcome, first, first.Range)
				}
			default:
				t.Fatalf("unknown outcome %q", outcome)
			}
		})
	}
}

func TestExecAnonymousPrefixInMethod(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":".","default":true}]}`)
	t.Chdir(root)
	for _, source := range []string{
		"void bump(List<Integer> xs) { ++xs[0]; } List<Integer> vals = new List<Integer>{1}; bump(vals); System.assertEquals(2, vals[0]);",
		"List<Integer> unused, xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);",
	} {
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), []string{"exec", "--project", root, "--json", source}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec: %d %s %s", code, stdout.String(), stderr.String())
		}
	}
}
