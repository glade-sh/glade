package apextest

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestRejectedRuntimeGenerationDoesNotPublishVisualforcePages(t *testing.T) {
	for _, perf := range []bool{false, true} {
		name := "normal"
		if perf {
			name = "perf"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"65.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			base := filepath.Join(root, "force-app/main/default")
			class := filepath.Join(base, "classes/Controller.cls")
			writeFile(t, class, `public class Controller { public Integer value {get {return 1;} set;} }`)
			child := filepath.Join(base, "pages/Child.page")
			writeFile(t, child, `<apex:page controller="Controller">{!value}<apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
			writeFile(t, filepath.Join(base, "pages/Parent.page"), `<apex:page><apex:include pageName="Child"/></apex:page>`)
			index := loadTestIndex(t, root)

			restoreHook := setSnapshotValidationHookForTesting(func(stage string) {
				if stage == "runtime_before_memory_cache_publication" {
					writeFile(t, class, `public class Controller { public Integer value {get {return 2;} set;} }`)
				}
			})
			defer restoreHook()
			var err error
			if perf {
				_, _, err = runtimeFromIndexWithSourceDigestsAndPerf(index, nil, newSourceCache(), false, &runPerfCounters{})
			} else {
				_, _, err = runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), false)
			}
			var mismatch *SourceSnapshotMismatchError
			if !errors.As(err, &mismatch) {
				t.Fatalf("build error = %v, want a source snapshot mismatch", err)
			}

			writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion><label>Child</label></ApexPage>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if got := visualforce.PageNames(p); len(got) > 0 {
				t.Fatalf("rejected generation left accepted Visualforce definitions: %v", got)
			}

			writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>65.0</apiVersion><label>Child</label></ApexPage>`)
			index = loadTestIndex(t, root)
			restoreHook()
			_, built, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), false)
			want := []string{"Child", "Parent"}
			if err != nil || !slices.Equal(built.PageNames, want) {
				t.Fatalf("accepted build = %v, err = %v, want %v", built.PageNames, err, want)
			}
			writeFile(t, child+"-meta.xml", `<ApexPage><apiVersion>64.0</apiVersion><label>Child</label></ApexPage>`)
			if got := visualforce.PageNames(p); !slices.Equal(got, want) {
				t.Fatalf("accepted build left definitions %v, want %v", got, want)
			}
		})
	}
}

