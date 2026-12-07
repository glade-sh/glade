package storage

import "testing"

// Repeated describe preparation for fields whose picklists carry entity names.
func BenchmarkKnowledgeEntityPicklistWarmOverlay(b *testing.B) {
	for _, tc := range []struct {
		name     string
		features []string
	}{{"knowledge", []string{"Knowledge", "KnowledgeEnabled"}}, {"control", nil}} {
		b.Run(tc.name, func(b *testing.B) {
			defs := []ObjectDefinition{{APIName: "ListView"}, {APIName: "ListViewChart"}, {APIName: "Macro"}, {APIName: "ObjectPermissions"}, {APIName: "RecordType"}, {APIName: "UserListView"}, {APIName: "WebLink"}}
			for i := range defs {
				EnsureStandardObjectFieldsForFeatures(&defs[i], tc.features)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := range defs {
					EnsureStandardObjectFieldsForFeatures(&defs[j], tc.features)
				}
			}
		})
	}
}
