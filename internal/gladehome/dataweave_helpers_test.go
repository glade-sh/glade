package gladehome

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func writeToolScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires a POSIX shell")
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestJava17VersionAcceptsOnlyJava17Banners(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, body string
		wantErr    string
	}{
		{"openjdk 17", `echo 'openjdk version "17.0.9" 2023-10-17' >&2`, ""},
		{"javac 17", `echo 'javac 17.0.2'`, ""},
		{"java 17 plain", `echo 'java version "17"'`, ""},
		{"java 21", `echo 'openjdk version "21.0.1" 2023-10-17' >&2`, "requires Java17 tools"},
		{"java 11", `echo 'javac 11.0.2'`, "requires Java17 tools"},
		{"java 170", `echo 'javac 170.0.1'`, "requires Java17 tools"},
		{"empty", `true`, "requires Java17 tools"},
		{"failing", `exit 4`, "inspect Java17 tool"},
		{"oversized", `echo 'javac 17.0.2'; head -c 20000 /dev/zero | tr '\0' x`, "requires Java17 tools"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tool := writeToolScript(t, dir, strings.ReplaceAll(tc.name, " ", "_"), tc.body)
			got, err := java17Version(context.Background(), tool, "-version")
			if tc.wantErr == "" {
				if err != nil || got == "" {
					t.Fatalf("got %q err %v", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
		})
	}
	if _, err := java17Version(context.Background(), filepath.Join(dir, "absent"), "-version"); err == nil {
		t.Fatal("a missing tool must fail")
	}
}

func TestDataWeaveCommandOutputCapsAtSixteenKiB(t *testing.T) {
	var out dataWeaveCommandOutput
	chunk := []byte(strings.Repeat("x", 10<<10))
	if n, err := out.Write(chunk); err != nil || n != len(chunk) || out.exceeded {
		t.Fatalf("first write n=%d err=%v exceeded=%v", n, err, out.exceeded)
	}
	if n, err := out.Write(chunk); err != nil || n != len(chunk) || !out.exceeded {
		t.Fatalf("second write n=%d err=%v exceeded=%v", n, err, out.exceeded)
	}
	if out.Len() != 16<<10 {
		t.Fatalf("retained %d bytes", out.Len())
	}
	if n, err := out.Write([]byte("more")); err != nil || n != 4 || out.Len() != 16<<10 {
		t.Fatalf("write at cap n=%d err=%v len=%d", n, err, out.Len())
	}
}

// exec.Cmd copies pipe output with io.Copy, which prefers the
// destination's ReadFrom. The cap must hold on that path too.
func TestDataWeaveCommandOutputCapsThroughIOCopy(t *testing.T) {
	var out dataWeaveCommandOutput
	src := struct{ io.Reader }{strings.NewReader(strings.Repeat("x", 20<<10))}
	if _, err := io.Copy(&out, src); err != nil {
		t.Fatal(err)
	}
	if !out.exceeded || out.Len() != 16<<10 {
		t.Fatalf("exceeded=%v len=%d, want true and %d", out.exceeded, out.Len(), 16<<10)
	}
}

func TestDataWeaveFileHash(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("abc"))
	got, err := dataWeaveFileHash(path)
	if err != nil || got != hex.EncodeToString(sum[:]) {
		t.Fatalf("hash = %q err %v", got, err)
	}
	if _, err := dataWeaveFileHash(filepath.Join(filepath.Dir(path), "missing")); err == nil {
		t.Fatal("missing file must fail")
	}
}

func TestDataWeaveAdapterKeyDependsOnJavacDigest(t *testing.T) {
	identity := dataweave.BuildIdentity{AdapterBuildKey: "key"}
	a := dataWeaveAdapterKey(identity, "javac-a")
	if len(a) != 64 || a == dataWeaveAdapterKey(identity, "javac-b") {
		t.Fatalf("key = %q", a)
	}
	if a != dataWeaveAdapterKey(identity, "javac-a") {
		t.Fatal("key must be deterministic")
	}
	if a == dataWeaveAdapterKey(dataweave.BuildIdentity{AdapterBuildKey: "other"}, "javac-a") {
		t.Fatal("key must depend on the adapter build key")
	}
}

func TestDataWeaveAdapterFilesRejectsUnexpectedLayouts(t *testing.T) {
	write := func(root, name, body string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("empty directory misses the owned files", func(t *testing.T) {
		if _, err := dataWeaveAdapterFiles(t.TempDir()); err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("unexpected directory", func(t *testing.T) {
		root := t.TempDir()
		write(root, "extra/file", "x")
		if _, err := dataWeaveAdapterFiles(root); err == nil || !strings.Contains(err.Error(), "unexpected DataWeave adapter directory") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("unexpected nested resource", func(t *testing.T) {
		root := t.TempDir()
		write(root, "META-INF/services/other", "x")
		if _, err := dataWeaveAdapterFiles(root); err == nil || !strings.Contains(err.Error(), "unexpected DataWeave adapter resource") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("symbolic link", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need privileges")
		}
		root := t.TempDir()
		target := filepath.Join(t.TempDir(), "target")
		if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(root, "Adapter.java")); err != nil {
			t.Fatal(err)
		}
		if _, err := dataWeaveAdapterFiles(root); err == nil || !strings.Contains(err.Error(), "symbolic links") {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("missing directory", func(t *testing.T) {
		if _, err := dataWeaveAdapterFiles(filepath.Join(t.TempDir(), "absent")); err == nil {
			t.Fatal("expected error")
		}
		if err := verifyDataWeaveAdapter(filepath.Join(t.TempDir(), "absent"), nil); err == nil {
			t.Fatal("verify must propagate the error")
		}
	})
}

func TestInstallDataWeaveRejectsBadJavaHome(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	if _, err := InstallDataWeave(context.Background(), "  "); err == nil || !strings.Contains(err.Error(), "--java-home") {
		t.Fatalf("blank java home error = %v", err)
	}
	if _, err := InstallDataWeave(context.Background(), filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("missing java home must fail")
	}
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallDataWeave(context.Background(), home); err == nil {
		t.Fatal("a JDK without java must fail")
	}
	writeToolScript(t, filepath.Join(home, "bin"), "java", `echo 'openjdk version "21" ' >&2`)
	if _, err := InstallDataWeave(context.Background(), home); err == nil || !strings.Contains(err.Error(), "requires Java17 tools") {
		t.Fatalf("non-17 java error = %v", err)
	}
	writeToolScript(t, filepath.Join(home, "bin"), "java", `echo 'openjdk version "17.0.1" ' >&2`)
	writeToolScript(t, filepath.Join(home, "bin"), "javac", `echo 'javac 8'`)
	if _, err := InstallDataWeave(context.Background(), home); err == nil || !strings.Contains(err.Error(), "requires Java17 tools") {
		t.Fatalf("non-17 javac error = %v", err)
	}
}
