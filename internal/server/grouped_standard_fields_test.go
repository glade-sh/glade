package server

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestToolingAnonymousGroupedStandardFields(t *testing.T) {
	read := func(name string) []string {
		t.Helper()
		body, err := os.ReadFile("testdata/grouped_standard_fields/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(body)), "\n")[1:]
	}
	cases := make(map[string]string)
	for _, row := range read("cases.tsv") {
		probe, source, ok := strings.Cut(row, "\t")
		if !ok || cases[probe] != "" || source == "" {
			t.Fatalf("invalid probe %q", row)
		}
		cases[probe] = source
	}
	file, err := os.Open("testdata/grouped_standard_fields/org.tsv")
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
	if len(cases) != 4 || len(rows) != 1+(68-50+1)*len(cases) {
		t.Fatalf("loaded %d probes and %d native answers", len(cases), len(rows)-1)
	}
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	handler := New(&org)
	seen := make(map[string]bool)
	for i, cell := range rows[1:] {
		wantCompiled := cell[0] != "inline" || cell[1] != "50.0"
		if len(cell) != 8 || cases[cell[0]] == "" || capturedRESTMajor(cell[1]) == 0 ||
			cell[2] != "Tooling GET executeAnonymous" || (cell[3] == "true") != wantCompiled ||
			(cell[3] != "true" && cell[3] != "false") || cell[4] != "false" {
			t.Fatalf("invalid native row or probe at row %d", i+2)
		}
		name := cell[1] + "/" + cell[0]
		if seen[name] {
			t.Fatalf("duplicate native row %s", name)
		}
		seen[name] = true
		source := cases[cell[0]]
		t.Run(name, func(t *testing.T) {
			path := "/services/data/v" + cell[1] + "/tooling/executeAnonymous?" + url.Values{"anonymousBody": {source}}.Encode()
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			var got struct {
				Compiled, Success                *bool
				CompileProblem, ExceptionMessage *string
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || got.Compiled == nil || *got.Compiled != wantCompiled || got.Success == nil || *got.Success {
				t.Fatalf("HTTP %d %s, want compiled=%t and success=false", rec.Code, rec.Body, wantCompiled)
			}
			message, absent := got.ExceptionMessage, got.CompileProblem
			if !wantCompiled {
				message, absent = got.CompileProblem, got.ExceptionMessage
			}
			if absent != nil || message == nil || *message != cell[5] {
				t.Fatalf("HTTP %d %s, want diagnostic %q", rec.Code, rec.Body, cell[5])
			}
		})
	}
}

// standard_describe_profiles/P0/org.tsv:1782,1819 (default anonymous API 68).
func TestToolingAnonymousStandardConstructorGrants(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape})
	storage.EnsureStandardObject(&org, "Contact")
	storage.EnsureStandardObject(&org, "Account")
	handler := New(&org)
	for _, tc := range []struct{ body, problem string }{
		{"SObject value = new Contact(GenderIdentity=null);", "Field does not exist: GenderIdentity on Contact"},
		{"SObject value = new Account(Id=null);", ""},
	} {
		path := "/services/data/v68.0/tooling/executeAnonymous?" + url.Values{"anonymousBody": {tc.body}}.Encode()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		var got struct {
			Compiled, Success bool
			CompileProblem    string
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || got.Compiled != (tc.problem == "") || got.Success != got.Compiled || got.CompileProblem != tc.problem {
			t.Fatalf("%s: HTTP %d, got %+v, want compile problem %q", tc.body, rec.Code, got, tc.problem)
		}
	}
}
