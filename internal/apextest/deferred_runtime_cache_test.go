package apextest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// A run of a few classes with several workers writes the runtime cache only
// when the same sources come back, so the runs between two edits pay nothing
// for it. The outcomes stay those of a run without any cache.
func TestDeferredRuntimeCacheWaitsForASecondRun(t *testing.T) {
	fixture := buildDiskRuntimeIsolationFixture(t)
	root := fixture.index.Project.Root
	want := runDiskRuntimeIsolationState(t, fixture, "built-no-disk", 1, fixture.cases, nil)
	if err := startupcache.Clear(root, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	run := func(fixture diskRuntimeIsolationFixture, workers int) (hits, encoded bool) {
		t.Helper()
		InvalidateRuntimeCaches()
		ResetPerfCounters()
		result := RunCasesContext(context.Background(), fixture.index, Options{
			ParallelMethods: true, Parallelism: workers, PerfCounters: true, SourceDigests: fixture.digests,
			RestoredRuntimeMultiWorker: true, DeferRuntimeCacheWrite: true,
		}, fixture.cases)
		assertDiskRuntimeIsolationPass(t, result)
		if got := canonicalDiskRuntimeIsolationResult(result); !reflect.DeepEqual(got, want) {
			t.Fatalf("outcomes with the deferred cache differ:\n got: %#v\nwant: %#v", got, want)
		}
		phases := SnapshotPerfCounters().Phases
		return phases.DiskCacheHits != 0, phases.CacheEncodeNS > 0
	}
	for i, step := range []struct{ hits, encoded bool }{{false, false}, {false, true}, {true, false}, {true, false}} {
		if hits, encoded := run(fixture, 4); hits != step.hits || encoded != step.encoded {
			t.Fatalf("run %d: hit %t and wrote %t, want %t and %t", i+1, hits, encoded, step.hits, step.encoded)
		}
	}
	// An edit starts over: nothing is read and nothing is written.
	path := filepath.Join(root, "force-app/main/default/classes/DiskIsolationState.cls")
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(source, []byte("// edited\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index, artifacts := typesys.BuildWithArtifacts(p, s)
	edited := diskRuntimeIsolationFixture{index: index, digests: artifacts.SourceDigests, cases: Discover(index, Options{SelectedClasses: []string{"DiskRuntimeIsolationTest"}})}
	if hits, encoded := run(edited, 4); hits || encoded {
		t.Fatalf("the run after an edit hit %t and wrote %t", hits, encoded)
	}
	// One worker keeps the cache it always had.
	if err := startupcache.Clear(root, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	if hits, encoded := run(edited, 1); hits || !encoded {
		t.Fatalf("the first serial run hit %t and wrote %t, want a write", hits, encoded)
	}
}

// Every test of a project fails for a trigger that does not compile. The saved
// project has no place for that error, so such a project is not saved.
func TestRuntimeWithTriggerErrorsIsNotPersisted(t *testing.T) {
	fixture := buildDiskRuntimeIsolationFixture(t)
	root := fixture.index.Project.Root
	if err := startupcache.Clear(root, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	InvalidateRuntimeCaches()
	key, entry, err := runtimeFromIndexWithSourceDigestsAndPerf(fixture.index, fixture.digests, newSourceCache(), false, newRunPerfCounters(true))
	if err != nil {
		t.Fatal(err)
	}
	saved := func(entry runtimeCacheEntry) bool {
		t.Helper()
		persistDiskRuntimeWithPerf(fixture.index, fixture.digests, key, entry.restored.CloneOrg(), entry, newRunPerfCounters(true))
		_, found := tryLoadDiskRuntimeWithPerf(fixture.index, fixture.digests, key, newRunPerfCounters(true))
		return found
	}
	broken := entry
	broken.TriggerErrors = []error{errors.New("AccountTrigger: unexpected token")}
	if saved(broken) {
		t.Error("a project with a trigger that does not compile was saved")
	}
	if !saved(entry) {
		t.Error("the same project without the error was not saved")
	}
}

// Most standard objects of an org are installed when something asks for them,
// and an object without a fixed key prefix gets one that is free. The saved
// project does not hold the plan for those prefixes. An org restored from it
// has to come to the same ones as the org that was built.
func TestRestoredOrgInstallsObjectsLikeTheBuiltOne(t *testing.T) {
	enableDiskCacheForIsolationTest(t)
	root := t.TempDir()
	for i := range 12 {
		name := fmt.Sprintf("Thing%d__c", i)
		writeFile(t, filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Thing</label><pluralLabel>Things</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>
`)
	}
	fixture := newDiskRuntimeIsolationFixture(t, root)
	InvalidateRuntimeCaches()
	key, built, err := runtimeFromIndexWithSourceDigestsAndPerf(fixture.index, fixture.digests, newSourceCache(), false, newRunPerfCounters(true))
	if err != nil {
		t.Fatal(err)
	}
	restored, found := tryLoadDiskRuntimeWithPerf(fixture.index, fixture.digests, key, newRunPerfCounters(true))
	if !found {
		t.Fatal("the project was not saved")
	}
	custom := 0
	for name := range restored.restored.CloneOrg().Objects {
		if strings.HasPrefix(name, "Thing") && strings.HasSuffix(name, "__c") {
			custom++
		}
	}
	if custom != 12 {
		t.Fatalf("the project has %d of 12 custom objects", custom)
	}
	prefixes := func(entry runtimeCacheEntry, install ...string) map[string]string {
		org := entry.restored.CloneOrg()
		for _, name := range install {
			storage.EnsureStandardObject(&org, name)
		}
		got := make(map[string]string, len(org.Objects))
		for name, object := range org.Objects {
			got[name] = object.Definition.KeyPrefix
		}
		return got
	}
	names := storage.KnownStandardObjectNames()
	later, assigned := 0, 0
	for _, name := range names {
		if _, there := restored.restored.CloneOrg().Objects[name]; there {
			continue
		}
		later++
		want, got := prefixes(built, name)[name], prefixes(restored, name)[name]
		if got != want {
			t.Errorf("%s installed alone has prefix %q, in the built org %q", name, got, want)
		}
		if want != storage.StandardKeyPrefix(name) {
			assigned++ // The catalog's prefix was taken, so the plan decided.
		}
	}
	if later == 0 || assigned == 0 {
		t.Fatalf("%d objects were installed later, %d with a prefix from the plan, so nothing was shown", later, assigned)
	}
	want, got := prefixes(built, names...), prefixes(restored, names...)
	for name := range want {
		if _, there := got[name]; !there {
			t.Errorf("%s is missing after all were installed", name)
		}
	}
	for name, prefix := range got {
		if want[name] != prefix {
			t.Errorf("%s has prefix %q after all were installed, in the built org %q", name, prefix, want[name])
		}
	}
}
