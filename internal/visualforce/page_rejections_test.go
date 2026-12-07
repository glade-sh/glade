package visualforce

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/project"
)

func TestPageRejectionsRefreshesAfterSidecarOnlyAPIEdit(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Probe.page")
	meta := path + "-meta.xml"
	writeFile(t, path, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, meta, `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	p := project.Project{Root: root, SourceAPIVersion: "65.0", VisualforcePageFiles: []string{path}}
	if names := PageNames(p); !slices.Equal(names, []string{"Probe"}) {
		t.Fatalf("registered %v, want Probe at API 65", names)
	}

	info, err := os.Stat(meta)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, meta, `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)
	changed := info.ModTime().Add(time.Second)
	if err := os.Chtimes(meta, changed, changed); err != nil {
		t.Fatal(err)
	}
	rejected := PageRejections(p)
	if len(rejected) != 1 || rejected[0].File != path ||
		!strings.Contains(rejected[0].Message, "requires API version 65 or higher") {
		t.Fatalf("cached rejections after downgrading the sidecar = %v, want API gate", rejected)
	}
	if err := os.Remove(meta); err != nil {
		t.Fatal(err)
	}
	if rejected := PageRejections(p); len(rejected) != 0 {
		t.Fatalf("cached rejections after removing the sidecar = %v, want none", rejected)
	}
}

func TestPageRegistryDropsRemovedPageBeforeRejectedRecreation(t *testing.T) {
	for _, tc := range []struct {
		name, sibling, component string
	}{
		{name: "no_pages"},
		{name: "all_pages_fail_preflight", sibling: `<div/>`},
		{name: "all_pages_fail_component_validation", sibling: `<apex:page><c:Broken/></apex:page>`,
			component: `<apex:component><apex:attribute name="value" type="MissingType" description="Value"/></apex:component>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "Child.page")
			const child = `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`
			writeFile(t, path, child)
			p := project.Project{Root: root, SourceAPIVersion: "65.0", VisualforcePageFiles: []string{path}}
			if _, err := LoadProject(p); err != nil {
				t.Fatal(err)
			}
			delayed, err := (renderLoad{name: "Child", snapshotMarkup: true}).load(p, false)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			p.VisualforcePageFiles = nil
			if tc.sibling != "" {
				sibling := filepath.Join(root, "Sibling.page")
				writeFile(t, sibling, tc.sibling)
				p.VisualforcePageFiles = []string{sibling}
			}
			if tc.component != "" {
				component := filepath.Join(root, "Broken.component")
				writeFile(t, component, tc.component)
				p.VisualforceComponentFiles = []string{component}
			}
			if names, rejected := PageNamesWithDiagnostics(p, nil); len(names) != 0 || (tc.sibling != "" && len(rejected) == 0) {
				t.Fatalf("after deletion registered %v, rejected %v", names, rejected)
			}

			writeFile(t, path, child)
			p.SourceAPIVersion = "64.0"
			p.VisualforcePageFiles = []string{path}
			p.VisualforceComponentFiles = nil
			if names, rejected := PageNamesWithDiagnostics(p, nil); len(names) != 0 || len(rejected) != 1 || rejected[0].File != path {
				t.Fatalf("recreated page registered %v, rejected %v", names, rejected)
			}
			if _, err := RenderPage(PageRenderRequest{Project: p, VFIndex: delayed, PageName: "Child"}); err != nil {
				t.Fatal(err)
			}
			if names := PageNames(p); len(names) != 0 {
				t.Fatalf("late render restored a removed declaration: %v", names)
			}
		})
	}
}

func TestPageRejectionsRefreshesAfterAcceptedRegistryEviction(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Child.page")
	parent := filepath.Join(root, "Parent.page")
	writeFile(t, child, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, parent, `<apex:page><apex:include pageName="Child"/></apex:page>`)
	p := project.Project{Root: root, SourceAPIVersion: "65.0", VisualforcePageFiles: []string{child, parent}}
	if names, rejected := PageNamesWithDiagnostics(p, nil); !slices.Equal(names, []string{"Child", "Parent"}) || len(rejected) != 0 {
		t.Fatalf("initial registration = %v, rejections = %v", names, rejected)
	}
	writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)
	if names, rejected := PageNamesWithDiagnostics(p, nil); !slices.Equal(names, []string{"Child", "Parent"}) ||
		len(rejected) != 1 || rejected[0].File != child {
		t.Fatalf("warm registration = %v, rejections = %v", names, rejected)
	}

	// Simulate the last owner's cleanup without changing the source inventory.
	pageRegistryMu.Lock()
	delete(acceptedPages, root)
	pageRegistryMu.Unlock()
	got := PageRejections(p)
	_, fresh := PageNamesWithDiagnostics(p, nil)
	if len(fresh) != 2 || !slices.ContainsFunc(fresh, func(r PageRejection) bool {
		return r.File == parent && strings.Contains(r.Message, "Unknown page Child")
	}) || !slices.Equal(got, fresh) {
		t.Fatalf("cached rejections after eviction = %v, fresh = %v; want both Child and Parent", got, fresh)
	}
}
