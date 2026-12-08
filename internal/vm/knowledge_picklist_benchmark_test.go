package vm

import (
	"github.com/glade-sh/glade/internal/storage"
	"testing"
)

// Measure the hot describe-key path for a Knowledge-enabled entity picklist.
func BenchmarkKnowledgePicklistFieldDescribeCacheKey(b *testing.B) {
	d := storage.ObjectDefinition{APIName: "ListView"}
	storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
	org := testDataOrg()
	org.Objects["ListView"] = storage.ObjectState{Definition: d}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.currentMethod = Method{APIVersion: "68.0"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		machine.fieldDescribeCacheKey("ListView", "SobjectType")
	}
}
