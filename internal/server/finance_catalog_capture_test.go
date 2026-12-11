package server

import (
	"compress/gzip"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func capturedRESTDescriptions(t *testing.T, profile, api, access string) map[string]json.RawMessage {
	t.Helper()
	const captures = "../apextest/testdata/conformance/standard_describe_profiles"
	file, err := os.Open(filepath.Join(captures, profile, "api"+api, access, "describes.json.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	var bundle struct{ Describes map[string]json.RawMessage }
	if err := json.NewDecoder(gz).Decode(&bundle); err != nil {
		t.Fatal(err)
	}
	return bundle.Describes
}

func TestFinanceTransactionRESTCatalogBeforeAndAfterInstall(t *testing.T) {
	checkCapturedRESTObject(t, "FinanceTransaction")
}

func checkCapturedRESTObject(t *testing.T, name string) {
	t.Helper()
	const captures = "../apextest/testdata/conformance/standard_describe_profiles"
	type field struct {
		Name, Label, Type                                                                     string
		Nillable, Createable, Updateable, Filterable, Sortable, Groupable, RestrictedPicklist bool
		Precision, Scale                                                                      int
	}
	type relationship struct {
		ChildSObject, Field             string
		RelationshipName                *string
		CascadeDelete, RestrictedDelete bool
	}
	type describe struct {
		ChildRelationships                                       []relationship
		Name, Label, LabelPlural, KeyPrefix                      string
		Queryable, Searchable, Createable, Updateable, Deletable bool
		Fields                                                   []field
	}
	for _, profile := range []string{"P0", "PU"} {
		for _, api := range []string{"62", "67"} {
			t.Run(name+"/"+profile+"/"+api, func(t *testing.T) {
				describes := capturedRESTDescriptions(t, profile, api, "default")
				var want describe
				if err := json.Unmarshal(describes[name], &want); err != nil {
					t.Fatal(err)
				}
				org := storage.NewOrgState()
				storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(captures, "profiles", profile+".json")))
				h := New(&org)
				defer h.Close()
				for _, state := range []string{"cold", "installed"} {
					if state == "installed" {
						storage.EnsureStandardObject(&org, name)
					}
					r := httptest.NewRecorder()
					h.ServeHTTP(r, httptest.NewRequest("GET", "/services/data/v"+api+".0/sobjects/"+name+"/describe", nil))
					if r.Code != 200 {
						t.Errorf("%s returned %d", state, r.Code)
						continue
					}
					var got describe
					if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
						t.Fatal(err)
					}
					checkRESTDescribeMetadata(t, state, r.Body.Bytes(), describes[name])
					if got.Name != want.Name || got.Label != want.Label || got.LabelPlural != want.LabelPlural || got.KeyPrefix != want.KeyPrefix || got.Queryable != want.Queryable || got.Searchable != want.Searchable || got.Createable != want.Createable || got.Updateable != want.Updateable || got.Deletable != want.Deletable {
						t.Errorf("%s object metadata differs from native", state)
					}
					if len(got.ChildRelationships) != len(want.ChildRelationships) {
						t.Errorf("%s got %d child relationships, want %d", state, len(got.ChildRelationships), len(want.ChildRelationships))
					}
					for _, rel := range want.ChildRelationships {
						if !slices.ContainsFunc(got.ChildRelationships, func(other relationship) bool { return reflect.DeepEqual(rel, other) }) {
							t.Errorf("%s missing native relationship from %s.%s", state, rel.ChildSObject, rel.Field)
						}
					}
					if len(got.Fields) != len(want.Fields) {
						t.Errorf("%s got %d fields, want %d", state, len(got.Fields), len(want.Fields))
					}
					byName := make(map[string]field, len(got.Fields))
					for _, f := range got.Fields {
						byName[f.Name] = f
					}
					for _, f := range want.Fields {
						if byName[f.Name] != f {
							t.Errorf("%s %s got %+v, want %+v", state, f.Name, byName[f.Name], f)
						}
					}
				}
			})
		}
	}
}

// The PU default REST descriptions include this standard field on both objects.
func TestPUCurrencyRESTUsesCapturedWireType(t *testing.T) {
	const captures = "../apextest/testdata/conformance/standard_describe_profiles"
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			describes := capturedRESTDescriptions(t, "PU", api, "default")
			org := storage.NewOrgState()
			storage.ApplyProjectOrgShape(&org, scorecardDefinitionFeatures(t, filepath.Join(captures, "profiles", "PU.json")))
			h := New(&org)
			defer h.Close()
			type object struct{ Fields []struct{ Name, Type string } }
			currencyType := func(d object) string {
				for _, f := range d.Fields {
					if f.Name == "CurrencyIsoCode" {
						return f.Type
					}
				}
				return ""
			}
			for _, name := range []string{"Account", "Opportunity"} {
				var want object
				if err := json.Unmarshal(describes[name], &want); err != nil {
					t.Fatal(err)
				}
				r := httptest.NewRecorder()
				h.ServeHTTP(r, httptest.NewRequest("GET", "/services/data/v"+api+".0/sobjects/"+name+"/describe", nil))
				if r.Code != 200 {
					t.Fatalf("%s returned %d", name, r.Code)
				}
				var got object
				if err := json.Unmarshal(r.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if expected, actual := currencyType(want), currencyType(got); expected == "" || actual != expected {
					t.Errorf("%s currency type = %q, want %q", name, actual, expected)
				}
			}
		})
	}
}

// Compare every native property, including nulls and the order of the fields.
func checkRESTDescribeMetadata(t *testing.T, phase string, got, want []byte) {
	t.Helper()
	decode := func(body []byte) (map[string]any, map[string]map[string]any) {
		t.Helper()
		var object map[string]any
		if err := json.Unmarshal(body, &object); err != nil {
			t.Fatal(err)
		}
		fields := make(map[string]map[string]any)
		var order []string
		for _, item := range object["fields"].([]any) {
			field := item.(map[string]any)
			name := field["name"].(string)
			fields[name] = field
			order = append(order, name)
		}
		object["fields"] = order
		return object, fields
	}
	compare := func(name string, actual, native map[string]any) {
		t.Helper()
		for key, expected := range native {
			if value, ok := actual[key]; !ok || !reflect.DeepEqual(value, expected) {
				t.Errorf("%s %s.%s differs from native (present %t)", phase, name, key, ok)
			}
		}
	}
	object, fields := decode(got)
	native, nativeFields := decode(want)
	compare(native["name"].(string), object, native)
	for name, field := range nativeFields {
		compare(name, fields[name], field)
	}
}
