package server

import (
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestMain(m *testing.M) {
	cleanupPrivateTemp := preparePrivateTestTemp()
	// Server tests exercise the checked-out runtime assets. Authorize that
	// checkout explicitly when the caller has not selected a toolchain.
	if os.Getenv("GLADE_HOME") == "" && os.Getenv("GLADE_ROOT") == "" {
		if root, err := lightningTestRepoRoot(); err == nil {
			if err := os.Setenv("GLADE_ROOT", root); err != nil {
				panic(err)
			}
		}
	}
	restoreDiskCache := apextest.DisableDiskCacheForTesting()
	vm.SetTypeContextVerification(true)
	vm.SetKeptDescribeVerification(true)
	vm.SetRecordPathVerification(true)
	vm.SetMemberRouteVerification(true)
	vm.SetSharedCollectionVerification(true)
	code := m.Run()
	for _, fault := range vm.TakeSharedCollectionFaults() {
		_, _ = os.Stderr.WriteString("server: " + fault + "\n")
		code = 1
	}
	if stale := storage.StaleSharedDefinition(); stale != "" {
		_, _ = os.Stderr.WriteString("server: a test changed the shared definition " + stale + "\n")
		code = 1
	}
	for _, fault := range storage.TakeRecordsTokenFaults() {
		_, _ = os.Stderr.WriteString("server: " + fault + "\n")
		code = 1
	}
	restoreDiskCache()
	if err := cleanupPrivateTemp(); err != nil {
		_, _ = os.Stderr.WriteString("clean private test temp: " + err.Error() + "\n")
		code = 1
	}
	os.Exit(code)
}
