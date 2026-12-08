package filestamp

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStampChangesOnEveryRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("aaaa"), 0o600); err != nil {
		t.Fatal(err)
	}
	first, ok := Stat(path)
	if !ok {
		t.Skip("file system without a trusted ctime; stamps are never produced here")
	}
	if again, ok := Stat(path); !ok || again != first {
		t.Fatal("stamp of an untouched file changed")
	}
	// Two in-place writes within one filesystem tick can have identical
	// metadata. Observe a later tick on this device before rewriting f once.
	probe := filepath.Join(filepath.Dir(path), "clock")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if err := os.WriteFile(probe, []byte("tick"), 0o600); err != nil {
			t.Fatal(err)
		}
		tick, ok := Stat(probe)
		if !ok || tick.Dev != first.Dev {
			t.Fatal("clock probe did not produce a stamp on the target device")
		}
		if tick.Ctime > first.Ctime {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("filesystem ctime did not advance")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mtime := time.Unix(0, first.Mtime)
	if err := os.WriteFile(path, []byte("bbbb"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	next, ok := Stat(path)
	if !ok || next.Ctime <= first.Ctime {
		t.Fatal("same-size rewrite with restored mtime did not advance ctime")
	}
	if next.Dev != first.Dev || next.Ino != first.Ino || next.Size != first.Size || next.Mtime != first.Mtime {
		t.Fatalf("rewrite changed metadata besides ctime: before %+v, after %+v", first, next)
	}
	if _, ok := Stat(filepath.Dir(path)); ok {
		t.Fatal("directory stamped")
	}
	if _, ok := Stat(filepath.Join(filepath.Dir(path), "missing")); ok {
		t.Fatal("missing file stamped")
	}
}

func TestOlderThan(t *testing.T) {
	now := time.Unix(1000, 0)
	s := Stamp{Mtime: now.Add(-3 * time.Second).UnixNano(), Ctime: now.Add(-1 * time.Second).UnixNano()}
	if s.OlderThan(now, 2*time.Second) {
		t.Fatal("recent ctime must make the stamp young")
	}
	s.Ctime = now.Add(-2 * time.Second).UnixNano()
	if !s.OlderThan(now, 2*time.Second) {
		t.Fatal("stamp exactly at the age must count as old")
	}
}
