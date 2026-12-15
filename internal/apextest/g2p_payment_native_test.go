package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PPaymentNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_payment"
	load := func(file string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	rows := func(file string) [][]string {
		t.Helper()
		r := csv.NewReader(strings.NewReader(load(file)))
		r.Comma = '\t'
		result, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return result[1:]
	}
	shape := nativeBoundaryMetadata{scratchDefinition: load("scratch-def.json")}
	fixtures := map[string][]string{}
	for _, sample := range rows("cases.tsv") {
		fixtures[sample[0]] = sample
	}
	seen := map[string]bool{}
	native := rows("org.tsv")
	if len(fixtures) != 21 || len(native) != 19*len(fixtures) {
		t.Fatalf("expected 21 fixtures and 399 native observations, got %d and %d", len(fixtures), len(native))
	}
	for _, row := range native {
		key := row[0] + "/" + row[1]
		if seen[key] {
			t.Fatal("duplicate native row", key)
		}
		seen[key] = true
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, nil, nil, nil, shape)
			org := orgFromIndexLazy(index)
			org.APIVersion = api
			// execute creates a fresh machine and org for every anonymous transaction.
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			for i, row := range native {
				if row[1] != api {
					continue
				}
				id, route, outcome, detail := row[0], row[2], row[3], row[4]
				t.Run(id, func(t *testing.T) {
					t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", id, dir, i+2, route, api)
					fixture, ok := fixtures[id]
					if !ok || fixture[2] != route {
						t.Fatalf("unknown case or route: %v", row)
					}
					source := load(fixture[3])
					compile := func(ds []diagnostic.Diagnostic) bool {
						t.Helper()
						var messages []string
						for _, d := range ds {
							if d.Severity == diagnostic.Error {
								msg := d.NativeMessage
								if msg == "" {
									msg = d.Message
								}
								messages = append(messages, msg)
							}
						}
						if outcome == "compile" {
							if len(messages) == 0 || strings.Join(messages, "\n") != detail {
								t.Fatalf("native diagnostic %q; Glade %q", detail, messages)
							}
							return false
						}
						if len(messages) != 0 {
							t.Fatalf("native compiled; Glade %q", messages)
						}
						return true
					}
					gotOutcome, gotDetail := "pass", ""
					switch route {
					case "anonymous":
						prepared := innerShapePrepareAnonymous(t, api, index, source)
						if !compile(prepared.diagnostics) {
							return
						}
						program, err := vm.CompileAnonymousWithOptions(prepared.body, vm.CompileOptions{
							APIVersion: api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(prepared.merged, prepared.body, api),
						})
						if err != nil {
							t.Fatal(err)
						}
						if _, err := runner.execute(program); err != nil {
							var e *vm.RuntimeError
							if !errors.As(err, &e) {
								t.Fatal(err)
							}
							gotOutcome, gotDetail = "exception", e.Type+": "+e.ExceptionMessage()
						}
					case "istest":
						class := "G2P015Pay"
						for _, word := range strings.Split(id, "_") {
							class += strings.ToUpper(word[:1]) + word[1:]
						}
						class += strings.TrimSuffix(api, ".0")
						source = strings.Replace(source, "class CLASS", "class "+class, 1)
						index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: source}, nil, nil, shape)
						if index.HasErrors() {
							t.Fatalf("invalid class source: %v", index.Diagnostics)
						}
						if !compile(sema.Analyze(index).Diagnostics) {
							return
						}
						run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
						summary := run.Summary()
						if summary.Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
							t.Fatal(summary)
						}
						if p := run.Suites[0].Cases[0].Problem; p != nil {
							gotOutcome, gotDetail = "exception", p.Type+": "+p.NativeResultMessage()
						} else if summary.Passed != 1 {
							t.Fatalf("class did not pass: %+v", summary)
						}
					default:
						t.Fatalf("unexpected route %q", route)
					}
					if outcome != gotOutcome || detail != gotDetail {
						t.Fatalf("native %s %q; Glade %s %q", outcome, detail, gotOutcome, gotDetail)
					}
				})
			}
		})
	}
	t.Run("matrix", func(t *testing.T) {
		for id := range fixtures {
			for api := 50; api <= 68; api++ {
				if !seen[fmt.Sprintf("%s/%d.0", id, api)] {
					t.Errorf("missing native row for %s at %d.0", id, api)
				}
			}
		}
	})
}
