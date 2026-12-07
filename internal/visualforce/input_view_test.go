package visualforce

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/inputview"
	"github.com/glade-sh/glade/internal/project"
)

func TestPageNamesReadsThroughProjectView(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "src", "pages", "Home.page")
	if err := os.MkdirAll(filepath.Dir(page), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"src","default":true}],"sourceApiVersion":"62.0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, []byte(`<apex:page>before</apex:page>`), 0600); err != nil {
		t.Fatal(err)
	}
	v := inputview.New()
	p, err := project.LoadWithInputs(root, v)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.ReadFile(page); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(page, []byte(`<apex:page>after</apex:page>`), 0600); err != nil {
		t.Fatal(err)
	}
	_ = PageNames(p)
	if v.Err() == nil {
		t.Fatal("page loader bypassed the pinned body")
	}
}

func TestVerifiedPageNamesExcludeRetainedDefinitions(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "src", "pages", "Child.page")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"src","default":true}],"sourceApiVersion":"65.0"}`)
	writeFile(t, page, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, page+"-meta.xml", `<ApexPage><apiVersion>65.0</apiVersion></ApexPage>`)
	live, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadProject(live); err != nil {
		t.Fatal(err)
	}
	writeFile(t, page+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)

	view := inputview.New()
	defer view.Close()
	snapshot, err := project.LoadWithInputs(root, view)
	if err != nil {
		t.Fatal(err)
	}
	names, rejected := PageNamesWithDiagnostics(snapshot, nil)
	if err := view.Recheck(); err != nil {
		t.Fatalf("recheck of current source: %v", err)
	}
	if len(names) != 0 || len(rejected) != 1 || rejected[0].Retained ||
		!strings.Contains(rejected[0].Message, "requires API version 65 or higher") {
		t.Fatalf("verified snapshot registered %v with rejections %v, want an unretained API rejection", names, rejected)
	}
	names, rejected = PageNamesWithDiagnostics(live, nil)
	if !slices.Equal(names, []string{"Child"}) || len(rejected) != 1 || !rejected[0].Retained {
		t.Fatalf("live registration returned %v with rejections %v, want retained Child", names, rejected)
	}
	runtime.KeepAlive(live)
}
