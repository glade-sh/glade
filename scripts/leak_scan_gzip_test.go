package scripts

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Repeating a gzip member yields a concatenated gzip stream of the requested
// expanded size without allocating the expanded fixture.
func gzipMember(t *testing.T, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func describePack(count uint32, members ...[]byte) []byte {
	data := []byte("GLADEC2\x00")
	data = binary.BigEndian.AppendUint32(data, 2)
	data = binary.BigEndian.AppendUint32(data, count)
	return bytes.Join(append([][]byte{data}, members...), nil)
}

// The generated policy is gzip-compressed text. The scanner must inspect its
// contents and continue to reject malformed or non-text binary assets.
func TestLeakScanGzipText(t *testing.T) {
	script, err := filepath.Abs("leak-scan.sh")
	if err != nil {
		t.Fatal(err)
	}
	personal := "/Us" + "ers/someone/private"
	mib := gzipMember(t, bytes.Repeat([]byte{'x'}, 1<<20))
	clean := gzipMember(t, []byte(`{"name":"clean"}`))
	hit := gzipMember(t, []byte(`{"name":"synthetic-private-token"}`))
	left := gzipMember(t, []byte(`{"edge":1}`))
	right := gzipMember(t, []byte(`{"edge":2}`))
	leadByte := gzipMember(t, []byte{0xc3})
	trailByte := gzipMember(t, []byte{0xa9})
	// Split the literal across a 64 KiB scan boundary, inside a single line.
	boundary := append(bytes.Repeat([]byte{'x'}, (64<<10)-5), "SyNtHeTiC-private-token"...)
	for _, tc := range []struct {
		name       string
		file       string
		content    []byte
		compress   bool
		wantFail   bool
		wantOutput string
	}{
		{"safe text", "policy.json.gz", []byte("synthetic policy\n"), true, false, "leak-scan: clean"},
		{"personal path", "policy.json.gz", []byte("synthetic policy\n" + personal + "\n"), true, true, "personal-path"},
		{"denylist entry", "policy.json.gz", []byte("synthetic-private-token\n"), true, true, "denylist"},
		{"binary payload", "policy.json.gz", []byte{'a', 0, 'b'}, true, true, "binary"},
		{"invalid gzip", "policy.json.gz", []byte{'a', 0, 'b'}, false, true, "binary"},
		{"allowlisted invalid gzip", "reviewed.gz", []byte{'a', 0, 'b'}, false, false, "binary change accepted by allow list: reviewed.gz"},
		{"allowlisted gzip with finding", "reviewed.gz", hit, false, true, "denylist"},
		{"allowlisted gzip suffix with text path", "reviewed.gz", []byte("synthetic policy\n" + personal + "\n"), false, true, "file 1:2: personal-path"},
		{"allowlisted pack suffix with text entry", "reviewed.pack", []byte("synthetic-private-token\n"), false, true, "file 1:1: denylist"},
		{"truncated gzip", "policy.json.gz", []byte{0x1f, 0x8b, 0x08}, false, true, "binary"},
		{"unsupported filename", "unsafe name.gz", []byte("synthetic policy\n"), true, true, "binary"},
		{"large clean text", "policy.json.gz", bytes.Repeat(mib, 65), false, false, "leak-scan: clean"},
		{"late match", "policy.json.gz", append(bytes.Repeat(mib, 65), hit...), false, true, "denylist"},
		{"chunk boundary", "policy.json.gz", boundary, true, true, "denylist"},
		{"long home directory", "policy.json.gz", []byte("/ho" + "me/" + strings.Repeat("x", 256<<10) + "/end"), true, true, "personal-path"},
		{"oversized expansion", "policy.json.gz", append(bytes.Repeat(mib, 1024), clean...), false, true, "binary"},
		{"gzip with pack suffix", "catalog.pack", clean, false, false, "decoded binary scanned"},
		{"safe pack", "catalog.pack", describePack(2, clean, clean), false, false, "leak-scan: clean"},
		{"packed entry", "catalog.pack", describePack(2, clean, hit), false, true, "denylist"},
		{"independent pack members", "catalog.pack", describePack(2, left, right), false, false, "clean (2 added lines scanned"},
		{"independent pack member encoding", "catalog.pack", describePack(2, leadByte, trailByte), false, true, "binary"},
		{"continuous gzip members", "policy.json.gz", bytes.Join([][]byte{left, right}, nil), false, true, "denylist"},
		{"missing member", "catalog.pack", describePack(2, clean), false, true, "binary"},
		{"extra member", "catalog.pack", describePack(1, clean, clean), false, true, "binary"},
		{"trailing garbage", "catalog.pack", append(describePack(1, clean), 0), false, true, "binary"},
		{"unknown pack format", "catalog.pack", []byte("plain text"), false, true, "binary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			git := func(args ...string) {
				t.Helper()
				cmd := exec.Command("git", args...)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git: %s: %v", out, err)
				}
			}
			git("init", "-q")
			if err := os.WriteFile(filepath.Join(dir, "base"), []byte("base\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(dir, ".github"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".github", "leak-scan-binary-allow.txt"), []byte("reviewed.gz\nreviewed.pack\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			git("add", "base", ".github/leak-scan-binary-allow.txt")
			git("commit", "-qm", "base")
			data := tc.content
			if tc.compress {
				data = gzipMember(t, data)
			}
			if err := os.WriteFile(filepath.Join(dir, tc.file), data, 0o644); err != nil {
				t.Fatal(err)
			}
			git("add", tc.file)
			git("commit", "-qm", "change")
			cmd := exec.Command("bash", script, "--range", "HEAD~1..HEAD")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "LEAK_SCAN_DENYLIST=synthetic-private-token\n"+`1}{"edge":2`)
			out, err := cmd.CombinedOutput()
			if tc.wantFail != (err != nil) || !strings.Contains(string(out), tc.wantOutput) {
				t.Fatalf("want failure %v and %q; got %v: %s", tc.wantFail, tc.wantOutput, err, out)
			}
			if strings.Contains(string(out), "someone") || strings.Contains(string(out), "synthetic-private-token") {
				t.Fatalf("scanner exposed matched content: %s", out)
			}
		})
	}
}