func TestRuntimeCachesFollowAcceptedVisualforcePages(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	for _, tc := range []struct {
		name       string
		perf       bool
		disk       bool
		legacy     bool
		staleIndex bool
	}{
		{name: "memory"},
		{name: "memory perf", perf: true},
		{name: "disk", disk: true},
		{name: "disk perf", disk: true, perf: true},
		{name: "legacy disk", disk: true, legacy: true},
		{name: "legacy disk perf", disk: true, perf: true, legacy: true},
		{name: "legacy disk with stale index", disk: true, legacy: true, staleIndex: true},
		{name: "legacy disk perf with stale index", disk: true, perf: true, legacy: true, staleIndex: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"64.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/Owner.cls"), `public class Owner {}`)
			var index typesys.Index
			if tc.staleIndex {
				index = loadTestIndex(t, root)
				if len(index.VisualforcePageNames) != 0 {
					t.Fatal("index unexpectedly contains pages before the files were added")
				}
			}
			pages := filepath.Join(root, "force-app/main/default/pages")
			writeFile(t, filepath.Join(pages, "Child.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
			writeFile(t, filepath.Join(pages, "Parent.page"), `<apex:page><apex:include pageName="Child"/></apex:page>`)
			// Keep one stable registration so the VM uses its Page registry for
			// unknown names even while Child and Parent are unavailable.
			writeFile(t, filepath.Join(pages, "Good.page"), `<apex:page/>`)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			wantWarm := []string{"Child", "Good", "Parent"}
			wantCold := []string{"Good"}
			seedAccepted := func() {
				t.Helper()
				// Give the registry an accepted API 65 definition without changing
				// any of the API 64 runtime's source files or disk cache stamps.
				accepted := p
				accepted.SourceAPIVersion = "65.0"
				if got := visualforce.PageNames(accepted); !slices.Equal(got, wantWarm) {
					t.Fatalf("API 65 registration = %v, want %v", got, wantWarm)
				}
			}
			if !tc.disk {
				seedAccepted()
			}
			if !tc.staleIndex {
				index = loadTestIndex(t, root)
			}
			build := func(want []string) (runtimeCacheKey, runtimeCacheEntry) {
				t.Helper()
				var key runtimeCacheKey
				var built runtimeCacheEntry
				var err error
				if tc.perf {
					key, built, err = runtimeFromIndexWithSourceDigestsAndPerf(index, nil, newSourceCache(), tc.disk, &runPerfCounters{})
				} else {
					key, built, err = runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), tc.disk)
				}
				if err != nil || !slices.Equal(built.PageNames, want) {
					t.Fatalf("runtime pages = %v, err = %v, want %v", built.PageNames, err, want)
				}
				machine := built.restored.CloneMachine(nil)
				for _, page := range wantWarm {
					program, err := vm.CompileAnonymous("PageReference ref = Page." + page + ";")
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					if (err == nil) != slices.Contains(want, page) {
						t.Fatalf("VM page %s resolution error = %v, want registered pages %v", page, err, want)
					}
				}
				return key, built
			}
			if tc.disk {
				key, cold := build(wantCold)
				if tc.legacy {
					input, err := startupcache.ValidateInputWithSourceDigests(root, nil)
					if err != nil {
						t.Fatal(err)
					}
					entry, err := startupcache.NewEntryWithValidatedInput(input, cold.restored.CloneOrg(), startupcache.CompiledRuntime{
						Methods: cold.Methods, Classes: PersistableClasses(cold.Classes), Triggers: cold.Triggers,
						PageNames: cold.PageNames, PageSourcesValidated: true,
					})
					if err != nil {
						t.Fatal(err)
					}
					entry.RuntimeABI, entry.RuntimeKey = testRuntimeCacheABI, string(key)
					if err := startupcache.Write(&entry, startupcache.SubdirTest); err != nil {
						t.Fatal(err)
					}
				} else if restored, ok := tryLoadDiskRuntimeWithSourceDigests(index, nil, key); !ok || !slices.Equal(restored.PageNames, wantCold) {
					t.Fatalf("cold disk restore = %v, hit = %t, want %v", restored.PageNames, ok, wantCold)
				}
				seedAccepted()
				InvalidateRuntimeCaches()
				build(wantWarm)
				if !tc.legacy {
					empty := p
					empty.VisualforcePageFiles = nil
					visualforce.PageNames(empty)
					if restored, ok := tryLoadDiskRuntimeWithSourceDigests(index, nil, key); !ok || !slices.Equal(restored.PageNames, wantCold) {
						t.Fatalf("disk restore after registry clear = %v, hit = %t, want %v", restored.PageNames, ok, wantCold)
					}
				}
				return
			}
			build(wantWarm)
			empty := p
			empty.VisualforcePageFiles = nil
			visualforce.PageNames(empty)
			build(wantCold)
		})
	}
}

func TestCompileGateRerunPublishesVisualforcePagesAfterValidation(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"65.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	base := filepath.Join(root, "force-app/main/default")
	writeFile(t, filepath.Join(base, "classes/Broken.cls"), `public class Broken { public static Integer fail() { return missing; } }`)
	survivor := filepath.Join(base, "classes/SurvivorTest.cls")
	const original = `@isTest private class SurvivorTest { @isTest static void check() { System.assert(true); } }`
	writeFile(t, survivor, original)
	writeFile(t, filepath.Join(base, "pages/Child.page"), `<apex:page><apex:slds lightningStyleMode="SLDS1"/></apex:page>`)
	writeFile(t, filepath.Join(base, "pages/Parent.page"), `<apex:page><apex:include pageName="Child"/></apex:page>`)
	rejected, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	rejected.SourceAPIVersion = "64.0"
	if got := visualforce.PageNames(rejected); len(got) != 0 {
		t.Fatalf("initial rejected pages = %v", got)
	}

	index := loadTestIndex(t, root)
	func() {
		defer setSnapshotValidationHookForTesting(func(stage string) {
			if stage == "runtime_before_memory_cache_publication" {
				writeFile(t, survivor, original+"\n// edited during subset build")
			}
		})()
		run := Run(index, Options{NoDiskCache: true})
		if run.Summary().CompileErrors != 1 || len(run.ExcludedClasses) == 0 ||
			!strings.Contains(testreportRunDetails(run), "source snapshot mismatch for "+filepath.ToSlash(survivor)) {
			t.Fatalf("expected a rejected subset run: %s", testreportRunDetails(run))
		}
	}()
	if got := visualforce.PageNames(rejected); len(got) != 0 {
		t.Fatalf("rejected subset published %v", got)
	}
	writeFile(t, survivor, original)
	run := Run(index, Options{NoDiskCache: true})
	if run.Summary().Passed != 1 || len(run.ExcludedClasses) == 0 {
		t.Fatalf("expected an accepted subset run: %s", testreportRunDetails(run))
	}
	if want, got := []string{"Child", "Parent"}, visualforce.PageNames(rejected); !slices.Equal(got, want) {
		t.Fatalf("accepted subset published %v, want %v", got, want)
	}
}
