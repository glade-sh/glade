package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// flow_interview_missing/org.tsv: native accepts the class literal of a flow
// that does not exist. A missing type elsewhere in the class starts the
// absent-type pass, which must accept the literal too.
func TestFlowInterviewLiteralBesideMissingType(t *testing.T) {
	for _, literal := range []string{"Object o = Flow.Interview.NoSuchFlow.class;", "String s = Flow.Interview.NoSuchFlow.class.getName();"} {
		t.Run(literal, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, "public class Probe { public static void run() { "+literal+" NoSuchTypeAnywhere x; } }")
			result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{path}}, schema.Schema{}))
			missing := false
			for _, d := range result.Diagnostics {
				text := d.Message + " " + d.NativeMessage
				missing = missing || strings.Contains(text, "NoSuchTypeAnywhere")
				if strings.Contains(text, "Flow.Interview") {
					t.Errorf("literal reported: %v", d)
				}
			}
			if !missing {
				t.Errorf("missing type not reported: %v", result.Diagnostics)
			}
		})
	}
}
