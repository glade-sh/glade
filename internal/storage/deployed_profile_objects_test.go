package storage

import (
	"encoding/json"
	"testing"
)

// No later seed, reset or restore puts a stock row beside, or over, what a
// deployed profile file lists.
func TestDeployedProfileObjectsSurviveEverySeed(t *testing.T) {
	flags := map[string][6]bool{
		"Account": {true, false, false, false}, "Contact": {}, "Product2": {true, true, true, false}, "Campaign": {},
	}
	for _, tc := range []struct {
		namespace string
		want      map[string]string
	}{
		{"", map[string]string{"Account": "1000", "Contact": "", "Product2": "1110", "Campaign": ""}},
		// Glade 0.4.3 kept the Account and Contact rows of the Marketing User.
		{"myns", map[string]string{"Account": "1111", "Contact": "1111", "Product2": "1110", "Campaign": "0000"}},
	} {
		org := NewOrgState()
		org.Namespace = tc.namespace
		EnsureDeterministicPlatformData(&org)
		var set ID
		for id, record := range org.Objects["PermissionSet"].Records {
			if record.Fields["IsOwnedByProfile"].Boolean && org.Objects["Profile"].Records[record.Fields["ProfileId"].ID].Fields["Name"].String == "Marketing User" {
				set = id
			}
		}
		for object, listed := range flags {
			DeployProfileObjectPermission(&org, "Marketing User", set, object, listed)
		}
		check := func(when string) {
			t.Helper()
			got := map[string][]string{}
			for _, record := range org.Objects["ObjectPermissions"].Records {
				if record.Fields["ParentId"].ID != set {
					continue
				}
				text := ""
				for _, name := range []string{"Read", "Create", "Edit", "Delete"} {
					text += map[bool]string{true: "1", false: "0"}[record.Fields["Permissions"+name].Boolean]
				}
				object := record.Fields["SobjectType"].String
				got[object] = append(got[object], text)
			}
			for object, want := range tc.want {
				rows := got[object]
				if want == "" && len(rows) != 0 || want != "" && (len(rows) != 1 || rows[0] != want) {
					t.Errorf("namespace %q, %s: %s rows %v, want %q", tc.namespace, when, object, rows, want)
				}
			}
		}
		check("deployed")
		EnsureDeterministicPlatformData(&org)
		check("seeded again")
		data, err := json.Marshal(org)
		if err != nil {
			t.Fatal(err)
		}
		restored := NewOrgState()
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatal(err)
		}
		org = restored
		EnsureDeterministicPlatformData(&org)
		check("restored")
		ResetPlatformData(&org)
		check("reset")
	}
}
