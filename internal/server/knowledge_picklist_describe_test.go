package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE internal/storage/testdata/knowledge_entity_picklist_rest/org.tsv:221,389,620,788,1019,1187.
func TestKnowledgePicklistRESTDescribeLabels(t *testing.T) {
	for _, api := range []string{"60.0", "68.0"} {
		for _, tc := range []struct {
			name          string
			features      []string
			present, null bool
		}{
			{"enabled", []string{"Knowledge", "KnowledgeEnabled"}, true, true},
			{"control", nil, false, false},
			{"currency", []string{"MultiCurrency"}, false, false},
			{"unspecified", []string{project.UnspecifiedStandardFieldShape}, false, false},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				org := storage.NewOrgState()
				d := storage.ObjectDefinition{APIName: "ListView"}
				storage.EnsureStandardObjectFieldsForFeatures(&d, tc.features)
				org.Objects["ListView"] = storage.ObjectState{Definition: d}
				rec := httptest.NewRecorder()
				New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/ListView/describe", nil))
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
				found := false
				for _, f := range result.Fields {
					if f.Name == "SobjectType" {
						for _, e := range f.Values {
							if e.Value == "Knowledge__kav" {
								found = true
								if (e.Label == nil) != tc.null {
									t.Errorf("label=%v, want null=%t", e.Label, tc.null)
								}
							}
						}
					}
				}
				if found != tc.present {
					t.Errorf("present=%t, want %t", found, tc.present)
				}
			})
		}
	}
}

// Local contract: unspecified and explicitly configured entries keep their
// original label fallback. The server rejects API 49, per the supported REST
// version list in internal/storage/rest_versions_generated.go.
func TestKnowledgePicklistRESTDescribeNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, api                    string
		features                     []string
		configured                   bool
		wantListView, wantRecordType bool
	}{
		{"unspecified", "68.0", []string{project.UnspecifiedStandardFieldShape}, false, false, true},
		{"configured", "68.0", []string{"Knowledge", "KnowledgeEnabled"}, true, false, true},
		{"uncaptured-version", "49.0", []string{"Knowledge", "KnowledgeEnabled"}, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			for _, object := range []string{"ListView", "RecordType"} {
				d := storage.ObjectDefinition{APIName: object}
				storage.EnsureStandardObjectFieldsForFeatures(&d, tc.features)
				if tc.configured {
					f := d.Fields["SobjectType"]
					f.PicklistValuesConfigured = true
					if object == "RecordType" {
						f.PicklistValues = []storage.PicklistValue{{Value: "Knowledge__kav", Active: true}}
					} else {
						f.PicklistValues = nil
					}
					d.Fields["SobjectType"] = f
				}
				org.Objects[object] = storage.ObjectState{Definition: d}
			}
			server := New(&org)
			for _, object := range []string{"ListView", "RecordType"} {
				rec := httptest.NewRecorder()
				server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+tc.api+"/sobjects/"+object+"/describe", nil))
				if tc.api == "49.0" {
					if rec.Code != http.StatusNotFound {
						t.Errorf("%s unsupported version status=%d", object, rec.Code)
					}
					continue
				}
				if rec.Code != http.StatusOK {
					t.Fatalf("%s status=%d", object, rec.Code)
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
				found := false
				for _, f := range result.Fields {
					if f.Name == "SobjectType" {
						for _, e := range f.Values {
							if e.Value == "Knowledge__kav" {
								found = true
								if object == "RecordType" && (e.Label == nil || *e.Label != "Knowledge__kav") {
									t.Errorf("%s label=%v", object, e.Label)
								}
							}
						}
					}
				}
				want := tc.wantListView
				if object == "RecordType" {
					want = tc.wantRecordType
				}
				if found != want {
					t.Errorf("%s present=%t, want %t", object, found, want)
				}
			}
		})
	}
}

