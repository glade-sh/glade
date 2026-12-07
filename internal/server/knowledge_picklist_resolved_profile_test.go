package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func knowledgeEntries(t *testing.T, org *storage.OrgState, object, field string) (int, map[string]*string) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/"+object+"/describe", nil)
	// The captured Knowledge describe replays carry a Content-Type header.
	req.Header.Set("Content-Type", "application/json")
	New(org).ServeHTTP(rec, req)
	var result struct {
		Fields []struct {
			Name   string `json:"name"`
			Values []struct {
				Value string  `json:"value"`
				Label *string `json:"label"`
			} `json:"picklistValues"`
		} `json:"fields"`
	}
	if rec.Code != http.StatusOK {
		return rec.Code, nil
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	labels := map[string]*string{}
	for _, f := range result.Fields {
		if f.Name != field {
			continue
		}
		for _, e := range f.Values {
			if strings.HasPrefix(strings.ToLower(e.Value), "knowledge__ka") {
				if _, dup := labels[e.Value]; dup {
					t.Errorf("%s listed twice", e.Value)
				}
				labels[e.Value] = e.Label
			}
		}
	}
	return rec.Code, labels
}

// A legacy org carries its feature profile in overlay markers, not in
// Org.Features. The lazy describe gate admits its unmaterialized
// KnowledgeArticleVersion describe, and the temporary definition is built from
// the same resolved profile, so the captured ArticleType entry is listed
// exactly as in an org with an explicit profile
// (knowledge_entity_picklist_rest/org.tsv, enabled, 67.0).
func TestKnowledgeLazyDescribeUsesResolvedLegacyProfile(t *testing.T) {
	features := []string{"Knowledge", "KnowledgeEnabled"}
	explicit := storage.NewOrgState()
	storage.ApplyOrgShape(&explicit, features)
	legacy := storage.NewOrgState()
	marked := storage.ObjectDefinition{APIName: "Account"}
	storage.EnsureStandardObjectFieldsForFeatures(&marked, features)
	legacy.Objects["Account"] = storage.ObjectState{Definition: marked}
	legacy.Features = nil
	for _, object := range []struct{ name, field string }{{"KnowledgeArticleVersion", "ArticleType"}, {"Name", "Type"}, {"RecentlyViewed", "Type"}} {
		t.Run(object.name, func(t *testing.T) {
			delete(explicit.Objects, object.name)
			if _, materialized := legacy.Objects[object.name]; materialized {
				t.Fatalf("%s must be unmaterialized", object.name)
			}
			wantCode, want := knowledgeEntries(t, &explicit, object.name, object.field)
			if wantCode != http.StatusOK || want["Knowledge__kav"] != nil || len(want) == 0 {
				t.Fatalf("explicit profile: status %d entries %v, capture lists Knowledge__kav with a null label", wantCode, want)
			}
			gotCode, got := knowledgeEntries(t, &legacy, object.name, object.field)
			if gotCode != wantCode || len(got) != len(want) {
				t.Fatalf("legacy overlay: status %d with %d Knowledge entries, explicit profile has %d", gotCode, len(got), len(want))
			}
			for value := range want {
				if label, ok := got[value]; !ok || label != nil {
					t.Errorf("legacy overlay: %s present=%v label=%v, capture has a null label", value, ok, label)
				}
			}
			if legacy.Features != nil {
				t.Error("describe initialized the legacy feature profile")
			}
		})
	}
}

// The projection adds a captured entry unless that exact value is stored. A
// stored entry that differs only in case is a different value: it keeps its
// own label, and the added Knowledge__kav takes the captured null label.
func TestKnowledgePicklistRESTDescribeAddedEntryIgnoresCaseVariant(t *testing.T) {
	org := storage.NewOrgState()
	d := storage.ObjectDefinition{APIName: "RecentlyViewed"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, _ := storage.ResolveFieldName(d, "", "Type")
	field := d.Fields[name]
	field.PicklistValues = append(append([]storage.PicklistValue(nil), field.PicklistValues...), storage.PicklistValue{Value: "Knowledge__KAV", Active: true})
	d.Fields[name] = field
	org.Objects["RecentlyViewed"] = storage.ObjectState{Definition: d}
	code, labels := knowledgeEntries(t, &org, "RecentlyViewed", "Type")
	if code != http.StatusOK {
		t.Fatalf("status=%d", code)
	}
	if label, ok := labels["Knowledge__KAV"]; !ok || label == nil || *label != "Knowledge__KAV" {
		t.Errorf("stored Knowledge__KAV present=%v label=%v, want its stored blank label rendered as the value", ok, label)
	}
	for _, value := range []string{"Knowledge__ka", "Knowledge__kav"} {
		if label, ok := labels[value]; !ok || label != nil {
			t.Errorf("added %s present=%v label=%v, capture has a null label", value, ok, label)
		}
	}
}
