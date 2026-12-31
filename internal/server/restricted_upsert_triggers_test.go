package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

// An upsert of a user who is not an administrator runs the triggers for the
// rows that this user may save, and for no others.
func TestRestrictedUpsertRunsTriggers(t *testing.T) {
	setup := func(t *testing.T, kind storage.FieldType, hiddenKey storage.Value) signedInFixture {
		f := signedInServer(t, "Standard User", "68.0", 1)
		deployEntryTrigger(t, f)
		org := f.s.Org
		obj := org.Objects["Entry__c"]
		obj.Definition = obj.Definition.Clone()
		field := obj.Definition.Fields["Visible__c"]
		field.ExternalID, field.Type = true, kind
		obj.Definition.Fields["Visible__c"] = field
		obj.Records[f.hidden].Fields["Visible__c"] = hiddenKey
		delete(obj.Records[f.visible].Fields, "Visible__c")
		org.Objects["Entry__c"] = obj
		storage.RebuildObjectIndexes(org, "Entry__c")
		return f
	}
	named := func(f signedInFixture, name string) (found storage.Record) {
		for _, row := range f.s.Org.Objects["Entry__c"].Records {
			if row.Fields["Name"].String == name {
				found = row
			}
		}
		return found
	}
	unchanged := func(t *testing.T, f signedInFixture) {
		t.Helper()
		row := f.s.Org.Objects["Entry__c"].Records[f.hidden]
		if row.Fields["Name"].String != "Invisible" || row.Fields["Secret__c"].String != "Hidden" {
			t.Errorf("the hidden record changed: %+v", row.Fields)
		}
	}

	t.Run("one record", func(t *testing.T) {
		f := setup(t, storage.FieldString, storage.StringValue("Other"))
		rows := len(f.s.Org.Objects["Entry__c"].Records)
		for _, step := range []struct {
			key, body string
			status    int
			answer    string
			name      string // the record to look at
			stamp     string
		}{
			{"new", `{"Name":"Added"}`, 201, `"created":true`, "Added", "created"},
			{"new", `{"Name":"Edited"}`, 200, `"created":false`, "Edited", "changed"},
			{"new", `{"Name":"Blocked"}`, 400, "Blocked by trigger", "Edited", "changed"},
			{"blocked", `{"Name":"Blocked"}`, 400, "Blocked by trigger", "Edited", "changed"},
			{"new", `{"Name":"Denied","Secret__c":"mine"}`, 400, "Secret__c", "Edited", "changed"},
			{"Other", `{"Name":"Taken"}`, 404, "NOT_FOUND", "Invisible", "Hidden"},
		} {
			w := f.request("PATCH", "sobjects/Entry__c/Visible__c/"+step.key, step.body)
			if w.Code != step.status || !strings.Contains(w.Body.String(), step.answer) {
				t.Errorf("%s %s = HTTP %d: %s", step.key, step.body, w.Code, w.Body)
			}
			if got := named(f, step.name).Fields["Secret__c"].String; got != step.stamp {
				t.Errorf("after %s %s: the trigger wrote %q, want %q", step.key, step.body, got, step.stamp)
			}
		}
		if got := len(f.s.Org.Objects["Entry__c"].Records); got != rows+1 {
			t.Errorf("%d records, want %d", got, rows+1)
		}
		unchanged(t, f)
	})

	t.Run("collection", func(t *testing.T) {
		f := setup(t, storage.FieldString, storage.StringValue("Other"))
		w := f.request("PATCH", "composite/sobjects/Entry__c/Visible__c", `{"records":[
			{"Name":"One","Visible__c":"a"},{"Name":"Taken","Visible__c":"other"},{"Name":"Blocked","Visible__c":"b"},{"Name":"Two","Visible__c":"c"}]}`)
		var results []struct {
			Success bool
			Errors  []struct{ StatusCode, Message string }
		}
		if err := json.Unmarshal(w.Body.Bytes(), &results); err != nil || len(results) != 4 {
			t.Fatalf("HTTP %d: %s", w.Code, w.Body)
		}
		if !results[0].Success || results[1].Success || results[2].Success || !results[3].Success ||
			results[1].Errors[0].StatusCode != "NOT_FOUND" || !strings.Contains(results[2].Errors[0].Message, "Blocked by trigger") {
			t.Errorf("results = %s", w.Body)
		}
		for _, name := range []string{"One", "Two"} {
			if got := named(f, name).Fields["Secret__c"].String; got != "created" {
				t.Errorf("the trigger wrote %q on %s", got, name)
			}
		}
		unchanged(t, f)
	})

	// Rows are matched in their order and by the engine's own comparison, so
	// that a key never gets a second record. None of these keys is unique.
	t.Run("one record per key", func(t *testing.T) {
		text, number := storage.FieldString, storage.FieldDecimal
		for _, tc := range []struct {
			name    string
			kind    storage.FieldType
			stored  storage.Value // the key of the user's own record
			rows    [][]string    // Id, key, name
			want    []string      // the records with these names are left
			created []bool
		}{
			{"padded", text, storage.StringValue("K"), [][]string{{"", " K ", "Changed"}}, []string{"Changed"}, []bool{false}},
			{"other case", text, storage.StringValue("K"), [][]string{{"", "k", "Changed"}}, []string{"Changed"}, []bool{false}},
			{"changed key", text, storage.StringValue("old"), [][]string{{"<own>", "new", "First"}, {"", "new", "Second"}}, []string{"Second"}, []bool{false, false}},
			{"freed key", text, storage.StringValue("old"), [][]string{{"<own>", "new", "First"}, {"", "old", "Second"}}, []string{"First", "Second"}, []bool{false, true}},
			{"repeated number", number, storage.DecimalValue("1"), [][]string{{"", "7.5", "First"}, {"", "7.5", "Second"}}, []string{"Second", "Visible"}, []bool{true, false}},
			{"whole number", number, storage.DecimalValue("7"), [][]string{{"", "7", "Changed"}, {"", "8", "First"}, {"", "8", "Second"}}, []string{"Changed", "Second"}, []bool{false, true, false}},
			{"written number", number, storage.DecimalValue("7.50"), [][]string{{"", "7.5", "Changed"}}, []string{"Changed"}, []bool{false}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				f := setup(t, tc.kind, tc.stored)
				entries := f.s.Org.Objects["Entry__c"].Records
				hidden, own := entries[f.hidden], entries[f.visible]
				own.Fields["Visible__c"] = hidden.Fields["Visible__c"]
				delete(hidden.Fields, "Visible__c")
				data := [][]string{{"Id", "Visible__c", "Name"}}
				for _, row := range tc.rows {
					data = append(data, []string{strings.Replace(row[0], "<own>", string(f.visible), 1), row[1], row[2]})
				}
				req := httptest.NewRequest("POST", f.base+"jobs/ingest", nil)
				req.Header.Set("X-GLADE-User-Id", string(f.actor))
				results, ok := f.s.runBulkCSVRows(httptest.NewRecorder(), req, "upsert", "Entry__c", "Visible__c", data, true, nil)
				if !ok || len(results) != len(tc.created) {
					t.Fatalf("results = %+v", results)
				}
				for i, result := range results {
					if !result.Success || result.Created != tc.created[i] {
						t.Errorf("row %d = %+v, want created=%t", i, result, tc.created[i])
					}
				}
				var names []string
				for id, row := range f.s.Org.Objects["Entry__c"].Records {
					if id == f.hidden {
						continue
					}
					names = append(names, row.Fields["Name"].String)
					if name := row.Fields["Name"].String; name != "Visible" && row.Fields["Secret__c"].String == "Hidden" {
						t.Errorf("no trigger ran for %s", name)
					}
				}
				slices.Sort(names)
				if !slices.Equal(names, tc.want) {
					t.Errorf("records %q, want %q", names, tc.want)
				}
				unchanged(t, f)
			})
		}
	})

	t.Run("hidden number", func(t *testing.T) {
		for key, stored := range map[string]string{"7": "7", "7.5": "7.50"} {
			f := setup(t, storage.FieldDecimal, storage.DecimalValue(stored))
			w := f.request("PATCH", "composite/sobjects/Entry__c/Visible__c", fmt.Sprintf(`{"records":[{"Name":"Taken","Visible__c":%s}]}`, key))
			if !strings.Contains(w.Body.String(), "NOT_FOUND") {
				t.Errorf("key %s = HTTP %d: %s", key, w.Code, w.Body)
			}
			unchanged(t, f)
		}
	})
}

