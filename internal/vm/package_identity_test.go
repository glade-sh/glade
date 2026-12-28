package vm

import "testing"

func TestPackageRelationshipIdentity(t *testing.T) {
	for _, tc := range []struct {
		declared, requested string
		want                bool
	}{
		{"Link__r", "other__Link__r", false},
		{"lib__Link__r", "other__Link__r", false},
		{"Link__r", "own__Link__r", true},
		{"lib__Link__r", "lib__Link__r", true},
		{"lib__Link__r", "Link__r", true},
	} {
		if got := vmRelationshipNameMatches("own", tc.declared, tc.requested); got != tc.want {
			t.Errorf("%s matches %s = %t", tc.declared, tc.requested, got)
		}
	}
}
