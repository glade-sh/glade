package visualforce

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"
	"weak"

	"github.com/glade-sh/glade/internal/project"
)

func TestPageRegistryEvictsAbandonedProjectRoot(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"65.0","packageDirectories":[{"path":"src"}]}`)
	file := filepath.Join(root, "src", "pages", "Child.page")
	writeFile(t, file, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	snapshot := func() project.Project {
		t.Helper()
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	// Two project loads at the same root share the accepted definition. Either
	// can keep it alive after the other project falls out of scope.
	func() {
		other := snapshot()
		func() {
			first := snapshot()
			if _, err := LoadProject(first); err != nil {
				t.Fatal(err)
			}
			writeFile(t, file+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion></ApexPage>`)
			if names := PageNames(other); !slices.Equal(names, []string{"Child"}) {
				t.Fatalf("second load registered %v, want retained Child", names)
			}
			runtime.KeepAlive(first)
		}()
		runtime.GC()
		if names := PageNames(other); !slices.Equal(names, []string{"Child"}) {
			t.Fatalf("live project registered %v after collection, want retained Child", names)
		}
	}()

	// The directory still exists. Its sources must be released even if no
	// further loaders or VM requests visit the root.
	runtime.GC()
	deadline := time.Now().Add(3 * time.Second)
	for {
		pageRegistryMu.RLock()
		_, retained := acceptedPages[root]
		pageRegistryMu.RUnlock()
		if !retained {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("registry still holds page sources after both projects were abandoned")
		}
		time.Sleep(time.Millisecond)
	}
	cold := snapshot()
	if names := PageNames(cold); len(names) != 0 {
		t.Fatalf("cold project registered %v after eviction", names)
	}
}

func TestPageRejectionCacheReleasesRegistryAfterLastOwner(t *testing.T) {
	for _, apiVersion := range []string{"64.0", "65.0"} {
		t.Run(apiVersion, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "Child.page")
			writeFile(t, file, `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
			wantRejection := apiVersion == "64.0"

			registry, markup := func() (weak.Pointer[rootPages], weak.Pointer[byte]) {
				p := project.Project{
					Root:                 root,
					SourceAPIVersion:     apiVersion,
					PackageDirectories:   []project.PackageDirectory{{Path: root}},
					VisualforcePageFiles: []string{file},
				}
				names, rejected := PageNamesWithDiagnostics(p, nil)
				if wantRejection {
					if len(names) != 0 || len(rejected) != 1 || !rejected[0].RegistryDependent() ||
						!strings.Contains(rejected[0].Message, "lightningStyleMode") {
						t.Fatalf("expected a registry-dependent SLDS1 rejection, got names %v, rejections %+v", names, rejected)
					}
				} else if !slices.Equal(names, []string{"Child"}) || len(rejected) != 0 {
					t.Fatalf("registration = %v, rejections = %+v", names, rejected)
				}
				pageRegistryMu.RLock()
				defer pageRegistryMu.RUnlock()
				entry := acceptedPages[root]
				if entry == nil || entry.rejections.sequence == 0 || entry.rejections.reusable == wantRejection {
					t.Fatalf("missing rejection ordering record for API %s", apiVersion)
				}
				source := entry.pages["child"].page.markup
				if !wantRejection && source == "" {
					t.Fatal("registration did not retain page markup")
				}
				registry := weak.Make(entry)
				markup := weak.Make(unsafe.StringData(source))
				runtime.KeepAlive(p)
				return registry, markup
			}()

			runtime.GC()
			deadline := time.Now().Add(3 * time.Second)
			for {
				pageRegistryMu.RLock()
				_, retained := acceptedPages[root]
				pageRegistryMu.RUnlock()
				if !retained {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("last project owner did not evict the registry and its rejection record")
				}
				time.Sleep(time.Millisecond)
			}

			runtime.GC()
			if registryLive, markupLive := registry.Value() != nil, markup.Value() != nil; registryLive || markupLive {
				t.Fatalf("after owner cleanup and GC: registry reachable = %v, markup reachable = %v", registryLive, markupLive)
			}
		})
	}
}

func TestLateRenderRetainsNewerPageDefinition(t *testing.T) {
	for _, publisher := range []string{"registration", "render"} {
		t.Run(publisher, func(t *testing.T) {
			root := t.TempDir()
			file := filepath.Join(root, "Child.page")
			p := project.Project{Root: root, SourceAPIVersion: "65.0", VisualforcePageFiles: []string{file}}
			writeChild := func(marker string) {
				writeFile(t, file, "<apex:page><apex:slds lightningStyleMode=\"SLDS1\"/>"+marker+"</apex:page>")
			}
			load := func() Index {
				t.Helper()
				idx, err := (renderLoad{name: "Child", snapshotMarkup: true}).load(p, false)
				if err != nil {
					t.Fatal(err)
				}
				return idx
			}
			render := func(idx Index, marker string) {
				t.Helper()
				result, err := RenderPage(PageRenderRequest{Project: p, VFIndex: idx, PageName: "Child"})
				if err != nil || !strings.Contains(result.HTML, marker) {
					t.Fatalf("render error = %v, expected marker %q", err, marker)
				}
			}

			writeChild("OlderMarker")
			older := load()
			writeChild("NewerMarker")
			if publisher == "registration" {
				if names := PageNames(p); !slices.Equal(names, []string{"Child"}) {
					t.Fatalf("registered %v, want Child", names)
				}
			} else {
				render(load(), "NewerMarker")
			}
			render(older, "OlderMarker")
			writeFile(t, file+"-meta.xml", "<ApexPage><apiVersion>64.0</apiVersion></ApexPage>")
			render(load(), "NewerMarker")

			// A rejected replacement at the member's new path retains the same definition.
			file = filepath.Join(root, "moved", "Child.page")
			p.VisualforcePageFiles[0] = file
			writeChild("RejectedMarker")
			writeFile(t, file+"-meta.xml", "<ApexPage><apiVersion>64.0</apiVersion></ApexPage>")
			render(load(), "NewerMarker")
		})
	}
}