// A trigger on another object adds no second matching of the keys.
func TestRestrictedUpsertWithoutTriggersMatchesOnce(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	deployToSignedIn(t, f, "Elsewhere", `trigger Elsewhere on Vault__c (before insert) {}`)
	org := f.s.Org
	obj := org.Objects["Entry__c"]
	obj.Definition = obj.Definition.Clone()
	key := obj.Definition.Fields["Visible__c"]
	key.ExternalID = true
	obj.Definition.Fields["Visible__c"] = key
	org.Objects["Entry__c"] = obj
	r := f.s.withRequestAccess(httptest.NewRequest("PATCH", f.base, nil))
	r.Header.Set("X-GLADE-User-Id", string(f.actor))
	engine := f.s.newDMLEngine(r, org)
	matched := 0
	check := engine.CheckKey
	engine.CheckKey = func(object, field string, matches []storage.ID) *dml.Error {
		matched++
		return check(object, field, matches)
	}
	result := engine.UpsertWithExternalID([]storage.Record{{Object: "Entry__c", Fields: map[string]storage.Value{
		"Name": storage.StringValue("Added"), "Visible__c": storage.StringValue("new")}}}, "Visible__c")
	if len(result) != 1 || !result[0].Success || matched != 1 {
		t.Errorf("result = %+v after %d matches", result, matched)
	}
}