func TestKnowledgePicklistRESTDescribeMissingOverlayMarker(t *testing.T) {
	org := storage.NewOrgState()
	d := storage.ObjectDefinition{APIName: "RecordType"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, nil)
	d.Metadata = nil
	field := d.Fields["SobjectType"]
	field.PicklistValues = []storage.PicklistValue{{Value: "Knowledge__kav", Label: "Existing label", Active: true, Default: true}}
	d.Fields["SobjectType"] = field
	org.Objects["RecordType"] = storage.ObjectState{Definition: d}
	rec := httptest.NewRecorder()
	New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/sobjects/RecordType/describe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var result struct {
		Fields []struct {
			Name   string `json:"name"`
			Values []struct {
				Value   string `json:"value"`
				Label   string `json:"label"`
				Active  bool   `json:"active"`
				Default bool   `json:"defaultValue"`
			} `json:"picklistValues"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for _, f := range result.Fields {
		if f.Name == "SobjectType" && len(f.Values) == 1 {
			v := f.Values[0]
			if v.Value == "Knowledge__kav" && v.Label == "Existing label" && v.Active && v.Default {
				return
			}
		}
	}
	t.Fatalf("stored picklist was not preserved: %+v", result.Fields)
}

// A stored entry with a blank label keeps its blank label; only entries the
// projection adds take the captured null label.
func TestKnowledgePicklistRESTDescribeKeepsBlankStoredLabel(t *testing.T) {
	org := storage.NewOrgState()
	d := storage.ObjectDefinition{APIName: "Name"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, _ := storage.ResolveFieldName(d, "", "Type")
	field := d.Fields[name]
	field.PicklistValues = append(append([]storage.PicklistValue(nil), field.PicklistValues...), storage.PicklistValue{Value: "Knowledge__kav", Active: true})
	d.Fields[name] = field
	org.Objects["Name"] = storage.ObjectState{Definition: d}
	rec := httptest.NewRecorder()
	New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v67.0/sobjects/Name/describe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	var result struct {
		Fields []struct {
			Name   string `json:"name"`
			Values []struct {
				Value string           `json:"value"`
				Label *json.RawMessage `json:"label"`
			} `json:"picklistValues"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	kav, ka := 0, 0
	for _, f := range result.Fields {
		if f.Name != "Type" {
			continue
		}
		for _, e := range f.Values {
			switch e.Value {
			case "Knowledge__kav":
				kav++
				if e.Label == nil || string(*e.Label) != `"Knowledge__kav"` {
					t.Errorf("stored blank label became %v", e.Label)
				}
			case "Knowledge__ka":
				ka++
				if e.Label != nil {
					t.Errorf("added Knowledge__ka label = %s, capture has null", *e.Label)
				}
			}
		}
	}
	if kav != 1 {
		t.Errorf("stored Knowledge__kav listed %d times, want 1", kav)
	}
	if ka != 1 {
		t.Errorf("projection added Knowledge__ka %d times, want 1", ka)
	}
}

// The projection adds a captured entry unless that exact value is stored. A
// stored entry that differs only in case is a different value: it keeps its
// own label, and the added Knowledge__kav takes the captured null label.
func TestKnowledgeNameTypeRESTDescribeAddedEntryIgnoresCaseVariant(t *testing.T) {
	org := storage.NewOrgState()
	d := storage.ObjectDefinition{APIName: "Name"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, _ := storage.ResolveFieldName(d, "", "Type")
	field := d.Fields[name]
	field.PicklistValues = append(append([]storage.PicklistValue(nil), field.PicklistValues...), storage.PicklistValue{Value: "Knowledge__KAV", Active: true})
	d.Fields[name] = field
	org.Objects["Name"] = storage.ObjectState{Definition: d}
	code, labels := knowledgeEntries(t, &org, "Name", "Type")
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

// Ordinary describes must not initialize shared org state under the read lock.
func TestUnmaterializedKnowledgeDescribeGatesDoNotWriteOrgUnderRead(t *testing.T) {
	for _, object := range []string{"Contact", "Name"} {
		t.Run(object, func(t *testing.T) {
			org := storage.NewOrgState()
			srv := New(&org)
			org.Features = nil // legacy profile, which HasFeature would initialize
			if _, materialized := org.Objects[object]; materialized {
				t.Fatalf("%s must be absent from org.Objects to exercise the describe gates", object)
			}
			path := "/services/data/v67.0/sobjects/" + object + "/describe"
			var wg sync.WaitGroup
			for i := 0; i < 16; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for j := 0; j < 20; j++ {
						rec := httptest.NewRecorder()
						srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
					}
				}()
			}
			wg.Wait()
			if org.Features != nil {
				t.Errorf("%s describe initialized the feature profile", object)
			}
		})
	}
}
