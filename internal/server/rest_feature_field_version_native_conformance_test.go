package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const (
	alternativeObject = "MutingPermissionSet"
	alternativeField  = "PermissionsAccessEinsteinAutofill"
)

// The standard_feature_fields capture records this field absent at 62.0 in both
// enabling groups. The 67.0 feature attribution records it in each group.
func TestRESTDescribeAlternativeFeatureFieldVersionNativeConformance(t *testing.T) {
	for _, feature := range []string{"HealthCloud", "PublicSectorAccess"} {
		t.Run(feature, func(t *testing.T) {
			org := storage.NewOrgState()
			org.Features = []string{feature}
			storage.EnsureStandardObject(&org, alternativeObject)
			handler := New(&org)
			checkAlternativeDescribeField(t, handler, "62.0", false)
			checkAlternativeDescribeField(t, handler, "67.0", true)
		})
	}
}

// NATIVE the version sweep describes this field at 65.0 and 68.0 in at least one enabling group
// internal/storage/testdata/standard_feature_fields/feature_fields.tsv anonymous 65.0 68.0
// The sweep kept only the union across the groups, so both groups follow it,
// whether the catalog or the project supplies the field.
func TestRESTDescribeAlternativeFeatureFieldUnionPresenceNativeConformance(t *testing.T) {
	for _, feature := range []string{"HealthCloud", "PublicSectorAccess"} {
		for _, source := range []string{"catalog", "project"} {
			t.Run(feature+"/"+source, func(t *testing.T) {
				org := storage.NewOrgState()
				org.Features = []string{feature}
				if source == "project" {
					org.Objects[alternativeObject] = storage.ObjectState{Definition: storage.ObjectDefinition{
						APIName: alternativeObject,
						Fields: map[string]storage.Field{
							alternativeField: {APIName: alternativeField, Type: storage.FieldBoolean},
						},
					}}
				}
				storage.EnsureStandardObject(&org, alternativeObject)
				handler := New(&org)
				checkDescribeField(t, handler, alternativeObject, alternativeField, "65.0", true)
				checkDescribeField(t, handler, alternativeObject, alternativeField, "68.0", true)
			})
		}
	}
}

// An org saved before field provenance existed keeps an overlay marker and no
// record of which fields the project supplied. Its fields stay described.
func TestRESTDescribeKeepsPersistedProjectFieldWithoutProvenance(t *testing.T) {
	const object, field = "DecisionTable", "IsVersioned"
	org := storage.NewOrgState()
	org.Features = []string{"HealthCloud"}
	org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: object,
		Fields:  map[string]storage.Field{field: {APIName: field, Type: storage.FieldBoolean}},
	}}
	storage.EnsureStandardObject(&org, object)
	state := org.Objects[object]
	state.Definition = state.Definition.Clone()
	marked := false
	for key := range state.Definition.Metadata {
		if strings.HasPrefix(key, "__glade_standard_configured_policy_fields") {
			delete(state.Definition.Metadata, key)
		} else if key == "__glade_standard_fields_overlay" {
			marked = true
		}
	}
	if !marked {
		t.Fatal("definition has no overlay marker")
	}
	org.Objects[object] = state
	saved, err := json.Marshal(org)
	if err != nil {
		t.Fatal(err)
	}
	loaded := storage.NewOrgState()
	if err := json.Unmarshal(saved, &loaded); err != nil {
		t.Fatal(err)
	}
	if storage.StandardFieldPolicyPreservesConfiguredField(loaded.Objects[object].Definition, field) {
		t.Fatal("loaded definition unexpectedly records field provenance")
	}
	checkDescribeField(t, New(&loaded), object, field, "68.0", true)
}

func checkAlternativeDescribeField(t *testing.T, handler http.Handler, api string, want bool) {
	t.Helper()
	checkDescribeField(t, handler, alternativeObject, alternativeField, api, want)
}

func checkDescribeField(t *testing.T, handler http.Handler, object, field, api string, want bool) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/sobjects/"+object+"/describe", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("v%s describe status = %d, want 200", api, response.Code)
	}
	var payload struct {
		Fields []struct{ Name string }
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	for _, row := range payload.Fields {
		if row.Name == field {
			if !want {
				t.Errorf("v%s describe unexpectedly includes %s.%s", api, object, field)
			}
			return
		}
	}
	if want {
		t.Errorf("v%s describe missing %s.%s", api, object, field)
	}
}
