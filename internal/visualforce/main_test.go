package visualforce_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil/testshard"
	"github.com/glade-sh/glade/internal/vm"
)

// GLADE_VISUALFORCE_SHARD=i/n runs shard i of n of this package's top-level
// tests (see internal/testutil/testshard). The family conformance tests run
// serially and dominate the package, so CI lanes split them across processes;
// TestShardPartitionMatchesUnshardedTestSet proves the shards together are
// exactly the unsharded set.
const (
	shardSelectorEnv       = "GLADE_VISUALFORCE_SHARD"
	shardDurationTablePath = "testdata/shard_durations.json"
	shardTestPackage       = "github.com/glade-sh/glade/internal/visualforce"
)

func TestMain(m *testing.M) {
	if err := testshard.Apply(shardSelectorEnv, shardDurationTablePath, shardTestPackage); err != nil {
		fmt.Fprintf(os.Stderr, "visualforce: %v\n", err)
		os.Exit(2)
	}
	restoreDiskCache := apextest.DisableDiskCacheForTesting()
	vm.SetTypeContextVerification(true)
	vm.SetKeptDescribeVerification(true)
	vm.SetRecordPathVerification(true)
	vm.SetMemberRouteVerification(true)
	vm.SetSharedCollectionVerification(true)
	code := m.Run()
	for _, fault := range vm.TakeSharedCollectionFaults() {
		_, _ = os.Stderr.WriteString("visualforce: " + fault + "\n")
		code = 1
	}
	if stale := storage.StaleSharedDefinition(); stale != "" {
		fmt.Fprintf(os.Stderr, "visualforce: a test changed the shared definition %s\n", stale)
		code = 1
	}
	for _, fault := range storage.TakeRecordsTokenFaults() {
		fmt.Fprintf(os.Stderr, "visualforce: %s\n", fault)
		code = 1
	}
	restoreDiskCache()
	os.Exit(code)
}

func TestShardPartitionMatchesUnshardedTestSet(t *testing.T) {
	testshard.Assert(t, shardSelectorEnv, shardDurationTablePath, shardTestPackage, 200)
}
