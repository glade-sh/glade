package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNeighborEnumMapPutNativeConformance(t *testing.T) {
	checkNeighborEnumMapPut(t, "string-key.anonymous.apex", testutil.EnumMapPutDiagnostics(t))

	t.Run("valid enum key", func(t *testing.T) {
		rows := testutil.ReceiverRows(t, "R3G3-5_enum-key_tooling", "tooling", true, "62.0", "65.0")
		checkNeighborEnumMapPut(t, "enum-key.anonymous.apex", rows)
	})
}

func checkNeighborEnumMapPut(t *testing.T, file string, rows []testutil.ReceiverDiagnosticRow) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, "05", file))
	if err != nil {
		t.Fatal(err)
	}
	enum, err := os.ReadFile(filepath.Join(testutil.ReceiverFixture, "05", "NeighborG3EnumInput.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row.API, func(t *testing.T) {
			t.Log(row.Citation)
			root := t.TempDir()
			path := filepath.Join(root, "NeighborG3EnumInput.cls")
			writeServerTestFile(t, path, string(enum))
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row.ClassAPI, ApexFiles: []string{path}}, schema.Schema{})
			org := testOrg()
			handler := New(&org)
			handler.SetProjectIndex(index)
			params := url.Values{"anonymousBody": []string{string(source)}}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+row.API+"/tooling/executeAnonymous?"+params.Encode(), nil))
			var got struct {
				Compiled       *bool  `json:"compiled"`
				Success        *bool  `json:"success"`
				CompileProblem string `json:"compileProblem"`
				Line           int    `json:"line"`
				Column         int    `json:"column"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if rec.Code != http.StatusOK || got.Compiled == nil || got.Success == nil || *got.Compiled != row.Compiled || *got.Success != row.Compiled {
				t.Fatalf("unexpected response: status=%d %s", rec.Code, rec.Body)
			}
			if !row.Compiled && (got.Line != row.Line || got.Column != row.Column || got.CompileProblem != row.Problem) {
				t.Fatalf("native %d:%d %q, Glade %d:%d %q", row.Line, row.Column, row.Problem, got.Line, got.Column, got.CompileProblem)
			}
		})
	}
}
