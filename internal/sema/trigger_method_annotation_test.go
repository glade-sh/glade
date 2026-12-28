package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
)

// NATIVE trigger-methods/compile.tsv:18-21,54-61
func TestTriggerMethodAnnotationCatalog(t *testing.T) {
	for _, tt := range []struct{ declaration, want string }{
		{"@MissingAnnotation void act() {}", "Annotation does not exist: MissingAnnotation"},
		{"@future static void act() {}", ""},
		{"@SuppressWarnings('unused') void act() {}", ""},
	} {
		source := "trigger Actions on Account (before insert) {\n  " + tt.declaration + "\n}"
		r := analyzeTriggerProject(t, map[string]string{"Actions.trigger": source}, schema.Object{Name: "Account"})
		if tt.want == "" {
			if r.HasErrors() {
				t.Errorf("%s: %+v", tt.declaration, r.Diagnostics)
			}
			continue
		}
		if len(r.Diagnostics) != 1 || !r.HasErrors() || r.Diagnostics[0].Message != tt.want || r.Diagnostics[0].Range == nil || r.Diagnostics[0].Range.Start.Column != 3 {
			t.Errorf("want %q at column 3, got %+v", tt.want, r.Diagnostics)
		}
	}
}
