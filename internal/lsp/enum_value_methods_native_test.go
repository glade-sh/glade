package lsp

import (
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testutil/enumvaluefixture"
	"github.com/glade-sh/glade/internal/typesys"
	"testing"
)

func TestEnumValueMethodsNativeLSPNamedIsTestRoutes(t *testing.T) {
	fixture, rows := enumvaluefixture.Load(t)
	for _, row := range rows {
		if row.Case.Route == "anonymous" {
			continue
		}
		t.Run(row.API+"/"+row.Case.ID, func(t *testing.T) {
			root := t.TempDir()
			paths, target := enumvaluefixture.WriteProject(t, root, fixture, row)
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: row.API, ApexFiles: paths}, schema.Schema{})
			if index.HasErrors() {
				t.Fatalf("index: %+v", index.Diagnostics)
			}
			handler := NewHandler(index)
			defer handler.parser.Close()
			diagnostics := handler.diagnosticsForDocument(uriFromPath(target))
			enumvaluefixture.AssertDiagnostics(t, row, diagnostics)
			for _, d := range diagnostics {
				if d.Severity == diagnostic.Error && d.Message != d.NativeMessage {
					t.Errorf("org.tsv:%d editors show %q", row.Line, d.Message)
				}
			}
		})
	}
}
