package storage

import "testing"

func TestProfileOwnedPermissionSetLabels(t *testing.T) {
	for _, row := range []struct {
		name         string
		labelsByName bool
		matches      int
	}{
		{name: "earlier", matches: 7},
		{name: "later", labelsByName: true, matches: 38},
	} {
		t.Run(row.name, func(t *testing.T) {
			org := NewOrgState()
			EnsureDeterministicPlatformData(&org)
			if row.labelsByName {
				ApplyProfilePermissionSetNameLabels(&org)
			}
			var profiles, matches int
			for _, set := range org.Objects["PermissionSet"].Records {
				if !set.Fields["IsOwnedByProfile"].Boolean {
					continue
				}
				profiles++
				if set.Fields["Name"].String == "X"+set.Fields["Label"].String {
					matches++
				}
			}
			if profiles != 38 || matches != row.matches {
				t.Fatalf("profile sets with the native name and label relationship: %d of %d, want %d of 38", matches, profiles, row.matches)
			}
		})
	}
}
