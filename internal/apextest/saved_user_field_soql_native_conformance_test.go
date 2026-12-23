package apextest

import (
	"fmt"
	"reflect"
	"testing"
)

// A saved test in a default Developer org sees User.UserPermissionsJigsawProspectingUser
// in describe, and SOQL accepts it on the same route. The rc-042 describe inventory
// added the field without the matching query column.
func TestSavedUserFieldDescribeAndQueryNativeConformance(t *testing.T) {
	runInnerTypeNativeRoutes(t, "saved_user_field_soql_dynamic", "UserFieldProbeTest", []string{"isTest"}, nil, "50.0", "62.0", "67.0", "68.0")
}

func TestSavedUserFieldInlineQueryNativeConformance(t *testing.T) {
	runInnerTypeNativeRoutes(t, "saved_user_field_soql_static", "UserFieldStaticTest", []string{"isTest"}, nil, "50.0", "62.0", "67.0", "68.0")
}

// Every User field that describe lists is a column in every kind of query, also
// through a parent path and in a child query. Glade still locks User rows, which
// Salesforce refuses for every User query.
func TestDescribedUserFieldQueriesNativeConformance(t *testing.T) {
	var apis []string
	for version := 50; version <= 68; version++ {
		apis = append(apis, fmt.Sprintf("%d.0", version))
	}
	compare := func(t *testing.T, got, want any) {
		glade, native := got.(map[string]any), want.(map[string]any)
		if glade["c_forUpdate"] != "ok 1 j=false" {
			t.Errorf("c_forUpdate: Glade %v; compare it with native %v again", glade["c_forUpdate"], native["c_forUpdate"])
		}
		for key, value := range native {
			if key != "c_forUpdate" && !reflect.DeepEqual(glade[key], value) {
				t.Errorf("%s: Glade %v, native %v", key, glade[key], value)
			}
		}
	}
	runInnerTypeNativeRoutes(t, "described_user_field_queries", "DescribedUserProbeTest", []string{"isTest"}, compare, apis...)
}

// A loadDefaults Opportunity keeps its read-only flags, and a user-mode insert
// reports them as inaccessible. The system-mode insert and Account control succeed.
func TestSavedLoadDefaultsUserModeInsertNativeConformance(t *testing.T) {
	runInnerTypeNativeRoutes(t, "saved_standard_load_defaults_user_mode", "OppDefaultsProbeTest", []string{"isTest"}, nil, "50.0", "62.0", "67.0", "68.0")
}
