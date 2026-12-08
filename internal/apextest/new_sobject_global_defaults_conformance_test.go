package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestNewSObjectGlobalDefaultsNativeConformance(t *testing.T) {
	const class = "DefaultMatrixNativeProbe"
	const marker = "DEFAULT_MATRIX|"
	t.Cleanup(InvalidateRuntimeCaches)
	fixture := filepath.Join("..", "vm", "testdata", "new_sobject_default_formulas")
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 65 || strings.Join(rows[0], " ") != "api context route field apexType populated literalReference referenceNull matches matches15" {
		t.Fatalf("expected the capture header and 64 observations, got %d rows", len(rows))
	}
	source, err := os.ReadFile(filepath.Join(fixture, "probe.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			classPath := filepath.Join(root, "mdapi", "classes", class+".cls")
			writeFile(t, classPath, "@IsTest private class "+class+" { @IsTest static void capture() {\n"+string(source)+"\n} }\n")
			writeFile(t, classPath+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			p.SourceAPIVersion = api
			p.Test.PermissionSets = []string{"DefaultMatrixProbe"}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			t.Run("anonymous", func(t *testing.T) {
				org := OrgFromIndex(index)
				org.APIVersion = api
				if err := ApplyConfiguredTestPermissions(&org, p); err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				assertNewSObjectGlobalDefaultRows(t, rows[1:], result.Debug, marker, api, "anonymous")
			})
			t.Run("istest", func(t *testing.T) {
				var debug []string
				run := Run(index, Options{
					SelectedClasses: []string{class},
					NoDiskCache:     true,
					Parallelism:     1,
					ProjectSnapshot: &p,
					debugSink:       func(_, _ string, lines []string) { debug = append(debug, lines...) },
				})
				if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
					raw, err := json.Marshal(run.Suites)
					if err != nil {
						t.Fatal(err)
					}
					t.Fatalf("probe did not pass: %s", raw)
				}
				assertNewSObjectGlobalDefaultRows(t, rows[1:], debug, marker, api, "istest")
			})
		})
	}
}

func assertNewSObjectGlobalDefaultRows(t *testing.T, rows [][]string, debug []string, marker, api, context string) {
	t.Helper()
	want := make(map[string]string)
	for _, row := range rows {
		if row[0] == api && row[1] == context {
			key := row[2] + "/" + row[3]
			want[key] = strings.Join(row[4:], "\t")
		}
	}
	if len(want) != 16 {
		t.Fatalf("expected 16 native observations, got %d", len(want))
	}
	for _, line := range debug {
		raw, ok := strings.CutPrefix(line, marker)
		if !ok {
			continue
		}
		var obs struct {
			Route, Field, ApexType                     string
			Populated, LiteralReference, ReferenceNull bool
			Matches                                    bool
			Matches15                                  *bool
		}
		if err := json.Unmarshal([]byte(raw), &obs); err != nil {
			t.Fatal(err)
		}
		key := obs.Route + "/" + obs.Field
		expected, ok := want[key]
		if !ok {
			continue
		}
		matches15 := "-"
		if obs.Matches15 != nil {
			matches15 = strconv.FormatBool(*obs.Matches15)
		}
		got := strings.Join([]string{obs.ApexType, strconv.FormatBool(obs.Populated),
			strconv.FormatBool(obs.LiteralReference), strconv.FormatBool(obs.ReferenceNull),
			strconv.FormatBool(obs.Matches), matches15}, "\t")
		if got != expected {
			t.Errorf("%s: Glade %q, native %q", key, got, expected)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Errorf("missing observations: %v", want)
	}
}
