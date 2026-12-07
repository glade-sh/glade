package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Run the same deployed-data probe in both projects. Only the Document source differs.
func TestDocumentTemplateFixture(t *testing.T) {
	for _, variant := range []string{"clean", "seeded"} {
		t.Run(variant, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS("testdata/document_template")); err != nil {
				t.Fatal(err)
			}
			if variant == "clean" {
				if err := os.RemoveAll(filepath.Join(root, "force-app/main/default/documents")); err != nil {
					t.Fatal(err)
				}
			}

			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: []string{"DocumentTemplateTest"},
				SelectedMethod:  "readsDeployedTemplate",
				NoDiskCache:     true,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one template probe, got %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			if variant == "clean" {
				const missing = "Assertion Failed: A deployed Document fixture is required: Expected: 1, Actual: 0"
				if result.Status != testreport.StatusFail || result.Reason != testreport.ReasonAssertion || result.Problem == nil || result.Problem.Message != missing {
					t.Fatalf("expected the zero-row assertion, got %s: %+v", result.Status, result.Problem)
				}
			} else if result.Status != testreport.StatusPass {
				t.Fatalf("expected one row with the fixture body, got %s: %+v", result.Status, result.Problem)
			}
		})
	}
}
