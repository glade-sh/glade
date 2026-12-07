package visualforce

import (
	"path/filepath"
	"testing"
)

func TestRenderPageRootedIncludeCycle(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "First.page")
	second := filepath.Join(root, "Second.page")
	writeFile(t, first, `<apex:page><apex:include pageName="/apex/Second"/></apex:page>`)
	writeFile(t, second, `<apex:page><apex:include pageName="/apex/First"/></apex:page>`)
	idx := Index{Pages: []Page{{Name: "First", File: first}, {Name: "Second", File: second}}}
	idx.sortAndBuildLookups()
	_, err := RenderPage(PageRenderRequest{PageName: "First", VFIndex: idx})
	const want = "Cyclic page or component references '/apex/First' are not allowed"
	if err == nil || err.Error() != want {
		t.Fatalf("render First: got %v, want %q", err, want)
	}
}
