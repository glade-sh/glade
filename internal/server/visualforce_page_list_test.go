package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestVisualforcePageListLinksEveryPage(t *testing.T) {
	org := storage.NewOrgState()
	for _, tc := range []struct {
		name  string
		files []string
		want  []string
	}{
		{"pages", []string{"pages/Second.page", "pages/First.page", "pages/First.page-meta.xml"}, []string{`<a href="/apex/First">/apex/First</a>`, `<a href="/apex/Second">/apex/Second</a>`}},
		{"no pages", nil, []string{"This project has no Visualforce pages."}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := NewWithSource(&org, SourceMetadata{Project: project.Project{VisualforcePageFiles: tc.files}})
			t.Cleanup(func() { _ = handler.Close() })
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:1789/apex", nil))
			if rec.Code != http.StatusOK || strings.Count(rec.Body.String(), "<li>") != len(tc.files)-len(tc.files)/3 {
				t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
			}
			for _, want := range tc.want {
				if !strings.Contains(rec.Body.String(), want) {
					t.Fatalf("page list has no %q:\n%s", want, rec.Body.String())
				}
			}
		})
	}
}
