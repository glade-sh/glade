//go:build darwin || linux

package filestamp

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDeviceVerdictExpires(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	trustedDevices.Clear()
	now := time.Unix(5000, 0)
	oldClock := verdictClock
	verdictClock = func() time.Time { return now }
	t.Cleanup(func() { verdictClock = oldClock })
	calls := 0
	verdict := func(v bool) func() bool { return func() bool { calls++; return v } }

	if _, ok := fromInfo(info, verdict(false)); ok {
		t.Fatal("untrusted device stamped")
	}
	if _, ok := fromInfo(info, verdict(true)); ok || calls != 1 {
		t.Fatalf("verdict not cached inside the window (ok=%v calls=%d)", ok, calls)
	}
	now = now.Add(deviceVerdictTTL)
	if _, ok := fromInfo(info, verdict(true)); !ok || calls != 2 {
		t.Fatalf("verdict not re-checked after the window (ok=%v calls=%d)", ok, calls)
	}
}

func TestStatReturnsTheSameStampWithFewerAllocations(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "source.cls")
	if err := os.WriteFile(path, []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "source-link.cls")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{path, link, root, filepath.Join(root, "missing")} {
		_, want, wantOK := StatWithInfo(input)
		if got, ok := Stat(input); got != want || ok != wantOK {
			t.Fatalf("%s: Stat = %v, %v, StatWithInfo = %v, %v", filepath.Base(input), got, ok, want, wantOK)
		}
	}
	_, want, wantOK := StatWithInfo(path)
	if !wantOK {
		t.Skip("filesystem does not expose a trusted file stamp")
	}
	stampOnly := testing.AllocsPerRun(100, func() {
		if got, ok := Stat(path); got != want || !ok {
			t.Fatalf("Stat = %v, %v, want %v", got, ok, want)
		}
	})
	withInfo := testing.AllocsPerRun(100, func() {
		_, _, _ = StatWithInfo(path)
	})
	if stampOnly >= withInfo {
		t.Fatalf("Stat allocated %.0f times per call, StatWithInfo allocated %.0f", stampOnly, withInfo)
	}
}
