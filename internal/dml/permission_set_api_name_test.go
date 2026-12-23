package dml

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const wantPermissionSetAPINameMessage = "API Name: The Permission Set API Name can only contain underscores and alphanumeric characters. It must be unique, begin with a letter, not include spaces, not end with an underscore, and not contain two consecutive underscores."

func permissionSetNameRecord(name string) storage.Record {
	return storage.Record{Object: "PermissionSet", Fields: map[string]storage.Value{
		"Name": storage.StringValue(name), "Label": storage.StringValue("Synthetic label"),
	}}
}

func assertPermissionSetNameResult(t *testing.T, result Result, name string, wantRejected bool) {
	t.Helper()
	if !wantRejected {
		if !result.Success {
			t.Fatalf("Name %q rejected: %s %s", name, result.StatusCode, result.Error)
		}
		return
	}
	if result.Success || result.StatusCode != "FIELD_INTEGRITY_EXCEPTION" || result.Error != wantPermissionSetAPINameMessage ||
		len(result.Fields) != 1 || result.Fields[0] != "Name" {
		t.Fatalf("Name %q result=%#v", name, result)
	}
}

// NATIVE psa-loaded internal/apextest/testdata/conformance/permission_set_assignment_loaded/org.tsv:2-11 istest,anonymous 50.0,62.0,66.0,67.0,68.0
// NATIVE psa-name internal/apextest/testdata/conformance/permission_set_loaded_routes/org.tsv:2-4 istest 50.0,62.0,68.0
// NATIVE psa-name-non-ascii internal/apextest/testdata/conformance/permission_set_api_name_non_ascii/org.tsv:2-4 istest 50.0,62.0,68.0
// One insert per captured condition.
func TestPermissionSetAPINameRules(t *testing.T) {
	for _, tc := range []struct {
		name     string
		rejected bool
	}{
		{"zz null probe", true}, // space
		{"a-b", true},           // hyphen
		{"1abc", true},          // leading digit
		{"abc_", true},          // trailing underscore
		{"a__b", true},          // two consecutive underscores
		{"zz_null_probe", false},
		{"Synthetic2Name", false},
		{"Nomé", true}, // non-ASCII, PswName nameValues
		{"Ab名前", true}, // non-ASCII, PswNonAscii
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := permissionGroupProjectionOrg()
			engine := NewEngine(&org)
			results := engine.Insert([]storage.Record{permissionSetNameRecord(tc.name)})
			if len(results) != 1 {
				t.Fatalf("results=%#v", results)
			}
			assertPermissionSetNameResult(t, results[0], tc.name, tc.rejected)
		})
	}
}

// A bulk insert rejects only the failing rows. An update checks a supplied
// Name, and an update without Name is not checked.
func TestPermissionSetAPINameInsertAndUpdate(t *testing.T) {
	org := permissionGroupProjectionOrg()
	engine := NewEngine(&org)
	inserted := engine.Insert([]storage.Record{permissionSetNameRecord("zz null probe"), permissionSetNameRecord("zz_valid_probe"), permissionSetNameRecord("1abc")})
	if len(inserted) != 3 {
		t.Fatalf("insert results=%#v", inserted)
	}
	assertPermissionSetNameResult(t, inserted[0], "zz null probe", true)
	assertPermissionSetNameResult(t, inserted[1], "zz_valid_probe", false)
	assertPermissionSetNameResult(t, inserted[2], "1abc", true)
	id := inserted[1].ID

	updated := engine.Update([]storage.Record{{Object: "PermissionSet", ID: id, Fields: map[string]storage.Value{"Name": storage.StringValue("aa null probe")}}})
	assertPermissionSetNameResult(t, updated[0], "aa null probe", true)
	if got := org.Objects["PermissionSet"].Records[id].Fields["Name"]; got.String != "zz_valid_probe" {
		t.Fatalf("rejected update changed Name to %#v", got)
	}

	updated = engine.Update([]storage.Record{{Object: "PermissionSet", ID: id, Fields: map[string]storage.Value{"Label": storage.StringValue("Relabelled")}}})
	if !updated[0].Success {
		t.Fatalf("update without Name=%#v", updated[0])
	}
}

// The rule is keyed on PermissionSet. A public group's Name keeps its own
// rules.
func TestPermissionSetAPINameLeavesGroupsAlone(t *testing.T) {
	org := permissionGroupProjectionOrg()
	storage.EnsureStandardObject(&org, "Group")
	engine := NewEngine(&org)
	results := engine.Insert([]storage.Record{{Object: "Group", Fields: map[string]storage.Value{
		"Name": storage.StringValue("zz null probe"), "Type": storage.StringValue("Regular"),
	}}})
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("group insert=%#v", results)
	}
}
