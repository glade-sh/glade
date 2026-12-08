package vm

import (
	"testing"
)

func TestCustomFieldWithoutTwinKeepsBaselineAliases(t *testing.T) {
	for _, candidate := range []string{"Count__c", "count__c", "pkg__Count__c"} {
		t.Run(candidate, func(t *testing.T) {
			machine, row := customFieldHotpathFixture()
			row.Fields[candidate] = Int(7)
			_, baseline := customFieldHotpathFixture()
			baseline.Fields[candidate] = Int(7)
			setExplicitSObjectField(&baseline, "Count__c", Int(8))
			machine.setExplicitSObjectFieldValue(&row, "Count__c", Int(8))
			for _, field := range []string{"Name", "Count__c", "count__c", "pkg__Count__c"} {
				got, gotOK := row.Fields[field]
				want, wantOK := baseline.Fields[field]
				if gotOK != wantOK || got.Kind != want.Kind || got.Int != want.Int || got.Text != want.Text || isExplicitSObjectField(row, field) != isExplicitSObjectField(baseline, field) {
					t.Fatalf("field %s differs from baseline", field)
				}
			}
		})
	}
}
