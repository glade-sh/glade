package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The REST projection only adds captured entries in the enabled shape. A stored
// entry survives in every shape, so a control org keeps its legacy Name.Type
// Knowledge__kav entry.
func TestKnowledgePicklistRESTDescribeKeepsExistingEntries(t *testing.T) {
	for _, tc := range []struct {
		name     string
		features []string
	}{{"enabled", []string{"Knowledge", "KnowledgeEnabled"}}, {"control", nil}, {"currency", []string{"MultiCurrency"}}} {
		for _, object := range []struct{ name, field, label string }{
			{"Name", "Type", "Legacy label"},
			{"Name", "Type", "Knowledge__kav"},
			{"RecentlyViewed", "Type", "Legacy label"},
			{"FieldPermissions", "SobjectType", "Legacy label"},
		} {
			t.Run(tc.name+"/"+object.name+"/"+object.label, func(t *testing.T) {
				org := storage.NewOrgState()
				d := storage.ObjectDefinition{APIName: object.name}
				storage.EnsureStandardObjectFieldsForFeatures(&d, tc.features)
				name, ok := storage.ResolveFieldName(d, "", object.field)
				if !ok {
					t.Fatalf("missing %s.%s", object.name, object.field)
				}
				field := d.Fields[name]
				field.PicklistValues = append([]storage.PicklistValue(nil), field.PicklistValues...)
				if at := slices.IndexFunc(field.PicklistValues, func(v storage.PicklistValue) bool { return v.Value == "Knowledge__kav" }); at >= 0 {
					field.PicklistValues[at].Label = object.label
				} else {
					field.PicklistValues = append(field.PicklistValues, storage.PicklistValue{Value: "Knowledge__kav", Label: object.label, Active: true})
				}
				d.Fields[name] = field
				org.Objects[object.name] = storage.ObjectState{Definition: d}
				rec := httptest.NewRecorder()
				New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/"+object.name+"/describe", nil))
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
				found := 0
				for _, f := range result.Fields {
					if f.Name == object.field {
						for _, e := range f.Values {
							if e.Value == "Knowledge__kav" {
								found++
								if e.Label == nil || *e.Label != object.label {
									t.Errorf("label=%v, want the stored label", e.Label)
								}
							}
						}
					}
				}
				if found != 1 {
					t.Errorf("Knowledge__kav listed %d times, want 1", found)
				}
				if tc.name == "enabled" && object.name != "FieldPermissions" {
					// The projection still adds the missing captured entry.
					added := false
					for _, f := range result.Fields {
						if f.Name == object.field {
							for _, e := range f.Values {
								if e.Value == "Knowledge__ka" {
									added = e.Label == nil
								}
							}
						}
					}
					if !added {
						t.Errorf("Knowledge__ka was not added with a null label")
					}
				}
			})
		}
	}
}

// NATIVE internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv: the
// Name, RecentlyViewed and FieldPermissions describes returned 200 at every API
// 50.0-68.0 in the enabled, control and currency shapes. Other objects and
// other routes at the same versions keep their previous status.
func TestKnowledgePicklistRESTDescribeCapturedVersionWindow(t *testing.T) {
	versions := []string{"50.0", "55.0", "59.0", "61.0", "63.0", "64.0"}
	for _, tc := range []struct {
		name     string
		features []string
	}{{"enabled", []string{"Knowledge", "KnowledgeEnabled"}}, {"control", nil}, {"currency", []string{"MultiCurrency"}}} {
		for _, api := range versions {
			for _, object := range []string{"Name", "RecentlyViewed", "FieldPermissions"} {
				t.Run(tc.name+"/"+api+"/"+object, func(t *testing.T) {
					org := storage.NewOrgState()
					storage.ApplyOrgShape(&org, tc.features)
					d := storage.ObjectDefinition{APIName: object}
					storage.EnsureStandardObjectFieldsForFeatures(&d, org.Features)
					org.Objects[object] = storage.ObjectState{Definition: d}
					rec := httptest.NewRecorder()
					New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/"+object+"/describe", nil))
					if rec.Code != http.StatusOK {
						t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
					}
				})
			}
		}
	}
	t.Run("other-object", func(t *testing.T) {
		org := storage.NewOrgState()
		d := storage.ObjectDefinition{APIName: "ListView"}
		storage.EnsureStandardObjectFieldsForFeatures(&d, nil)
		org.Objects["ListView"] = storage.ObjectState{Definition: d}
		rec := httptest.NewRecorder()
		New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v61.0/sobjects/ListView/describe", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d, want 404", rec.Code)
		}
	})
	t.Run("query-string", func(t *testing.T) {
		org := storage.NewOrgState()
		d := storage.ObjectDefinition{APIName: "Name"}
		storage.EnsureStandardObjectFieldsForFeatures(&d, nil)
		org.Objects["Name"] = storage.ObjectState{Definition: d}
		rec := httptest.NewRecorder()
		New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v61.0/sobjects/Name/describe?x=1", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status=%d, want 404", rec.Code)
		}
	})
}

// Ordinary describes must not initialize shared org state under the read lock.
func TestCapturedKnowledgeGatesDoNotWriteOrgUnderRead(t *testing.T) {
	org := storage.NewOrgState()
	org.Features = nil // legacy profile, which HasFeature would initialize
	d := storage.ObjectDefinition{APIName: "Account"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, nil)
	org.Objects["Account"] = storage.ObjectState{Definition: d}
	srv := New(&org)
	org.Features = nil
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/Account/describe", nil))
			}
		}()
	}
	wg.Wait()
	if org.Features != nil {
		t.Errorf("Account describe initialized the feature profile: %v", org.Features)
	}
}
