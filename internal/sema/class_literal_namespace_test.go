package sema

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The plain-project deployment rejected a24's class literal at 3:10. The
// fixture's own namespace resolves the same literal (namespace_anonymous_owner/org.tsv).
func TestClassLiteralRequiresProjectNamespace(t *testing.T) {
	root := t.TempDir()
	provider := filepath.Join(root, "V035OwnPub.cls")
	assignment := filepath.Join(root, "AssignmentProbe.cls")
	receiver := filepath.Join(root, "ReceiverProbe.cls")
	body := compileRuleFixture(t, "namespace_anonymous_owner/anon/a24.apex")
	writeSemaFile(t, provider, compileRuleFixture(t, "namespace_anonymous_owner/classes/V035OwnPub.cls"))
	writeSemaFile(t, assignment, "@IsTest private class AssignmentProbe {\n@IsTest static void probe() {\n"+body+"\n}\n}")
	writeSemaFile(t, receiver, "@IsTest private class ReceiverProbe {\n@IsTest static void probe() {\nString s = gladens004.V035OwnPub.Pn.class.getName();\n}\n}")

	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, namespace := range []string{"", "gladens004"} {
			t.Run(api+"/namespace="+namespace, func(t *testing.T) {
				index := typesys.Build(project.Project{
					Root: root, Namespace: namespace, SourceAPIVersion: api,
					ApexFiles: []string{provider, assignment, receiver},
				}, schema.Schema{})
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				var wantColumn map[string]int
				if namespace == "" {
					wantColumn = map[string]int{assignment: 10, receiver: 12}
				}
				for _, d := range Analyze(index).Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					column, wantError := wantColumn[d.File]
					if !wantError || semaNativeDiagnosticText(d) != "Invalid type: gladens004.V035OwnPub.Pn" ||
						!d.HasNativeTokenRange || d.Range == nil || d.Range.Start.Line != 3 || d.Range.Start.Column != column {
						t.Fatalf("unexpected diagnostic: %+v", d)
					}
					delete(wantColumn, d.File)
				}
				if len(wantColumn) != 0 {
					t.Fatalf("missing class literal errors: %v", wantColumn)
				}
			})
		}
	}
}
