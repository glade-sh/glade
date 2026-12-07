package startupcache

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fingerprintOf(t *testing.T, root, name string) File {
	t.Helper()
	info, err := os.Stat(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return File{Path: name, Size: info.Size(), ModTime: info.ModTime().UnixNano(), SHA256: hex.EncodeToString(sum[:])}
}

func TestFileFingerprintMatches(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o700); err != nil {
		t.Fatal(err)
	}
	good := fingerprintOf(t, root, "a.txt")

	if !fileFingerprintMatches(root, good, true) {
		t.Fatal("an unchanged file must match")
	}
	mutate := map[string]func(File) File{
		"size":    func(f File) File { f.Size++; return f },
		"modtime": func(f File) File { f.ModTime++; return f },
		"hash":    func(f File) File { f.SHA256 = hex.EncodeToString(make([]byte, sha256.Size)); return f },
		"short":   func(f File) File { f.SHA256 = "abc"; return f },
	}
	for name, change := range mutate {
		if fileFingerprintMatches(root, change(good), true) {
			t.Errorf("%s change must not match", name)
		}
	}
	if fileFingerprintMatches(root, File{Path: "dir"}, true) {
		t.Error("a directory is never a matching file")
	}

	missing := File{Path: "absent.txt"}
	if fileFingerprintMatches(root, missing, true) {
		t.Error("a required missing file must not match")
	}
	if !fileFingerprintMatches(root, missing, false) {
		t.Error("an optional missing file matches while it stays missing")
	}
}

func TestFileFingerprintMatchesWithSourceDigest(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	good := fingerprintOf(t, root, "a.txt")
	digest := sha256.Sum256([]byte("hello"))
	if !fileFingerprintMatchesWithSourceDigest(root, good, true, digest, true, nil) {
		t.Fatal("a matching digest must match")
	}
	wrong := sha256.Sum256([]byte("other"))
	if fileFingerprintMatchesWithSourceDigest(root, good, true, wrong, true, nil) {
		t.Fatal("a different digest must not match")
	}
	stale := good
	stale.Size++
	if fileFingerprintMatchesWithSourceDigest(root, stale, true, digest, true, nil) {
		t.Fatal("a size change must not match even with the digest")
	}
	missing := File{Path: "absent.txt"}
	if fileFingerprintMatchesWithSourceDigest(root, missing, true, digest, true, nil) || !fileFingerprintMatchesWithSourceDigest(root, missing, false, digest, true, nil) {
		t.Fatal("missing-file handling is wrong on the digest path")
	}

	read := func(string) ([]byte, error) { return []byte("hello"), nil }
	if !fileFingerprintMatchesWithSourceDigest(root, good, true, [sha256.Size]byte{}, false, read) {
		t.Fatal("an explicit reader with matching bytes must match")
	}
	other := func(string) ([]byte, error) { return []byte("HELLO"), nil }
	if fileFingerprintMatchesWithSourceDigest(root, good, true, [sha256.Size]byte{}, false, other) {
		t.Fatal("an explicit reader with different bytes must not match")
	}
	if fileFingerprintMatchesWithSourceDigest(root, missing, true, [sha256.Size]byte{}, false, read) || !fileFingerprintMatchesWithSourceDigest(root, missing, false, [sha256.Size]byte{}, false, read) {
		t.Fatal("missing-file handling is wrong on the reader path")
	}
}

func TestFileFingerprintRejectsFileRewrittenAfterFingerprint(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	good := fingerprintOf(t, root, "a.txt")
	if err := os.WriteFile(path, []byte("jello"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Restore the recorded modification time: only the content hash can tell.
	if err := os.Chtimes(path, time.Unix(0, good.ModTime), time.Unix(0, good.ModTime)); err != nil {
		t.Fatal(err)
	}
	if fileFingerprintMatches(root, good, true) {
		t.Fatal("same size and mtime with different bytes must not match")
	}
}

func TestValidatedInputNilReceiver(t *testing.T) {
	var input *ValidatedInput
	if input.ProjectRoot() != "" || input.Digest() != "" {
		t.Fatal("a nil proof has no root or digest")
	}
}

func TestFileFingerprintFollowsAtomicSaveDuringRead(t *testing.T) {
	for _, check := range []string{"freshness", "capture", "repeated replacement"} {
		t.Run(check, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "a.cls")
			if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
				t.Fatal(err)
			}
			saved := fingerprintOf(t, root, "a.cls")
			mtime := time.Unix(0, saved.ModTime)
			reads := 0
			t.Cleanup(SetInputReadHookForTesting(func(read string) {
				if read != path {
					t.Fatalf("unexpected read of %s", read)
				}
				reads++
				if reads == 1 || check == "repeated replacement" {
					replacement := filepath.Join(root, "replacement")
					if err := os.WriteFile(replacement, []byte("jello"), 0o600); err != nil {
						t.Fatal(err)
					}
					if err := os.Chtimes(replacement, mtime, mtime); err != nil {
						t.Fatal(err)
					}
					if err := os.Rename(replacement, path); err != nil {
						t.Fatal(err)
					}
				}
			}))
			switch check {
			case "freshness":
				if fileFingerprintMatches(root, saved, true) {
					t.Fatal("the old descriptor matched after its path was replaced")
				}
			case "capture":
				got, err := fingerprintFile(root, path, true)
				if err != nil {
					t.Fatal(err)
				}
				want := fingerprintOf(t, root, "a.cls")
				if got != want {
					t.Fatalf("captured %+v, want live fingerprint %+v", got, want)
				}
			case "repeated replacement":
				if got, err := fingerprintFile(root, path, true); err == nil {
					t.Fatalf("accepted unstable file with fingerprint %+v", got)
				}
			}
			if reads != 2 {
				t.Fatalf("read %d times, want one retry", reads)
			}
		})
	}
}
