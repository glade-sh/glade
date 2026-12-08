package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestLegacyInlineSOSLChangesDiskRuntimeKey(t *testing.T) {
	const key runtimeCacheKey = "compiled-source-and-metadata"
	for _, tc := range []struct {
		name, classAPI, triggerAPI string
		complete, wantNew          bool
	}{
		{name: "older named class", classAPI: "50.0", triggerAPI: "62.0", wantNew: true},
		{name: "older trigger", classAPI: "68.0", triggerAPI: "61.0", wantNew: true},
		{name: "current source", classAPI: "62.0", triggerAPI: "62.0"},
		{name: "current source with complete field snapshot", classAPI: "67.0", triggerAPI: "68.0", complete: true},
		{name: "older class with complete field snapshot", classAPI: "61.0", triggerAPI: "68.0", complete: true, wantNew: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{
				Types:    []typesys.TypeSymbol{{SourceBacked: true, EffectiveAPIVersion: tc.classAPI}},
				Triggers: []typesys.TriggerSymbol{{SourceBacked: true, EffectiveAPIVersion: tc.triggerAPI}},
			}
			old := string(key)
			if tc.complete {
				index.Objects = []schema.Object{{Name: "Contact", FieldsComplete: true, CompleteSnapshot: true}}
				old += "|complete-field-snapshot-v1"
			}
			if got := diskRuntimeCacheKey(index, key, nil); (got != old) != tc.wantNew {
				t.Fatalf("key = %q, previous generation = %q, want invalidation = %t", got, old, tc.wantNew)
			}
		})
	}
}
