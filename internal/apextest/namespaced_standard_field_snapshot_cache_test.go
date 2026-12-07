package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/startupcache"
)

func TestCompleteFieldSnapshotRejectsLegacyRuntimeCache(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	t.Cleanup(InvalidateRuntimeCaches)
	t.Cleanup(ResetPerfCounters)
	const body = `
		try {
			Database.query('SELECT pkgone__NoSuchField__c FROM Contact');
			System.assert(false, 'The complete snapshot omits this field');
		} catch (QueryException e) {
			System.assert(e.getMessage().startsWith('No such column \'pkgone__NoSuchField__c\' on entity \'Contact\'.'), e.getMessage());
		}
	`
	index := namespacedFieldSnapshotIndex(t, "67.0", "complete", true, body, true)
	key, built, err := runtimeFromIndexWithSourceDigests(index, nil, newSourceCache(), false)
	if err != nil {
		t.Fatal(err)
	}
	org := built.restored.CloneOrg()
	// The earlier runtime stored the same project inputs without the completeness
	// flag. Keep the ABI and input stamps current, and use the unsuffixed key.
	for _, name := range []string{"Contact", "Account"} {
		object := org.Objects[name]
		if !object.Definition.CompleteFieldSnapshot {
			t.Fatalf("%s is not complete in the fresh runtime", name)
		}
		object.Definition.CompleteFieldSnapshot = false
		org.Objects[name] = object
	}
	root := index.Project.Root
	input, err := startupcache.ValidateInputWithSourceDigests(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := startupcache.NewEntryWithValidatedInput(input, org, startupcache.CompiledRuntime{
		Methods: built.Methods, Classes: PersistableClasses(built.Classes), Triggers: built.Triggers, PageNames: built.PageNames,
	})
	if err != nil {
		t.Fatal(err)
	}
	entry.RuntimeABI, entry.RuntimeKey = testRuntimeCacheABI, string(key)
	if err := startupcache.Write(&entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name        string
		noDiskCache bool
		wantDiskHit bool
	}{
		{name: "disk disabled", noDiskCache: true},
		{name: "legacy field snapshot key"},
		{name: "warm rebuilt cache", wantDiskHit: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			InvalidateRuntimeCaches()
			ResetPerfCounters()
			run := Run(index, Options{Parallelism: 1, NoDiskCache: tc.noDiskCache, PerfCounters: true})
			if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("summary = %+v, problem = %q", summary, firstRunProblem(run))
			}
			if got := SnapshotPerfCounters().Phases.DiskCacheHits > 0; got != tc.wantDiskHit {
				t.Errorf("disk cache hit = %t, want %t", got, tc.wantDiskHit)
			}
		})
	}
}
