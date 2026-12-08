package scripts

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestReleaseChecksumsCoverAssetsAndFinalBundle(t *testing.T) {
	root := t.TempDir()
	dist := filepath.Join(root, "dist")
	bundle := "glade-release-artifacts-v1.2.3.tar.gz"
	files := map[string]string{
		"glade_v1.2.3_linux_amd64.tar.gz":               "fake archive",
		"glade_v1.2.3_linux_amd64.tar.gz.sha256":        "fake sidecar",
		"glade_v1.2.3_linux_amd64.tar.gz.sbom.json":     "fake SBOM",
		"glade_v1.2.3_linux_amd64.tar.gz.sigstore.json": "fake signed provenance",
		"release-manifest-linux-amd64.json":             "fake platform manifest",
		"release-manifest.json":                         "fake combined manifest",
		"index.json":                                    "fake index",
		"required-ci-attestation.json":                  "fake CI approval",
		"salesforce-release-authority.json":             "fake Salesforce approval",
	}
	for name, content := range files {
		writeReleaseFixtureFile(t, filepath.Join(dist, name), content)
	}
	// Versioned mirrors carry their own checksums and are outside the root inventory.
	writeReleaseFixtureFile(t, filepath.Join(dist, "v1.2.3", "release-manifest.json"), files["release-manifest.json"])
	verifyInventory := func() string {
		t.Helper()
		runCommandOutput(t, ".", "python3", "release-checksums.py", dist)
		names := make([]string, 0, len(files))
		for name := range files {
			names = append(names, name)
		}
		sort.Strings(names)
		var want strings.Builder
		for _, name := range names {
			fmt.Fprintf(&want, "%x  ./%s\n", sha256.Sum256([]byte(files[name])), name)
		}
		got := string(mustReadFile(t, filepath.Join(dist, "SHA256SUMS.txt")))
		if got != want.String() {
			t.Fatalf("checksum inventory differs:\n%s", got)
		}
		runCommandOutput(t, ".", "python3", "release-checksums.py", "--check", dist)
		runCommandOutput(t, dist, "shasum", "-a", "256", "-c", "SHA256SUMS.txt")
		return got
	}

	inner := verifyInventory()
	runCommandOutput(t, ".", "python3", "release-bundle.py", dist, filepath.Join(root, bundle))
	if err := os.Rename(filepath.Join(root, bundle), filepath.Join(dist, bundle)); err != nil {
		t.Fatal(err)
	}
	bundlePath := filepath.Join(dist, bundle)
	if got := string(releaseArchiveFiles(t, bundlePath)["SHA256SUMS.txt"]); got != inner {
		t.Fatalf("bundle checksum inventory differs:\n%s", got)
	}
	files[bundle] = string(mustReadFile(t, bundlePath))
	verifyInventory()

	sbom := "glade_v1.2.3_linux_amd64.tar.gz.sbom.json"
	writeReleaseFixtureFile(t, filepath.Join(dist, sbom), "changed SBOM")
	cmd := exec.Command("shasum", "-a", "256", "-c", "SHA256SUMS.txt")
	cmd.Dir = dist
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), sbom+": FAILED") {
		t.Fatalf("checksum check accepted changed SBOM: %v\n%s", err, out)
	}
}

func TestReleaseChecksumsPreserveBuildLabelOnNormalizingFilesystem(t *testing.T) {
	dist := t.TempDir()
	// U+037E GREEK QUESTION MARK canonically decomposes to ASCII ';'.
	const declared = "glade_qa\u037e_linux_amd64.tar.gz"
	const listed = "glade_qa;_linux_amd64.tar.gz"
	const archive = "fake archive"
	items := []struct{ suffix, data string }{
		{"", archive},
		{".sbom.json", "fake SBOM"},
		{".sha256", fmt.Sprintf("%x  ./%s\n", sha256.Sum256([]byte(archive)), declared)},
	}
	var want strings.Builder
	for _, item := range items {
		writeReleaseFixtureFile(t, filepath.Join(dist, listed+item.suffix), item.data)
		fmt.Fprintf(&want, "%x  ./%s\n", sha256.Sum256([]byte(item.data)), declared+item.suffix)
	}

	// List the real, decomposed filenames and normalize filesystem lookups.
	// Path.name still preserves the spelling the checksum writer puts in a row.
	const normalizingFilesystem = `
from pathlib import Path
import runpy
import unicodedata
from unittest.mock import patch

with patch.object(Path, "__fspath__", lambda path: unicodedata.normalize("NFD", str(path))):
    runpy.run_path("release-checksums.py", run_name="__main__")
`
	runCommandOutput(t, ".", "python3", "-c", normalizingFilesystem, dist)
	if got := string(mustReadFile(t, filepath.Join(dist, "SHA256SUMS.txt"))); got != want.String() {
		t.Fatalf("checksum inventory = %q, want %q", got, want.String())
	}
	runCommandOutput(t, ".", "python3", "-c", normalizingFilesystem, "--check", dist)
}

func TestReleaseChecksumsRejectMissingInventoryEntry(t *testing.T) {
	dist := t.TempDir()
	writeReleaseFixtureFile(t, filepath.Join(dist, "archive.tar.gz"), "archive")
	runCommandOutput(t, ".", "python3", "release-checksums.py", dist)
	writeReleaseFixtureFile(t, filepath.Join(dist, "archive.tar.gz.sigstore.json"), "provenance")
	cmd := exec.Command("python3", "release-checksums.py", "--check", dist)
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "checksum inventory or digest mismatch") {
		t.Fatalf("incomplete manifest was accepted: %v\n%s", err, out)
	}
}
