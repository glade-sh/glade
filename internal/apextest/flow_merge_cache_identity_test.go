package apextest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/startupcache"
)

// A runtime snapshot made before numeric constants were retained cannot
// correctly render a Flow error after the executing locale becomes relevant.
func TestFlowMergeRejectsPreLocaleRuntimeCache(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "force-app/main/default/flows/Format_constant.flow-meta.xml"), string(source))
	idx := loadTestIndex(t, root)
	org, err := orgFromIndexWithError(idx)
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	entry := startupcache.NewEntry(root, p, idx, org, startupcache.CompiledRuntime{})
	if !startupcache.Fresh(&entry, root, startupcache.Version) {
		t.Fatal("cache fixture must otherwise be fresh")
	}
	for _, version := range []string{"apextest-runtime-v15", "apextest-runtime-v16", "apextest-runtime-v17"} {
		entry.RuntimeABI = version
		if startupcache.FreshRuntime(&entry, root, startupcache.Version, testRuntimeCacheABI) {
			t.Fatalf("stale runtime cache %s accepted", version)
		}
	}
	entry.RuntimeABI = testRuntimeCacheABI
	if !startupcache.FreshRuntime(&entry, root, startupcache.Version, testRuntimeCacheABI) {
		t.Fatal("current runtime cache rejected")
	}
	// The 0.5.5 cache lacks flow formula types and collection sort options.
	// Check the released pair and each version independently.
	const previousABI = "apextest-runtime-v78"
	t.Cleanup(EnableDiskCacheForTesting())
	input, err := validatedDiskRuntimeInput(idx, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry.RuntimeKey = diskRuntimeCacheKey(idx, runtimeKey(idx), input)
	for _, tc := range []struct {
		version int
		abi     string
		wantHit bool
	}{
		{17, testRuntimeCacheABI, false},
		{18, testRuntimeCacheABI, false},
		{31, previousABI, false},
		{31, testRuntimeCacheABI, false},
		{startupcache.Version, previousABI, false},
		{startupcache.Version, testRuntimeCacheABI, true},
	} {
		entry.Version, entry.RuntimeABI = tc.version, tc.abi
		if err := startupcache.Write(&entry, startupcache.SubdirTest); err != nil {
			t.Fatal(err)
		}
		fresh, err := startupcache.ReadFreshRuntimeWithValidatedInput(root, startupcache.SubdirTest, tc.version, tc.abi, entry.RuntimeKey, input)
		if err != nil || fresh == nil {
			t.Fatalf("cache %d/%s is not otherwise fresh: %v", tc.version, tc.abi, err)
		}
		if _, hit := tryLoadDiskRuntime(idx); hit != tc.wantHit {
			t.Fatalf("startup cache %d/%s hit = %t, want %t", tc.version, tc.abi, hit, tc.wantHit)
		}
	}
}
