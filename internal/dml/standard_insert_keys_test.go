package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE default_writes/org.tsv:4-6,9-11,14-16,19-21 istest 50.0,62.0,67.0,68.0
func TestStandardInsertKeysSurvivePartialFailures(t *testing.T) {
	org := fileTestOrg()
	for _, object := range []string{"EmailTemplate", "ServiceResource", "Workload"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	check := func(results []Result, codes ...string) {
		t.Helper()
		if len(results) != len(codes) {
			t.Fatalf("got %d results, want %d", len(results), len(codes))
		}
		for i, code := range codes {
			if results[i].Success != (code == "") || results[i].StatusCode != code {
				t.Errorf("row %d got %s (%s), want %q", i, results[i].StatusCode, results[i].Error, code)
			}
		}
	}
	t.Run("template", func(t *testing.T) {
		template := func(name, key string) storage.Record {
			return storage.Record{Object: "EmailTemplate", Fields: map[string]storage.Value{
				"Name": storage.StringValue(name), "DeveloperName": storage.StringValue(key),
				"TemplateType": storage.StringValue("text"), "FolderId": storage.IDValue(storage.DefaultUserID),
			}}
		}
		first := template("First", "Welcome")
		bad := template("No folder", "Welcome")
		delete(bad.Fields, "FolderId")
		bad.ExplicitNulls = map[string]bool{"FolderId": true}
		results := engine.Insert([]storage.Record{bad, first, template("Another", "WELCOME"), template("First", "Reminder")})
		check(results, "INVALID_CROSS_REFERENCE_KEY", "", "DUPLICATE_DEVELOPER_NAME", "")
		fresh := NewEngine(&org)
		check(fresh.Insert([]storage.Record{first}), "DUPLICATE_DEVELOPER_NAME")
		if !slices.Equal(results[2].Fields, []string{"DeveloperName"}) {
			t.Errorf("duplicate fields %v", results[2].Fields)
		}
	})
	t.Run("resource", func(t *testing.T) {
		resource := func(name string) storage.Record {
			return storage.Record{Object: "ServiceResource", Fields: map[string]storage.Value{
				"Name": storage.StringValue(name), "RelatedRecordId": storage.IDValue(storage.DefaultUserID),
			}}
		}
		missing := resource("")
		delete(missing.Fields, "Name")
		rows := engine.Insert([]storage.Record{missing, resource("Original"), resource("Duplicate")})
		check(rows, "REQUIRED_FIELD_MISSING", "", "DUPLICATE_VALUE")
		fresh := NewEngine(&org)
		check(fresh.Insert([]storage.Record{resource("Later")}), "DUPLICATE_VALUE")
		if rows[1].ID == "" || rows[2].Error != "duplicate value found: RelatedRecordId duplicates value on record with id: "+string(rows[1].ID) {
			t.Errorf("duplicate did not identify the saved resource: %s", rows[2].Error)
		}
	})
	t.Run("workload", func(t *testing.T) {
		rows := engine.Insert([]storage.Record{{Object: "Workload"}, {Object: "Workload", Fields: map[string]storage.Value{"Name": storage.StringValue("Hours")}}})
		check(rows, "REQUIRED_FIELD_MISSING", "REQUIRED_FIELD_MISSING")
		if !slices.Equal(rows[0].Fields, []string{"Name", "StartDateTime", "EndDateTime"}) || !slices.Equal(rows[1].Fields, []string{"StartDateTime", "EndDateTime"}) {
			t.Errorf("missing fields %v and %v", rows[0].Fields, rows[1].Fields)
		}
	})
}
