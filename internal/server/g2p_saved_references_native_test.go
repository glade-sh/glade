package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const savedRefsEvidence = "../apextest/testdata/conformance/g2p_saved_references"

func savedReferenceFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(savedRefsEvidence, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func savedReferenceProject(t *testing.T, root, api, state, test string) project.Project {
	t.Helper()
	p := project.Project{Root: root, SourceAPIVersion: api}
	add := func(name, source string) {
		path := filepath.Join(root, name+".cls")
		writeServerTestFile(t, path, savedReferenceFixture(t, filepath.Join("sources", source+".cls")))
		writeServerTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		p.ApexFiles = append(p.ApexFiles, path)
	}
	for _, name := range []string{"SdPalette", "SdChained", "SdStandalone", "SdKeys"} {
		add(name, name)
	}
	add("SdProvider", "SdProvider-"+state)
	if test != "" {
		add("SdStringTest", test+"-test")
	}
	return p
}

// Exercise the same saved callers before and after replacing only the provider.
// Each subtest names its native row, including rows in which recompilation succeeded.
func TestSavedReferenceNativeConformance(t *testing.T) {
	var handler, withoutTooling *Server
	workspace := t.TempDir()
	var current string
	t.Cleanup(func() {
		if handler != nil {
			handler.Close()
		}
		if withoutTooling != nil {
			withoutTooling.Close()
		}
	})
	table := strings.Split(strings.TrimSuffix(savedReferenceFixture(t, "org.tsv"), "\n"), "\n")
	if len(table) != 1+19*(22+2) {
		t.Fatalf("incomplete saved reference matrix: %d rows", len(table)-1)
	}
	seen := make(map[[4]string]int)
	for i, raw := range table[1:] {
		row := strings.Split(raw, "\t")
		if len(row) != 10 {
			t.Fatalf("malformed native row %d", i+2)
		}
		name, api, state, route := row[1], row[2], row[3], row[4]
		key := [4]string{name, api, state, route}
		if prior := seen[key]; prior != 0 {
			t.Fatalf("duplicate native case %v at rows %d and %d", key, prior, i+2)
		}
		seen[key] = i + 2
		if route == "tooling-query" {
			version, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
			if name != "ApexClass.IsValid" || err != nil || version < 50 || version > 68 || api != fmt.Sprintf("%d.0", version) || (state != "valid" && state != "changed") {
				t.Fatalf("unexpected Tooling query at row %d: %v", i+2, key)
			}
			continue // Checked on the installed server at the matching save state.
		}
		var message string
		if err := json.Unmarshal([]byte(row[7]), &message); err != nil {
			t.Fatal(err)
		}
		label := fmt.Sprintf("NATIVE %s-%s %s/org.tsv:%d %s %s", name, state, savedRefsEvidence, i+2, route, api)
		t.Run(label, func(t *testing.T) {
			if route == "anonymous" {
				key := api + "/" + state
				if key != current {
					root := filepath.Join(workspace, api)
					install := func(state string) {
						p := savedReferenceProject(t, root, api, state, "")
						source, err := NewSourceMetadataFromProject(p)
						if err != nil {
							t.Fatal(err)
						}
						index := typesys.Build(p, schema.Schema{})
						if state == "valid" {
							if handler != nil {
								handler.Close()
							}
							org := storage.NewOrgState()
							handler = NewWithSource(&org, source)
							handler.SetProjectIndex(index)
						} else {
							// Replay the save sequence on the same server and unchanged callers.
							handler.ReloadProjectState(source, index, nil, nil)
						}
						if api == "67.0" {
							if state == "valid" {
								org := storage.NewOrgState()
								withoutTooling = New(&org)
								withoutTooling.SetProjectIndex(index)
							} else {
								withoutTooling.ReloadProjectState(SourceMetadata{}, index, nil, nil)
							}
						}
					}
					if state == "changed" && current != api+"/valid" {
						install("valid")
					}
					install(state)
					current = key
					t.Run("ApexClass.IsValid", func(t *testing.T) {
						assertSavedReferenceValidity(t, handler, api, state)
					})
				}
				source := []byte(savedReferenceFixture(t, "sources/"+name+".apex"))
				got := toolingDeclarationResponse(t, handler, "tooling-rest", api, source)
				if api == "67.0" && name == "palette-call" {
					// Project validity applies to Execute Anonymous even without a Tooling catalog.
					bare := toolingDeclarationResponse(t, withoutTooling, "tooling-rest", api, source)
					for _, field := range []string{"compiled", "success", "compileProblem", "line", "column"} {
						if bare[field] != got[field] {
							t.Errorf("without Tooling metadata %s = %q, with metadata %q", field, bare[field], got[field])
						}
					}
				}
				if message == "" {
					message = "<nil>"
				}
				if got["compiled"] != row[5] || got["success"] != row[6] || got["compileProblem"] != message || got["line"] != row[8] || got["column"] != row[9] {
					t.Fatalf("Glade %#v, Salesforce %v", got, row[5:])
				}
				return
			}
			if route != "istest" {
				t.Fatal(route)
			}
			index := typesys.Build(savedReferenceProject(t, t.TempDir(), api, state, name), schema.Schema{})
			run := apextest.RunCasesContext(context.Background(), index, apextest.Options{NoDiskCache: true}, nil)
			for _, excluded := range run.ExcludedClasses {
				if excluded.ClassName != "SdStringTest" {
					continue
				}
				if row[5] != "false" || row[6] != "false" || excluded.Message != message || strconv.Itoa(excluded.Line) != row[8] || strconv.Itoa(excluded.Column) != row[9] {
					t.Fatalf("Glade %#v, Salesforce %v", excluded, row[5:])
				}
				return
			}
			if run.Summary().Passed != 1 || row[5] != "true" || row[6] != "true" || message != "" || row[8] != "-1" || row[9] != "-1" {
				t.Fatalf("Glade %v, Salesforce %v", run.Summary(), row[5:])
			}
		})
	}
}

func TestDirectIndexTransitiveNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive"
	root, err := filepath.Abs(fixture)
	if err != nil {
		t.Fatal(err)
	}
	p := project.Project{Root: root, SourceAPIVersion: "62.0"}
	for _, name := range []string{"NeighborG3Root", "NeighborG3Mid", "NeighborG3Top"} {
		p.ApexFiles = append(p.ApexFiles, filepath.Join(root, name+".cls"))
	}
	index := typesys.Build(p, schema.Schema{})
	org := storage.NewOrgState()
	handler := New(&org)
	defer handler.Close()
	handler.Index = &index
	source, err := os.ReadFile(filepath.Join(root, "transitive.anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "Dependent class is invalid and needs recompilation: Class "
	const mid = prefix + "NeighborG3Mid : Method does not exist or incorrect signature: void value() from the type NeighborG3Root"
	const top = prefix + "NeighborG3Top : " + mid
	const local = "public class LocalRunner { public Integer run() { return NeighborG3Top.value(); } } LocalRunner x = "
	check := func(t *testing.T, api, body, problem string) {
		got := toolingDeclarationResponse(t, handler, "tooling-rest", api, []byte(body))
		if got["compiled"] != "false" || got["success"] != "false" || got["line"] != "1" || got["column"] != "84" || strings.Join(strings.Fields(got["compileProblem"]), " ") != problem {
			t.Errorf("%s: %v", body, got)
		}
	}
	for _, tc := range []struct{ api, body, problem string }{
		{"62.0", string(source), top},                  // transitive/org.tsv:2
		{"62.0", "Type t = NeighborG3Mid.class;", mid}, // g2p_saved_compilation/org.tsv:30
		{"67.0", local + "new LocalRunner();", prefix + "LocalRunner : " + top},
		{"67.0", local + "null;", prefix + "LocalRunner : " + top},
	} {
		check(t, tc.api, tc.body, tc.problem)
	}
	control := []byte("System.assertEquals(7, NeighborG3Root.value(7));")
	if got := toolingDeclarationResponse(t, handler, "tooling-rest", "62.0", control); got["success"] != "true" {
		t.Fatalf("valid class: %v", got)
	}
	t.Run("synthetic wrapper homonym", func(t *testing.T) {
		extra := t.TempDir()
		for name, body := range map[string]string{
			"WrapperParent":           "public virtual class WrapperParent { public Object NeighborG3Top; }",
			"__GladeAnonymousCompile": "public class __GladeAnonymousCompile extends WrapperParent {}",
		} {
			path := filepath.Join(extra, name+".cls")
			writeServerTestFile(t, path, body)
			p.ApexFiles = append(p.ApexFiles, path)
		}
		index := typesys.Build(p, schema.Schema{})
		handler.Index = &index
		check(t, "62.0", string(source), top)
	})
}

func assertSavedReferenceValidity(t *testing.T, handler *Server, api, state string) {
	t.Helper()
	query := "SELECT Name, IsValid FROM ApexClass WHERE Name IN ('SdChained', 'SdKeys', 'SdPalette', 'SdProvider', 'SdStandalone')"
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/query?q="+url.QueryEscape(query), nil))
	if response.Code != http.StatusOK {
		t.Fatalf("Tooling validity query at %s returned %d: %s", api, response.Code, response.Body)
	}
	var result struct {
		Records []struct {
			Name    string
			IsValid *bool
		}
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	var want url.Values
	for i, raw := range strings.Split(strings.TrimSpace(savedReferenceFixture(t, "org.tsv")), "\n") {
		row := strings.Split(raw, "\t")
		if row[2] == api && row[3] == state && row[4] == "tooling-query" {
			t.Logf("NATIVE ApexClass.IsValid-%s %s/org.tsv:%d %s %s", state, savedRefsEvidence, i+1, row[4], api)
			var err error
			want, err = url.ParseQuery(row[7])
			if err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if len(want) != 5 {
		t.Fatalf("missing native Tooling query result for %s %s", api, state)
	}
	for _, record := range result.Records {
		valid, ok := want[record.Name]
		if !ok {
			t.Errorf("unexpected ApexClass record %q", record.Name)
			continue
		}
		if record.IsValid == nil {
			t.Errorf("%s is missing IsValid", record.Name)
		} else if len(valid) != 1 || strconv.FormatBool(*record.IsValid) != valid[0] {
			t.Errorf("%s IsValid = %t, Salesforce returned %v", record.Name, *record.IsValid, valid)
		}
		delete(want, record.Name)
	}
	if len(want) != 0 {
		t.Errorf("missing ApexClass records: %v", want)
	}
}
