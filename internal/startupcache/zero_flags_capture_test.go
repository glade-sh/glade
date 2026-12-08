package startupcache

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestCaptureZeroFieldFlagsMatchesStoredMasks(t *testing.T) {
	no, yes := false, true
	zero, one := 0, 1
	dense := storage.Field{
		Nillable: &no, DefaultedOnCreate: &no, Accessible: &no, Createable: &no,
		Updateable: &no, Filterable: &no, Groupable: &no, Sortable: &no,
		Aggregatable: &no, Permissionable: &no, DeprecatedAndHidden: &no,
		DescribeCaseSensitive: &no, RelationshipOrder: &zero,
	}
	org := storage.OrgState{Objects: map[string]storage.ObjectState{
		"First": {Definition: storage.ObjectDefinition{Fields: map[string]storage.Field{
			"All": dense, "None": {}, "Shared": {Accessible: &no, RelationshipOrder: &one},
		}}},
		"Second": {Definition: storage.ObjectDefinition{Fields: map[string]storage.Field{
			"Shared":   {Nillable: &yes, Sortable: &no, RelationshipOrder: &zero},
			"TrueOnly": {Filterable: &yes},
		}}},
		"NoMasks": {Definition: storage.ObjectDefinition{Fields: map[string]storage.Field{
			"AllNil": {},
		}}},
	}}
	got := captureZeroFieldFlags(org)
	// Mutating the source after capture must preserve the masks in the payload.
	no, yes, zero = true, false, 1
	want := map[string]map[string]uint32{
		"First":  {"All": (1 << 13) - 1, "Shared": 1 << 2},
		"Second": {"Shared": 1<<7 | 1<<12},
	}
	if len(got) != len(want) {
		t.Fatalf("captured %d objects, want %d", len(got), len(want))
	}
	masks := make(map[string]map[string]uint32)
	for _, entry := range got {
		if len(entry.Fields) != len(entry.Masks) || len(entry.Fields) != len(want[entry.Object]) {
			t.Fatalf("%s: got %d fields and %d masks, want %d pairs", entry.Object, len(entry.Fields), len(entry.Masks), len(want[entry.Object]))
		}
		fields := make(map[string]uint32)
		for i, name := range entry.Fields {
			fields[name] = entry.Masks[i]
		}
		masks[entry.Object] = fields
	}
	if !reflect.DeepEqual(masks, want) {
		t.Fatalf("captured masks = %#v, want %#v", masks, want)
	}

	t.Run("allocations", func(t *testing.T) {
		// No field contributes a mask, so only the reusable field copy may allocate.
		fields := make(map[string]storage.Field, 64)
		for i := range 64 {
			fields[fmt.Sprintf("Field%d", i)] = storage.Field{}
		}
		org := storage.OrgState{Objects: map[string]storage.ObjectState{
			"Example": {Definition: storage.ObjectDefinition{Fields: fields}},
		}}
		allocs := testing.AllocsPerRun(100, func() {
			if flags := captureZeroFieldFlags(org); len(flags) != 0 {
				t.Fatalf("captured flags for fields with no explicit zero flags: %v", flags)
			}
		})
		if allocs > 1 {
			t.Fatalf("capturing fields with no masks allocated %.2f times per capture, want at most one", allocs)
		}
	})
}
