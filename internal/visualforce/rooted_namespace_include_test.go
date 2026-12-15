package visualforce

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRenderRootedIncludeFallsBackToUnqualifiedPage(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "Parent.page")
	child := filepath.Join(root, "Child.page")
	writeFile(t, parent, `<apex:page><apex:include pageName="/apex/pkg__Child"/></apex:page>`)
	writeFile(t, child, `<apex:page>Unqualified child body</apex:page>`)
	p := project.Project{Root: root, SourceAPIVersion: "64.0", VisualforcePageFiles: []string{parent, child}}
	idx, err := LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	result, err := RenderPage(PageRenderRequest{Project: p, VFIndex: idx, Machine: vm.New(nil), PageName: "Parent"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.HTML, "Unqualified child body") {
		t.Fatal("/apex/pkg__Child did not render the unqualified child body")
	}
}
