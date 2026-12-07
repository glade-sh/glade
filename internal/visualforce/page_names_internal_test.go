package visualforce

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestPageNamesPreflight(t *testing.T) {
	for _, api := range []string{"59.0", "67.0"} {
		for _, tc := range []struct {
			name         string
			page         string
			component    string
			metadata     string
			fallback     bool
			fallbackFail bool
		}{
			{name: "missing-page"},
			{name: "invalid-page", page: `<div/>`},
			{name: "invalid-component", page: `<apex:page/>`, component: `<div/>`, fallback: true},
			{name: "invalid-metadata", page: `<apex:page/>`, metadata: `<ApexPage><apiVersion>not-a-version</apiVersion></ApexPage>`},
			{name: "valid-structure", page: `<apex:page/>`, fallback: true},
			{name: "expression-needs-strict-loader", page: `<apex:page controller="Controller">{!missing}</apex:page>`, fallback: true, fallbackFail: true},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				page := filepath.Join(root, "Example.page")
				p := project.Project{SourceAPIVersion: api, VisualforcePageFiles: []string{page}, ApexFiles: []string{filepath.Join(root, "Unavailable.cls")}}
				if tc.page != "" {
					writeFile(t, page, tc.page)
				}
				if tc.metadata != "" {
					writeFile(t, page+"-meta.xml", tc.metadata)
				}
				if tc.component != "" {
					component := filepath.Join(root, "Example.component")
					writeFile(t, component, tc.component)
					p.VisualforceComponentFiles = []string{component}
				}
				called := false
				got, _ := pageNames(p, func(project.Project, bool, map[string]bool, map[string]Page) (Index, error) {
					called = true
					if !tc.fallback {
						t.Fatal("structural rejection invoked the strict loader")
					}
					if tc.fallbackFail {
						return Index{}, errors.New("expression rejected")
					}
					return Index{Pages: []Page{{Name: "Example"}}}, nil
				}, nil)
				if called != tc.fallback {
					t.Fatalf("strict loader called = %v, want %v", called, tc.fallback)
				}
				var want []string
				if tc.fallback && !tc.fallbackFail {
					want = []string{"Example"}
				}
				if !slices.Equal(got, want) {
					t.Fatalf("page names = %v, want %v", got, want)
				}
			})
		}
	}
}

func TestDeferredPagePublicationPreservesNewerRegistration(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, "Old.page")
	newPath := filepath.Join(root, "New.page")
	writeFile(t, oldPath, `<apex:page/>`)
	writeFile(t, newPath, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	p := project.Project{
		Root:                 root,
		SourceAPIVersion:     "65.0",
		PackageDirectories:   []project.PackageDirectory{{Path: root}},
		VisualforcePageFiles: []string{oldPath},
	}
	var deferred []func()
	PageNamesWithDeferredPublication(p, nil, func(write func()) { deferred = append(deferred, write) })

	p.VisualforcePageFiles = []string{newPath}
	if got := PageNames(p); !slices.Equal(got, []string{"New"}) {
		t.Fatalf("new page registration = %v", got)
	}
	for _, publish := range deferred {
		publish()
	}
	writeFile(t, oldPath, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	p.VisualforcePageFiles = []string{oldPath, newPath}
	p.SourceAPIVersion = "64.0"
	if got := PageNames(p); !slices.Equal(got, []string{"New"}) {
		t.Fatalf("late older publication replaced newer registration: %v", got)
	}
}

// The rejection cache signature excludes Apex files, so only the publication
// sequence tells an older load's diagnostics from a newer load's.
func TestDeferredPageRejectionsPreserveNewerRegistration(t *testing.T) {
	root := t.TempDir()
	pagePath := filepath.Join(root, "Greeting.page")
	classPath := filepath.Join(root, "Controller.cls")
	writeFile(t, pagePath, `<apex:page controller="Controller">{!message}</apex:page>`)
	writeFile(t, classPath, `public class Controller {}`)
	p := project.Project{
		Root:                 root,
		SourceAPIVersion:     "65.0",
		PackageDirectories:   []project.PackageDirectory{{Path: root}},
		VisualforcePageFiles: []string{pagePath},
		ApexFiles:            []string{classPath},
	}

	var deferred []func()
	names, rejected := PageNamesWithDeferredPublication(p, nil, func(write func()) { deferred = append(deferred, write) })
	if len(names) != 0 || len(rejected) != 1 || !strings.Contains(rejected[0].Message, "Unknown property 'Controller.message'") {
		t.Fatalf("missing getter: names %v, rejections %+v", names, rejected)
	}

	writeFile(t, classPath, `public class Controller { public String getMessage() { return 'hello'; } }`)
	if names, rejected := PageNamesWithDiagnostics(p, nil); !slices.Equal(names, []string{"Greeting"}) || len(rejected) != 0 {
		t.Fatalf("after adding the getter: names %v, rejections %+v", names, rejected)
	}
	for _, publish := range deferred {
		publish()
	}
	if got := PageRejections(p); len(got) != 0 {
		t.Fatalf("late older publication restored stale rejections: %+v", got)
	}
}

func TestSuccessfulLoadProjectSupersedesPageRejections(t *testing.T) {
	for _, tc := range []struct {
		name             string
		deferPublication bool
	}{
		{name: "deferred", deferPublication: true},
		{name: "already cached"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			pagePath := filepath.Join(root, "Greeting.page")
			classPath := filepath.Join(root, "Controller.cls")
			writeFile(t, pagePath, `<apex:page controller="Controller">{!message}</apex:page>`)
			writeFile(t, classPath, `public class Controller {}`)
			p := project.Project{
				Root:                 root,
				SourceAPIVersion:     "65.0",
				PackageDirectories:   []project.PackageDirectory{{Path: root}},
				VisualforcePageFiles: []string{pagePath},
				ApexFiles:            []string{classPath},
			}

			var deferred []func()
			var publisher func(func())
			if tc.deferPublication {
				publisher = func(write func()) { deferred = append(deferred, write) }
			}
			names, rejected := PageNamesWithDeferredPublication(p, nil, publisher)
			if len(names) != 0 || len(rejected) != 1 || !strings.Contains(rejected[0].Message, "Unknown property 'Controller.message'") {
				t.Fatalf("missing getter: names %v, rejections %+v", names, rejected)
			}

			writeFile(t, classPath, `public class Controller { public String getMessage() { return 'hello'; } }`)
			idx, err := LoadProject(p)
			if err != nil || len(idx.Pages) != 1 || idx.Pages[0].Name != "Greeting" {
				t.Fatalf("after adding the getter: pages %v, error %v", idx.Pages, err)
			}
			for _, publish := range deferred {
				publish()
			}
			if got := PageRejections(p); len(got) != 0 {
				t.Fatalf("successful load left stale rejections: %+v", got)
			}
		})
	}
}
