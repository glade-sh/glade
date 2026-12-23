package sema

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// A query bind may be a string literal. The word after it is query text, not
// the name of a bind. CedarSave62 and CedarSave67 in
// internal/apextest/testdata/conformance/record_save_residuals deploy.
func TestQueryLiteralBindIsNotAName(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "LiteralBind.cls")
	writeSemaFile(t, path, `public class LiteralBind {
  static void go(List<String> names) {
    List<Account> a = [SELECT Id FROM Account WHERE Name = :'Approved' LIMIT 1];
    a = [SELECT Id FROM Account WHERE Name LIKE: '%' ORDER BY Name LIMIT 10];
    a = [SELECT Id FROM Account WHERE Name = : 'x' AND Name IN :names];
    a = [SELECT Id FROM Account WHERE Name = :'Approved' WITH SECURITY_ENFORCED];
    a = [SELECT Id FROM Account WHERE Name = :missing LIMIT 1];
  }
}
`)
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "62.0", ApexFiles: []string{path}}, schema.Schema{})
	var got []string
	for _, d := range Analyze(index).Diagnostics {
		got = append(got, d.Message)
	}
	if len(got) != 1 || got[0] != "Variable does not exist: missing" {
		t.Fatalf("got %q, want only the undeclared bind", got)
	}
}
