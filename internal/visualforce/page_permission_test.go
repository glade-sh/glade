package visualforce

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestPagePermissionDeployment(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "pages", "Show.page")
	p := project.Project{Root: root, VisualforcePageFiles: []string{path}}
	writeFile(t, path, "<apex:page><!-- {!$Permission.Comment} --><apex:outputText value=\"{!$Permission.Missing}\"/></apex:page>")
	d := PagePermissionDiagnostics(p)
	if len(d) != 1 || d[0].File != path || d[0].Message != "Field Missing does not exist. Check spelling." {
		t.Fatalf("missing permission: %+v", d)
	}
	p.CustomPermissionFiles = []string{"customPermissions/Missing.customPermission-meta.xml"}
	if d := PagePermissionDiagnostics(p); len(d) != 0 {
		t.Fatalf("declared permission: %+v", d)
	}
}
