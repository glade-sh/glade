package filestamp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatWithInfoUsesSameFileObservation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "input")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	info, stamp, ok := StatWithInfo(path)
	if !ok {
		t.Skip("filesystem does not expose a trusted file stamp")
	}
	if info == nil || info.Size() != stamp.Size || info.ModTime().UnixNano() != stamp.Mtime {
		t.Fatalf("inconsistent file info and stamp: info=%v stamp=%+v", info, stamp)
	}
	want, ok := Stat(path)
	if !ok || stamp != want {
		t.Fatalf("stamp = %+v, want %+v", stamp, want)
	}
	if info, _, ok := StatWithInfo(root); ok || info == nil || !info.IsDir() {
		t.Fatalf("directory: info=%v trusted=%t", info, ok)
	}
	if info, _, ok := StatWithInfo(filepath.Join(root, "missing")); ok || info != nil {
		t.Fatalf("missing: info=%v trusted=%t", info, ok)
	}
}

func TestFstatWithInfoMatchesStat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(path, []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, stamp, ok := FstatWithInfo(file)
	pathInfo, pathStamp, pathOK := StatWithInfo(path)
	if info == nil || pathInfo == nil || !os.SameFile(info, pathInfo) || info.Size() != 7 {
		t.Fatalf("info = %v, path info = %v", info, pathInfo)
	}
	if ok != pathOK || (ok && stamp != pathStamp) {
		t.Fatalf("fstat stamp %+v (%t), stat stamp %+v (%t)", stamp, ok, pathStamp, pathOK)
	}
	if again, againOK := Fstat(file); againOK != ok || again != stamp {
		t.Fatalf("Fstat = %+v (%t), want %+v (%t)", again, againOK, stamp, ok)
	}
}
