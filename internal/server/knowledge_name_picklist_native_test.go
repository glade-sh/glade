package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestKnowledgeNameTypeRESTNativeConformance(t *testing.T) {
	const capture = "../storage/testdata/knowledge_entity_picklist_rest/org.tsv"
	probe, err := os.Open(capture)
	if err != nil {
		t.Fatal(err)
	}
	defer probe.Close()
	reader := csv.NewReader(probe)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	handlers := make(map[string]*Server)
	for shape, features := range map[string][]string{
		"control":  nil,
		"currency": {"MultiCurrency"},
		"enabled":  {"Knowledge", "KnowledgeEnabled"},
	} {
		org := storage.NewOrgState()
		storage.ApplyOrgShape(&org, features)
		def := storage.ObjectDefinition{APIName: "Name"}
		storage.EnsureStandardObjectFieldsForFeatures(&def, org.Features)
		org.Objects["Name"] = storage.ObjectState{Definition: def}
		handlers[shape] = New(&org)
	}

	type picklistState struct {
		Label   json.RawMessage `json:"label"`
		Value   string          `json:"value"`
		Active  bool            `json:"active"`
		Default bool            `json:"defaultValue"`
	}
	count := 0
	for _, row := range rows[1:] {
		if row[2] != "rest-describe" || row[3] != "Name.Type" {
			continue
		}
		count++
		check := func(t *testing.T, handler *Server) {
			t.Helper()
			if handler == nil {
				t.Fatalf("unknown capture shape %q", row[0])
			}
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+row[1]+"/sobjects/Name/describe", nil)
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK || row[4] != "OK" {
				t.Fatalf("describe status %d, native %s", rec.Code, row[4])
			}
			var want []picklistState
			if err := json.Unmarshal([]byte(row[5]), &want); err != nil {
				t.Fatal(err)
			}
			var result struct {
				Fields []struct {
					Name   string          `json:"name"`
					Values []picklistState `json:"picklistValues"`
				} `json:"fields"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			var got []picklistState
			found := false
			for _, field := range result.Fields {
				if field.Name != "Type" {
					continue
				}
				found = true
				for _, value := range field.Values {
					if value.Value == "Knowledge__ka" || value.Value == "Knowledge__kav" {
						got = append(got, value)
					}
				}
			}
			if !found {
				t.Fatal("Name.Type is missing")
			}
			if !slices.EqualFunc(got, want, func(a, b picklistState) bool {
				return a.Value == b.Value && bytes.Equal(a.Label, b.Label) && a.Active == b.Active && a.Default == b.Default
			}) {
				encoded, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				t.Errorf("Name.Type Knowledge entries = %s, want %s", encoded, row[5])
			}
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			check(t, handlers[row[0]])
		})
		if row[0] == "enabled" && row[1] == "68.0" {
			t.Run("saved-enabled/68.0", func(t *testing.T) {
				org := handlers["enabled"].Org.Clone()
				def := org.Objects["Name"].Definition
				field := def.Fields["Type"]
				field.PicklistValues = slices.DeleteFunc(slices.Clone(field.PicklistValues), func(entry storage.PicklistValue) bool {
					return entry.Value == "Knowledge__ka" || entry.Value == "Knowledge__kav"
				})
				def.Fields["Type"] = field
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
				check(t, New(&loaded))
			})
		}
	}
	if count != 57 {
		t.Fatalf("checked %d native captures, want 57", count)
	}
}
