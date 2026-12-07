package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv: the
// Knowledge-enabled shape lists these entity entries on four more fields at
// every API 50.0-68.0, and the control shape lists none.
func TestKnowledgePicklistRESTDescribeCapturedEntityEntries(t *testing.T) {
	want := []struct {
		object, field string
		values        []string
	}{
		{"Name", "Type", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"RecentlyViewed", "Type", []string{"Knowledge__ka", "Knowledge__kav"}},
		{"FieldPermissions", "SobjectType", []string{"Knowledge__kav"}},
		{"KnowledgeArticleVersion", "ArticleType", []string{"Knowledge__kav"}},
	}
	for _, api := range []string{"60.0", "67.0", "68.0"} {
		for _, shape := range []struct {
			name     string
			features []string
			present  bool
		}{
			{"enabled", []string{"Knowledge", "KnowledgeEnabled"}, true},
			// The captured control and currency orgs are Developer edition
			// (profiles P0 and P1); only a declared Developer shape
			// establishes the KnowledgeArticleVersion 404.
			{"control", []string{project.StandardFieldEditionDeveloper}, false},
			{"currency", []string{project.StandardFieldEditionDeveloper, "MultiCurrency"}, false},
		} {
			for _, tc := range want {
				t.Run(api+"/"+shape.name+"/"+tc.object+"."+tc.field, func(t *testing.T) {
					org := storage.NewOrgState()
					storage.ApplyOrgShape(&org, shape.features)
					d := storage.ObjectDefinition{APIName: tc.object}
					storage.EnsureStandardObjectFieldsForFeatures(&d, shape.features)
					org.Objects[tc.object] = storage.ObjectState{Definition: d}
					rec := httptest.NewRecorder()
					New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/"+tc.object+"/describe", nil))
					if tc.object == "KnowledgeArticleVersion" && !shape.present {
						// Native returned HTTP 404 here at every captured API (org.tsv).
						if rec.Code != http.StatusNotFound {
							t.Fatalf("status=%d, want 404 body=%s", rec.Code, rec.Body.String())
						}
						return
					}
					if rec.Code != http.StatusOK {
						t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
					}
					var result struct {
						Fields []struct {
							Name   string `json:"name"`
							Values []struct {
								Value string  `json:"value"`
								Label *string `json:"label"`
							} `json:"picklistValues"`
						} `json:"fields"`
					}
					if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
						t.Fatal(err)
					}
					got := map[string]bool{}
					for _, f := range result.Fields {
						if f.Name == tc.field {
							for _, e := range f.Values {
								got[e.Value] = true
							}
						}
					}
					for _, v := range tc.values {
						if got[v] != shape.present {
							t.Errorf("%s present=%t, want %t", v, got[v], shape.present)
						}
					}
				})
			}
		}
	}
}
