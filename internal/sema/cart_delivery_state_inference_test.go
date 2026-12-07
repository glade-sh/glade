package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestNestedCartDeliveryStateInferenceBoundedWork(t *testing.T) {
	for _, api := range []string{"66.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			measure := func(depth int) float64 {
				root := t.TempDir()
				path := filepath.Join(root, "CommerceProbe.cls")
				state := "wrap(false).getDeliverToAddress().getState()"
				for range depth {
					state = "wrap(" + state + " == null).getDeliverToAddress().getState()"
				}
				writeSemaFile(t, path, `@IsTest public class CommerceProbe {
  static CartExtension.CartDeliveryGroup wrap(Boolean missingState) { return null; }
  static String state() { return `+state+`; }
}`)
				index := typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				return testing.AllocsPerRun(1, func() {
					result := Analyze(index)
					if api == "66.0" {
						if !hasDiagnosticCode(result.Diagnostics, "GLADESEMA008") {
							t.Fatalf("expected the unsupported getState() diagnostic, got %+v", result.Diagnostics)
						}
					} else if result.HasErrors() {
						t.Fatalf("expected the nested getState() chain to compile, got %+v", result.Diagnostics)
					}
				})
			}
			shallow, deep := measure(4), measure(12)
			t.Logf("4 wrappers allocated %.0f, 12 allocated %.0f", shallow, deep)
			// Re-inferring the delivery group doubles the work at each wrapper.
			// Use allocations to detect this growth without relying on a timeout.
			if deep > 8*shallow {
				t.Fatalf("nesting grew allocations more than eightfold: %.0f to %.0f", shallow, deep)
			}
		})
	}
}
