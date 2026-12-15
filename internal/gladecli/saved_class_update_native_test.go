package gladecli

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestSavedClassUpdateNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_saved_class_updates"
	const table = fixture + "/org.tsv"
	f, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 1+19*(3*2*2+2) {
		t.Fatalf("read %s: %d rows, %v", table, len(rows), err)
	}
	type observation struct {
		fields []string
		line   int
	}
	var classes []string
	byClass := make(map[string][]observation)
	queries := make(map[[2]string]observation)
	for i, fields := range rows[1:] {
		if fields[3] == "tooling-query" {
			queries[[2]string{fields[1], fields[4]}] = observation{fields, i + 2}
			continue
		}
		class := fields[2]
		if _, exists := byClass[class]; !exists {
			classes = append(classes, class)
		}
		byClass[class] = append(byClass[class], observation{fields, i + 2})
	}
	if len(classes) != 19*3 || len(queries) != 19*2 {
		t.Fatalf("incomplete save matrix: %d classes and %d Tooling queries", len(classes), len(queries))
	}
	for _, class := range classes {
		observations := byClass[class]
		id, api := observations[0].fields[0], observations[0].fields[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			stages := []string{"saved/named", "saved/anonymous", "rejected-update/named", "rejected-update/anonymous"}
			if len(observations) != len(stages) {
				t.Fatalf("%s has %d observations, want %d", class, len(observations), len(stages))
			}
			newProject := func() (string, string) {
				root := t.TempDir()
				path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				return root, path
			}
			root, path := newProject()
			cliRoot, cliPath := newProject()
			var installed *server.Server
			var savedBody string
			for i, observed := range observations {
				row := observed.fields
				stage := row[4] + "/" + row[3]
				if stage != stages[i] || row[0] != id || row[1] != api {
					t.Fatalf("%s:%d: unexpected observation for %s/%s/%s: %v", table, observed.line, id, api, stages[i], row)
				}
				t.Logf("NATIVE %s %s:%d %s %s", row[4], table, observed.line, row[3], api)
				if row[3] == "anonymous" {
					method := "probe"
					if id == "23" {
						method = "run"
					}
					query := queries[[2]string{api, row[4]}]
					if query.line == 0 {
						t.Fatalf("missing Tooling query for %s %s", api, row[4])
					}
					flags, err := url.ParseQuery(query.fields[7])
					if err != nil || len(flags) != 3 || len(flags[class]) != 1 {
						t.Fatalf("%s:%d: invalid Tooling flags %q", table, query.line, query.fields[7])
					}
					t.Logf("NATIVE %s-IsValid-%s %s:%d tooling-query %s", class, row[4], table, query.line, api)
					assertSavedClassBody(t, installed, api, class, savedBody, flags.Get(class))
					call := class + "." + method + "();"
					if err := runExec(context.Background(), []string{"--project", cliRoot, call}, io.Discard); err != nil {
						t.Fatalf("%s CLI call: %v", stage, err)
					}
					outcome := savedToolingOutcome(t, installed, call, api)
					if outcome != "success" || row[5] != "true" || row[6] != "true" {
						t.Fatalf("%s anonymous call: %s, native %v", stage, outcome, row[5:])
					}
					continue
				}
				template := id + "-" + strings.TrimSuffix(row[4], "-update") + ".cls.in"
				b, err := os.ReadFile(filepath.Join(fixture, template))
				if err != nil {
					t.Fatal(err)
				}
				candidate := strings.ReplaceAll(string(b), "VVERSION", "V"+strings.TrimSuffix(api, ".0"))
				writeTestFile(t, path, candidate)
				// Check each deployment candidate in place, including the rejected edit.
				result, err := runCheck(context.Background(), []string{"--project", root, "--no-cache"}, io.Discard, io.Discard)
				if err != nil {
					t.Fatalf("%s check: %v", stage, err)
				}
				var firstError *diagnostic.Diagnostic
				for i := range result.Diagnostics {
					if result.Diagnostics[i].Severity == diagnostic.Error {
						firstError = &result.Diagnostics[i]
						break
					}
				}
				if firstError == nil {
					if row[5] != "true" || row[6] != "true" {
						t.Fatalf("%s class compiled, native %v", stage, row[5:])
					}
					project, index, err := loadProjectIndex(root)
					if err != nil {
						t.Fatal(err)
					}
					metadata, err := server.NewSourceMetadataFromProject(project)
					if err != nil {
						t.Fatal(err)
					}
					org := storage.NewOrgState()
					installed = server.NewWithSource(&org, metadata)
					defer installed.Close()
					installed.SetProjectIndex(index)
					savedBody = candidate
					writeTestFile(t, cliPath, savedBody)
					continue
				}
				d := firstError
				if row[5] != "false" || row[6] != "false" || d.Message != row[7] || d.Range == nil || fmt.Sprint(d.Range.Start.Line) != row[8] || fmt.Sprint(d.Range.Start.Column) != row[9] {
					t.Fatalf("%s class diagnostic %+v, native %v", stage, d, row[5:])
				}
			}
		})
	}
}

func assertSavedClassBody(t *testing.T, installed *server.Server, api, class, wantBody, wantValid string) {
	t.Helper()
	query := "SELECT Body, IsValid FROM ApexClass WHERE Name = '" + class + "'"
	rec := httptest.NewRecorder()
	installed.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/query?q="+url.QueryEscape(query), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Tooling validity query returned %d: %s", rec.Code, rec.Body)
	}
	var result struct {
		Records []struct {
			Body    string
			IsValid *bool
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Records) != 1 || result.Records[0].Body != wantBody || result.Records[0].IsValid == nil || strconv.FormatBool(*result.Records[0].IsValid) != wantValid {
		t.Fatalf("Tooling returned %+v, want the accepted body and IsValid=%s", result.Records, wantValid)
	}
}
