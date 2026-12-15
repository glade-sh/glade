package startupcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestReleaseFormatRejectsV034Snapshot(t *testing.T) {
	root := t.TempDir()
	entry := currentStartupCacheTestEntry(t, root)
	if err := Write(&entry, SubdirTest); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(root, SubdirTest); err != nil || got == nil {
		t.Fatalf("current cache: got %v, error %v", got, err)
	}
	path := filepath.Join(root, SubdirTest, stateHeaderFile)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	header := mustUnmarshalTestCacheHeader(t, data)
	header.FormatVersion = 3 // v0.3.4 format, with all other identity fields current.
	if err := os.WriteFile(path, mustMarshalTestCacheHeader(t, header), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(root, SubdirTest); err != nil || got != nil {
		t.Fatalf("v0.3.4 cache: got %v, error %v; want cache miss", got, err)
	}
}

func TestFreshRuntimeRejectsCachePredatingSavedHeapLines(t *testing.T) {
	root := t.TempDir()
	entry := currentStartupCacheTestEntry(t, root)
	entry.RuntimeABI = "apextest-runtime-v62"
	entry.RuntimeKey = "saved-class"
	// The older payload contains the class but no second Gob record.
	entry.Runtime.Classes = []vm.Class{{Name: "SavedTest", IsTest: true}}
	if err := Write(&entry, SubdirTest); err != nil {
		t.Fatal(err)
	}
	read := func() *Entry {
		t.Helper()
		got, err := ReadFreshRuntimeWithSourceDigests(root, SubdirTest, Version, entry.RuntimeABI, entry.RuntimeKey, nil)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if read() == nil {
		t.Fatal("current payload with a zero-length line list must load")
	}
	path := filepath.Join(root, SubdirTest, stateHeaderFile)
	header, err := readTestCacheHeaderAtPath(t, path)
	if err != nil {
		t.Fatal(err)
	}
	header.FormatVersion = 4
	if err := os.WriteFile(path, mustMarshalTestCacheHeader(t, *header), 0o600); err != nil {
		t.Fatal(err)
	}
	if read() != nil {
		t.Fatal("loaded a saved class from a cache predating heap line metadata")
	}
}
