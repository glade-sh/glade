package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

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
	rows := read("org.tsv")
	if len(cases) != 4 || len(rows) != 7*len(cases) {
		t.Fatalf("loaded %d probes and %d native answers", len(cases), len(rows))
	}
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	handler := New(&org)
	seen := make(map[string]bool)
	for i, row := range rows {
		cell := strings.Split(row, "\t")
		if len(cell) != 8 || cases[cell[0]] == "" || capturedRESTMajor(cell[1]) < 62 || capturedRESTMajor(cell[1]) > 68 ||
			cell[2] != "Tooling GET executeAnonymous" || cell[3] != "true" || cell[4] != "false" {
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
			if rec.Code != http.StatusOK || got.Compiled == nil || !*got.Compiled || got.Success == nil || *got.Success ||
				got.CompileProblem != nil || got.ExceptionMessage == nil || *got.ExceptionMessage != cell[5] {
				t.Fatalf("HTTP %d %s, want compiled runtime failure %q", rec.Code, rec.Body, cell[5])
			}
		})
	}
}
