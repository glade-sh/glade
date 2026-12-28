package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE describe_associated_audit/org.tsv. Even with an empty catalog,
// a missing audit field must not come back through a synthetic lookup.
func TestSObjectFieldMapAssociatedAudit(t *testing.T) {
	machine := New(nil)
	for _, tc := range []struct{ object, absent, present string }{
		{"AccountHistory", "LastModifiedDate", "CreatedById"},
		{"AccountFeed", "LastModifiedById", "LastModifiedDate"},
		{"AccountShare", "CreatedById", "LastModifiedById"},
	} {
		def := storage.ObjectDefinition{APIName: tc.object}
		fields := machine.buildSObjectFieldMap(&sObjectFieldMapPlan{name: tc.object, definition: def})
		if _, ok := machine.specialMapLookup(fields, String(tc.absent)); ok {
			t.Errorf("%s synthesized %s", tc.object, tc.absent)
		}
		if _, ok := machine.specialMapLookup(fields, String(tc.present)); !ok {
			t.Errorf("%s missing %s", tc.object, tc.present)
		}

		// A supplied schema snapshot owns its fields.
		def.CompleteFieldSnapshot = true
		def.Fields = map[string]storage.Field{tc.absent: {APIName: tc.absent, Type: storage.FieldString}}
		fields = machine.buildSObjectFieldMap(&sObjectFieldMapPlan{name: tc.object, definition: def})
		if _, ok := fields.Coll.GetMap()[mapKey(String(tc.absent))]; !ok {
			t.Errorf("%s lost supplied %s", tc.object, tc.absent)
		}
	}
}
