package storage

import "testing"

// NATIVE standard_catalog_additions/capacity.tsv:2-20. The unsupported
// object error precedes both field and relationship lookup.
func TestMessagingLookupQueryObject(t *testing.T) {
	for _, tc := range []struct {
		api string
		ok  bool
	}{{"54.0", false}, {"55.0", true}, {"68.0", true}} {
		fields := MessagingLookupSchemaFields("WorkCapacityLimit", tc.api)
		if available := fields[""].DynamicQuery; available == nil || *available != tc.ok {
			t.Errorf("%s: want root query availability %t", tc.api, tc.ok)
		}
		if present := fields["serviceterritoryid"].Present; present == nil || *present != tc.ok {
			t.Errorf("%s: want lookup presence %t", tc.api, tc.ok)
		}
	}
}
