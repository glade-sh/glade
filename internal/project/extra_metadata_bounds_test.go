package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtraMetadataDirsWalkIsBounded(t *testing.T) {
	oldFiles, oldDepth := maxExtraMetadataFiles, maxExtraMetadataDepth
	defer func() { maxExtraMetadataFiles, maxExtraMetadataDepth = oldFiles, oldDepth }()
	maxExtraMetadataFiles, maxExtraMetadataDepth = 3, 2

	write := func(path string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	load := func(extra string) error {
		root := t.TempDir()
		write(filepath.Join(root, "sfdx-project.json"))
		if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}]}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, "force-app"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "glade.yml"), []byte("project:\n  extraMetadataDirs: [extra]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		switch extra {
		case "files":
			for _, n := range []string{"a", "b", "c", "d"} {
				write(filepath.Join(root, "extra", n+".txt"))
			}
		case "depth":
			write(filepath.Join(root, "extra", "a", "b", "c", "f.txt"))
		case "symlink":
			outside := t.TempDir()
			for _, n := range []string{"a", "b", "c", "d"} {
				write(filepath.Join(outside, n+".txt"))
			}
			if err := os.MkdirAll(filepath.Join(root, "extra"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(root, "extra", "link")); err != nil {
				t.Skip("symlinks unavailable")
			}
		default:
			write(filepath.Join(root, "extra", "a.txt"))
		}
		_, err := Load(root)
		return err
	}
	if err := load("ok"); err != nil {
		t.Fatalf("small dir: %v", err)
	}
	if err := load("files"); err == nil || !strings.Contains(err.Error(), "maximum of 3 files") {
		t.Fatalf("file bound: %v", err)
	}
	if err := load("depth"); err == nil || !strings.Contains(err.Error(), "maximum directory depth") {
		t.Fatalf("depth bound: %v", err)
	}
	if err := load("symlink"); err != nil {
		t.Fatalf("symlink must not be followed: %v", err)
	}
}
