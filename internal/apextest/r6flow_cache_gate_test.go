package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/automation"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
)

// A pre-gate runtime can contain the compiled rule even though its recorded
// inputs are an unchanged API 50 project.
func TestR6FlowWarmProjectRejectsPreGateCache(t *testing.T) {
	t.Cleanup(EnableDiskCacheForTesting())
	fixture := filepath.Join("testdata", "conformance", "r6flow_expiry")
	root := r6ExpiryVersionedProject(t, fixture, "50.0")
	index := loadTestIndex(t, root)
	p := loadProjectForTest(t, root)
	p.SourceAPIVersion = "62.0"
	metadata, err := automation.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Opportunity")
	automation.ApplyToOrg(&org, metadata)
	rules := org.Objects["Opportunity"].Definition.FlowRules
	if len(rules) != 1 || rules[0].Name != "R6_Permission" {
		t.Fatalf("legacy org is missing R6_Permission: %v", rules)
	}
	input, err := validatedDiskRuntimeInput(index, nil)
	if err != nil {
		t.Fatal(err)
	}
	entry, err := startupcache.NewEntryWithValidatedInput(input, org, startupcache.CompiledRuntime{PageSourcesValidated: true})
	if err != nil {
		t.Fatal(err)
	}
	entry.RuntimeABI = testRuntimeCacheABI
	entry.RuntimeKey = diskRuntimeCacheKey(index, runtimeKey(index), input)
	for _, version := range []int{17, 19} {
		entry.Version = version
		if err := startupcache.Write(&entry, startupcache.SubdirTest); err != nil {
			t.Fatal(err)
		}
		if legacy, err := startupcache.ReadFreshRuntimeWithValidatedInput(root, startupcache.SubdirTest, version, entry.RuntimeABI, entry.RuntimeKey, input); err != nil || legacy == nil {
			t.Fatalf("pre-gate payload is not source-fresh: %v", err)
		}
		if _, ok := tryLoadDiskRuntime(index); ok {
			t.Fatal("runtime restored executable R6_Permission from a pre-gate cache")
		}
	}
}
