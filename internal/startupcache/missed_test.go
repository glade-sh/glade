package startupcache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMissedBeforeRemembersOneKeyPerProject(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	for i, step := range []struct {
		root, key string
		want      bool
	}{
		{root, "first", false},
		{root, "first", true},
		{root, "first", true},
		{root, "second", false},
		{root, "first", false},
		{other, "first", false},
		{root, "first", true},
	} {
		if got := MissedBefore(step.root, SubdirTest, step.key); got != step.want {
			t.Errorf("step %d, key %s: %t, want %t", i, step.key, got, step.want)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(SubdirTest)))
	if err != nil || len(entries) != 1 {
		t.Fatalf("%d files are left behind, want one: %v", len(entries), err)
	}
	if err := Clear(root, SubdirTest); err != nil {
		t.Fatal(err)
	}
	if MissedBefore(root, SubdirTest, "first") {
		t.Error("clearing the cache keeps the remembered key")
	}
	// Nowhere to remember: the caller writes at once, as before.
	blocked := filepath.Join(t.TempDir(), "missing")
	if !MissedBefore(blocked, SubdirTest, "first") {
		t.Error("an unusable cache directory defers the write forever")
	}
}
