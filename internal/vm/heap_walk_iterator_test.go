package vm

import "testing"

// Compare root map identity with the original, unfiltered class iterator.
// Repeat after removing the overlay to catch state retained across walks.
func TestHeapWalkMatchesClassIterator(t *testing.T) {
	classes := []Class{
		{Name: "Owner", StaticFields: map[string]Field{"first": {Static: true, Value: Int(1)}}},
		{Name: "Owner", StaticFields: map[string]Field{"second": {Static: true, Value: Int(2)}}},
		{Name: "Owner", PlatformType: true, StaticFields: map[string]Field{}},
		{Name: "Owner", lazy: &lazyClass{}},
		{Name: "Owner"},
	}
	for i, base := range classes {
		for j, replacement := range classes {
			m := &VM{Classes: map[string]Class{"Alias": base, "Platform": {PlatformType: true}}}
			m.classValueOverlay = map[string]Class{"Alias": replacement}
			for attempt := range 2 {
				var want map[string]Field
				for _, class := range m.classEntriesNoLazy() {
					if !class.PlatformType {
						want = class.StaticFields
					}
				}
				for _, aliases := range []map[string]map[string]Field{nil, {}} {
					got, ok := m.collectHeapStaticRootMaps(aliases)
					if !ok || (want == nil && len(got) != 0) ||
						(want != nil && (len(got) != 1 || !sameMap(got[0], want))) {
						t.Fatalf("base %d overlay %d walk %d, got %d roots (ok=%t), want %v", i, j, attempt, len(got), ok, want)
					}
				}
				m.classValueOverlay = nil
			}
		}
	}
}
