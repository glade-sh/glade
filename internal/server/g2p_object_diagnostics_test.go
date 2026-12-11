package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestObjectReceiverDiagnosticsNativeMatrix(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_object_diagnostics"
	data, err := os.ReadFile(filepath.Join(dir, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Probe      int
		Name, Body string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	table := filepath.Join(dir, "org.tsv")
	f, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = 9
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ name, api, route string }
	lines := make(map[key]int)
	if len(cases) != 13 || len(rows) != 1+19*3*len(cases) || strings.Join(rows[0], " ") != "probe case api route compiled success message line column" {
		t.Fatalf("unexpected native matrix: %d cases, %d rows", len(cases), len(rows))
	}
	for i, row := range rows[1:] {
		k := key{row[1], row[2], row[3]}
		if lines[k] != 0 {
			t.Fatalf("duplicate native row %v", k)
		}
		lines[k] = i + 2
	}
	org := testOrg()
	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		p := project.Project{Root: t.TempDir(), SourceAPIVersion: api}
		for _, c := range cases {
			for _, route := range []string{"named", "istest"} {
				class := "Od" + c.Name + "Named"
				prefix, method := "public", "public static"
				if route == "istest" {
					class = "Od" + c.Name + "Test"
					prefix, method = "@IsTest private", "@IsTest static"
				}
				body := strings.ReplaceAll(c.Body, "\n", "\n        ")
				src := fmt.Sprintf("%s class %s {\n    %s void probe() {\n        %s\n    }\n}", prefix, class, method, body)
				path := filepath.Join(p.Root, class+".cls")
				writeServerTestFile(t, path, src)
				writeServerTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				p.ApexFiles = append(p.ApexFiles, path)
			}
		}
		index := typesys.Build(p, schema.Schema{})
		if index.HasErrors() {
			t.Fatalf("index: %+v", index.Diagnostics)
		}
		saved := make(map[string][]diagnostic.Diagnostic)
		for _, d := range sema.Analyze(index).Diagnostics {
			if d.Severity == diagnostic.Error {
				saved[filepath.Base(d.File)] = append(saved[filepath.Base(d.File)], d)
			}
		}
		for _, c := range cases {
			for _, route := range []string{"named", "istest", "anonymous"} {
				t.Run(c.Name+"/"+route+"/"+api, func(t *testing.T) {
					line := lines[key{c.Name, api, route}]
					if line == 0 {
						t.Fatal("missing native row")
					}
					row := rows[line-1]
					t.Logf("NATIVE %s %s:%d %s %s", c.Name, table, line, route, api)
					if row[0] != strconv.Itoa(c.Probe) {
						t.Fatalf("wrong ledger row %q", row[0])
					}
					got := toolingExecuteAnonymousSOAPResult{Compiled: true, Success: true, Line: -1, Column: -1}
					if route == "anonymous" {
						target := "/services/data/v" + api + "/tooling/executeAnonymous/?anonymousBody=" + url.QueryEscape(c.Body)
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
						if rec.Code != http.StatusOK {
							t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
						}
						got = toolingExecuteAnonymousSOAPResult{}
						if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
							t.Fatal(err)
						}
					} else {
						name := "Od" + c.Name + "Named.cls"
						if route == "istest" {
							name = "Od" + c.Name + "Test.cls"
						}
						if errs := saved[name]; len(errs) > 0 {
							if len(errs) != 1 || errs[0].Range == nil || !errs[0].HasNativeTokenRange {
								t.Fatalf("unexpected diagnostics: %+v", errs)
							}
							d := errs[0]
							got.Compiled, got.Success = false, false
							got.Line, got.Column = d.Range.Start.Line, d.Range.Start.Column
							got.CompileProblem = &d.NativeMessage
						}
					}
					actual := []string{strconv.FormatBool(got.Compiled), strconv.FormatBool(got.Success), stringValue(got.CompileProblem), strconv.Itoa(got.Line), strconv.Itoa(got.Column)}
					if !slices.Equal(actual, row[4:]) || got.ExceptionMessage != nil {
						t.Fatalf("native %q, Glade %q", row[4:], actual)
					}
				})
			}
		}
	}
}
