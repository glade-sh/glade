package gladecli

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
)

// custom_label_missing_short_description/org.tsv, API 62.0 deploy:
// one master label without a shortDescription produces one component error.
func TestCheckCustomLabelsContinuesAfterUnreadableMetadata(t *testing.T) {
	root := t.TempDir()
	missing := filepath.Join(root, "Removed.labels-meta.xml")
	malformed := filepath.Join(root, "Truncated.labels-meta.xml")
	labels := filepath.Join(root, "CustomLabels.labels-meta.xml")
	writeTestFile(t, malformed, "<CustomLabels><labels>")
	writeTestFile(t, labels, `<CustomLabels xmlns="http://soap.sforce.com/2006/04/metadata">
	<labels><fullName>SecondLabel</fullName><language>fr</language><protected>false</protected><value>Deuxième</value></labels>
</CustomLabels>`)

	p := project.Project{LabelFiles: []string{missing, malformed, labels}}
	result := withErrors(sema.Result{}, customLabelDescriptionDiagnostics(p))
	var matched []diagnostic.Diagnostic
	for _, d := range result.Diagnostics {
		if d.File == labels {
			matched = append(matched, d)
		}
	}
	if len(matched) != 1 || matched[0].Severity != diagnostic.Error || matched[0].Message != "Required field is missing: shortDescription" {
		t.Fatalf("diagnostics on readable master labels = %+v", matched)
	}
}
