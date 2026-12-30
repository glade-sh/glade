package gladecli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil/testshard"
	"github.com/glade-sh/glade/internal/vm"
)

// GLADE_GLADECLI_SHARD=i/n runs shard i of n of this package's top-level tests
// (see internal/testutil/testshard). TestShardPartitionMatchesUnshardedTestSet
// proves the shards together are exactly the unsharded set.
const (
	shardSelectorEnv       = "GLADE_GLADECLI_SHARD"
	shardDurationTablePath = "testdata/shard_durations.json"
	shardTestPackage       = "github.com/glade-sh/glade/internal/gladecli"
)

// gladeCLITestBinaryEnv makes the test binary act as the glade CLI, so tests
// can run printed commands through a real shell.
const gladeCLITestBinaryEnv = "GLADE_GLADECLI_AS_CLI"

func TestMain(m *testing.M) {
	if os.Getenv(gladeCLITestBinaryEnv) == "1" {
		// Interrupts cancel the command, as in cmd/glade.
		ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt)
		os.Exit(Run(ctx, os.Args[1:], os.Stdout, os.Stderr))
	}
	if err := testshard.Apply(shardSelectorEnv, shardDurationTablePath, shardTestPackage); err != nil {
		fmt.Fprintf(os.Stderr, "gladecli: %v\n", err)
		os.Exit(2)
	}
	cleanupPrivateTemp := preparePrivateTestTemp()
	restoreDiskCache := apextest.DisableDiskCacheForTesting()
	vm.SetTypeContextVerification(true)
	vm.SetKeptDescribeVerification(true)
	vm.SetRecordPathVerification(true)
	vm.SetMemberRouteVerification(true)
	vm.SetSharedCollectionVerification(true)
	code := m.Run()
	for _, fault := range vm.TakeSharedCollectionFaults() {
		_, _ = os.Stderr.WriteString("gladecli: " + fault + "\n")
		code = 1
	}
	if stale := storage.StaleSharedDefinition(); stale != "" {
		fmt.Fprintf(os.Stderr, "gladecli: a test changed the shared definition %s\n", stale)
		code = 1
	}
	for _, fault := range storage.TakeRecordsTokenFaults() {
		fmt.Fprintf(os.Stderr, "gladecli: %s\n", fault)
		code = 1
	}
	restoreDiskCache()
	if err := cleanupPrivateTemp(); err != nil {
		_, _ = os.Stderr.WriteString("clean private test temp: " + err.Error() + "\n")
		code = 1
	}
	os.Exit(code)
}

func TestShardPartitionMatchesUnshardedTestSet(t *testing.T) {
	testshard.Assert(t, shardSelectorEnv, shardDurationTablePath, shardTestPackage, 400)
}
