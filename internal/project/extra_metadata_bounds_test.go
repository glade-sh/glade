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
		case "hidden":
			for _, n := range []string{".a", ".b", ".c", ".d", "a", "b", "c"} {
				write(filepath.Join(root, "extra", "nested", n+".txt"))
			}
		case "depth":
			write(filepath.Join(root, "extra", "a", "b", "c", "f.txt"))
		case "node_modules", "__tests__":
			write(filepath.Join(root, "extra", "a", "b", extra, "nested", "f.txt"))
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
	t.Run("hidden files", func(t *testing.T) {
		if err := load("hidden"); err != nil {
			t.Fatalf("hidden files must not count toward the file limit: %v", err)
		}
	})
	t.Run("elapsed time", func(t *testing.T) {
		old := maxExtraMetadataWalkTime
		t.Cleanup(func() { maxExtraMetadataWalkTime = old })
		maxExtraMetadataWalkTime = 0
		err := load("ok")
		if err == nil || !strings.Contains(err.Error(), "project.extraMetadataDirs: entry 1:") ||
			!strings.Contains(err.Error(), "exceeds the maximum walk time of 0s; narrow the directory") {
			t.Fatalf("elapsed-time bound: %v", err)
		}
	})
	if err := load("depth"); err == nil || !strings.Contains(err.Error(), "maximum directory depth") {
		t.Fatalf("depth bound: %v", err)
	}
	if err := load("symlink"); err != nil {
		t.Fatalf("symlink must not be followed: %v", err)
	}
	for _, ignored := range []string{"node_modules", "__tests__"} {
		t.Run(ignored, func(t *testing.T) {
			if err := load(ignored); err != nil {
				t.Fatalf("ignored directory at depth limit: %v", err)
			}
		})
	}
}
