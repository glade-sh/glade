package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

type nameTypeEntry struct {
	Label   *string `json:"label"`
	Value   string  `json:"value"`
	Active  bool    `json:"active"`
	Default bool    `json:"defaultValue"`
}

func describeNameTypeKnowledgeEntries(t *testing.T, org *storage.OrgState, version string) []nameTypeEntry {
	t.Helper()
	rec := httptest.NewRecorder()
	New(org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v"+version+"/sobjects/Name/describe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("describe status %d: %s", rec.Code, rec.Body.String())
	}
	var result struct {
		Fields []struct {
			Name   string          `json:"name"`
			Values []nameTypeEntry `json:"picklistValues"`
		} `json:"fields"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	var got []nameTypeEntry
	for _, field := range result.Fields {
		if field.Name != "Type" {
			continue
		}
		for _, value := range field.Values {
			if storage.IsKnowledgeArticleTypePicklistValue(value.Value) {
				got = append(got, value)
			}
		}
	}
	return got
}

func nameOrgForShape(features []string) storage.OrgState {
	org := storage.NewOrgState()
	storage.ApplyOrgShape(&org, features)
	def := storage.ObjectDefinition{APIName: "Name"}
	storage.EnsureStandardObjectFieldsForFeatures(&def, org.Features)
	org.Objects["Name"] = storage.ObjectState{Definition: def}
	return org
}

// A Knowledge__kav entry the org stores on Name.Type is not a catalog entry,
// even when it is unconfigured and its label is blank. At 9ac0d7e264 the REST
// describe returned it in every shape with its stored facets and the value as
// its label. Provenance, not the label, separates it from the catalog's
// entries, which stay gated by the captured shape.
func TestKnowledgeNameTypeRESTKeepsStoredBlankLabelEntry(t *testing.T) {
	stored := storage.PicklistValue{Value: "Knowledge__kav", Default: true}
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		for _, layout := range []string{"only-stored", "among-catalog"} {
			t.Run(shape+"/"+layout, func(t *testing.T) {
				org := nameOrgForShape(features)
				object := org.Objects["Name"]
				object.Definition = object.Definition.Clone()
				field := object.Definition.Fields["Type"]
				if field.PicklistValuesConfigured {
					t.Fatal("the stored entry must be unconfigured")
				}
				if layout == "only-stored" {
					field.PicklistValues = []storage.PicklistValue{stored}
				} else {
					values := append([]storage.PicklistValue(nil), field.PicklistValues...)
					replaced := false
					for i := range values {
						if values[i].Value == stored.Value {
							values[i], replaced = stored, true
						}
					}
					if !replaced {
						t.Fatal("catalog Name.Type has no Knowledge__kav entry to replace")
					}
					field.PicklistValues = values
				}
				object.Definition.Fields["Type"] = field
				org.Objects["Name"] = object

				// The stored entry also keeps its provenance through a save.
				store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
				if err != nil {
					t.Fatal(err)
				}
				defer store.Close()
				if err := store.Save(org); err != nil {
					t.Fatal(err)
				}
				loaded, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				for name, state := range map[string]*storage.OrgState{"live": &org, "loaded": &loaded} {
					got := describeNameTypeKnowledgeEntries(t, state, "67.0")
					var kav []nameTypeEntry
					for _, entry := range got {
						if entry.Value == "Knowledge__kav" {
							kav = append(kav, entry)
						} else if shape != "enabled" {
							t.Errorf("%s: catalog entry %s listed outside the enabled shape", name, entry.Value)
						} else if entry.Label != nil || !entry.Active || entry.Default {
							t.Errorf("%s: catalog entry %s lost its captured facets: %+v", name, entry.Value, entry)
						}
					}
					if len(kav) != 1 {
						t.Fatalf("%s: stored Knowledge__kav listed %d times, 9ac0d7e264 listed it once", name, len(kav))
					}
					if kav[0].Label == nil || *kav[0].Label != "Knowledge__kav" || kav[0].Active || !kav[0].Default {
						t.Fatalf("%s: stored Knowledge__kav = %+v, 9ac0d7e264 returned label Knowledge__kav, inactive, default", name, kav[0])
					}
				}
			})
		}
	}
}

// The catalog's own entries keep their provenance through a save, so a
// reloaded control or currency org still omits them as the captures do.
func TestKnowledgeNameTypeRESTCatalogEntriesStayGatedAfterSave(t *testing.T) {
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		t.Run(shape, func(t *testing.T) {
			org := nameOrgForShape(features)
			store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "org.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			loaded, err := store.Load()
			if err != nil {
				t.Fatal(err)
			}
			got := describeNameTypeKnowledgeEntries(t, &loaded, "67.0")
			want := 0
			if shape == "enabled" {
				want = 2
			}
			if len(got) != want {
				t.Fatalf("reloaded %s org lists %d Knowledge entries, captures list %d", shape, len(got), want)
			}
			for _, entry := range got {
				if entry.Label != nil || !entry.Active || entry.Default {
					t.Errorf("reloaded entry %s = %+v, capture has a null label, active, not default", entry.Value, entry)
				}
			}

			t.Run("with-stored-entry", func(t *testing.T) {
				// The native profiles only cover the catalog entries. Exercise
				// the local save contract by appending a stored entry with the
				// same value and facets as a catalog entry.
				const storedValue = "Knowledge__kav"
				state := org.Objects["Name"]
				state.Definition = state.Definition.Clone()
				field := state.Definition.Fields["Type"]
				field.PicklistValues = append(field.PicklistValues, storage.PicklistValue{Value: storedValue, Active: true})
				state.Definition.Fields["Type"] = field
				org.Objects["Name"] = state

				if err := store.Save(org); err != nil {
					t.Fatal(err)
				}
				saved, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				entries := describeNameTypeKnowledgeEntries(t, &saved, "67.0")
				var storedCount, catalogCount int
				for _, entry := range entries {
					switch entry.Value {
					case storedValue:
						storedCount++
						if entry.Label == nil || *entry.Label != storedValue || !entry.Active || entry.Default {
							t.Errorf("reloaded stored entry = %+v, want its saved facets and value as label", entry)
						}
					case "Knowledge__ka":
						catalogCount++
						if entry.Label != nil || !entry.Active || entry.Default {
							t.Errorf("reloaded catalog entry = %+v, capture has a null label, active, not default", entry)
						}
					}
				}
				if storedCount != 1 {
					t.Errorf("reloaded %s org lists %d stored %s entries, want 1", shape, storedCount, storedValue)
				}
				wantCatalog := 0
				if shape == "enabled" {
					wantCatalog = 1
				}
				if catalogCount != wantCatalog {
					t.Errorf("reloaded %s org lists %d Knowledge__ka entries, capture lists %d", shape, catalogCount, wantCatalog)
				}
			})
		})
	}
}
