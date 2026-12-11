package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/testreport"
)

type whitespaceResultRow struct {
	ClassName  string
	MethodName string
	Status     testreport.Status
	Problem    *testreport.Problem
}

func TestNamedFailureWhitespaceAndStoppedWatchNative(t *testing.T) {
	dir := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_named_failure_whitespace")
	body, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			for _, name := range []string{"GwWhitespace", "GwSetup", "GwTrigger"} {
				typ, folder, extension, componentAPI := "ApexClass", "classes", ".cls", api
				destName := name + strconv.Itoa(version)
				if name == "GwTrigger" {
					typ, folder, extension, componentAPI, destName = "ApexTrigger", "triggers", ".trigger", "50.0", name
				}
				src, err := os.ReadFile(filepath.Join(dir, "templates", name+extension))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", folder, destName+extension)
				writeTestFile(t, path, strings.Replace(string(src), "class "+name+" {", "class "+destName+" {", 1))
				writeTestFile(t, path+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", typ, componentAPI, typ))
			}
			gen, err := loadTestIndexWithPerfPhasesContext(context.Background(), root, false, false)
			if err != nil {
				t.Fatal(err)
			}
			run := apextest.Run(gen.Index, apextest.Options{NoDiskCache: true, Parallelism: 1})
			complete, err := json.Marshal(testJSONEnvelope(run, "", ""))
			if err != nil {
				t.Fatal(err)
			}
			var completed struct{ Tests []whitespaceResultRow }
			if err := json.Unmarshal(complete, &completed); err != nil {
				t.Fatal(err)
			}
			check := func(route string, rows []whitespaceResultRow) {
				t.Helper()
				actual := map[string]whitespaceResultRow{}
				for _, r := range rows {
					key := r.ClassName + "." + r.MethodName
					if _, ok := actual[key]; ok {
						t.Fatalf("%s has duplicate row %s", route, key)
					}
					actual[key] = r
				}
				n := 0
				for i, line := range lines[1:] {
					cols := strings.Split(line, "\t")
					if len(cols) != 6 {
						t.Fatalf("org.tsv:%d invalid row", i+2)
					}
					if cols[0] != api {
						continue
					}
					n++
					id := cols[2] + "." + cols[3]
					ref := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", id, "internal/apextest/testdata/conformance/g2p_named_failure_whitespace", i+2, cols[1], api)
					r, ok := actual[id]
					if !ok {
						t.Errorf("%s %s missing", ref, route)
						continue
					}
					delete(actual, id)
					var native *string
					if err := json.Unmarshal([]byte(cols[5]), &native); err != nil {
						t.Fatal(err)
					}
					if cols[4] == "Pass" {
						if r.Status != testreport.StatusPass || r.Problem != nil || native == nil || *native != "" {
							t.Errorf("%s %s unexpected pass row %+v", ref, route, r)
						}
						continue
					}
					if native == nil || r.Status != testreport.StatusFail || r.Problem == nil {
						t.Errorf("%s %s expected failure, got %+v", ref, route, r)
						continue
					}
					typ, msg, _ := strings.Cut(*native, ":")
					msg = strings.TrimPrefix(msg, " ")
					// Stopped events preserve the full result message.
					if route == "watch.stopped" {
						switch r.MethodName {
						case "longFailure":
							msg = "Assertion Failed: " + strings.Repeat("x", 3957) + " " + strings.Repeat("y", 123)
						case "mixedTail":
							msg += " \t  \t"
						case "tabAtEnd":
							msg += "  \t"
						}
					}
					if r.Problem.Type != typ || r.Problem.Message != msg {
						t.Errorf("%s %s got %s %q, want %s %q", ref, route, r.Problem.Type, r.Problem.Message, typ, msg)
					}
				}
				if n != 11 || len(actual) != 0 {
					t.Errorf("%s incomplete comparison (%d native rows, %d extra Glade rows)", route, n, len(actual))
				}
			}
			check("test --json", completed.Tests)

			// The interrupted run has completed cases and a final cancelled case.
			run.Suites = append(run.Suites, testreport.Suite{Name: "Interrupted", Cases: []testreport.Case{{
				ClassName: "Interrupted", MethodName: "pending", Status: testreport.StatusUnsupported, Reason: testreport.ReasonCancelled,
			}}})
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			var events bytes.Buffer
			_, err = finishStoppedWatchTests(ctx, watchRunResult{RunID: 1, Result: run}, &events)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("stopped run: %v", err)
			}
			var stopped struct {
				Event string
				Tests []whitespaceResultRow
			}
			decoder := json.NewDecoder(&events)
			for decoder.More() {
				if err := decoder.Decode(&stopped); err != nil {
					t.Fatal(err)
				}
			}
			if stopped.Event != "watch.stopped" {
				t.Fatalf("last event %q", stopped.Event)
			}
			if len(stopped.Tests) == 0 {
				t.Fatal("watch.stopped has no cases")
			}
			last := len(stopped.Tests) - 1
			if stopped.Tests[last].ClassName != "Interrupted" || stopped.Tests[last].Status != testreport.StatusUnsupported {
				t.Fatalf("missing interrupted case in watch.stopped")
			}
			check("watch.stopped", stopped.Tests[:last])
		})
	}
}
