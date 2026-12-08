package scripts

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type gobInner struct {
	Label string
	Raw   []byte
	Tags  map[string]string
}

type gobOuter struct {
	Name   string
	Count  int
	Ratio  float64
	Items  []gobInner
	ByKey  map[string]gobInner
	Any    interface{}
	Opaque []byte
}

type gobEnvelope struct {
	Any  any
	Tail string
}

type gobNestedInterface struct {
	Static gobDependency
	Inside any
}

type gobDependency struct {
	Text string
}

func gobBytes(t *testing.T, values ...interface{}) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	for _, v := range values {
		if err := enc.Encode(v); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func gobTestRepo(t *testing.T) (string, func(...string) string) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git: %s: %v", out, err)
		}
		return string(out)
	}
	git("init", "-q")
	return dir, git
}

// Gob files are walked value by value: every string, byte slice and map key or
// value is scanned like text, and a stream that does not parse still fails.
func TestLeakScanGob(t *testing.T) {
	script, err := filepath.Abs("leak-scan.sh")
	if err != nil {
		t.Fatal(err)
	}
	gob.Register(gobInner{})
	gob.Register(gobNestedInterface{})
	const token = "synthetic-private-token"
	personal := "/Us" + "ers/someone/private"
	base := func() gobOuter {
		return gobOuter{
			Name:  "clean",
			Count: 3,
			Ratio: 1.5,
			Items: []gobInner{{Label: "a", Raw: []byte{0, 1, 2, 0xff}, Tags: map[string]string{"k": "v"}}},
			ByKey: map[string]gobInner{"key": {Label: "b"}},
			Any:   gobInner{Label: "iface"},
		}
	}
	with := func(edit func(*gobOuter)) []byte {
		v := base()
		edit(&v)
		return gobBytes(t, v)
	}
	clean := gobBytes(t, base())
	array := gobBytes(t, [2]int{11, 12})
	// This small definition and value each have a one-byte frame length.
	definitionEnd := 1 + int(array[0])
	definition := array[:definitionEnd]
	valueFrame := array[definitionEnd:]
	if len(valueFrame) != 1+int(valueFrame[0]) || !bytes.HasSuffix(valueFrame, []byte{0, 2, 22, 24}) {
		t.Fatal("unexpected Go gob array encoding")
	}
	duplicate := append(bytes.Clone(definition), array...)
	mismatched := bytes.Clone(array[:len(array)-1])
	mismatched[definitionEnd]--
	mismatched[len(mismatched)-2] = 1 // One encoded element in a declared [2]int.
	for _, data := range [][]byte{definition, duplicate, mismatched} {
		var dest [2]int
		err := gob.NewDecoder(bytes.NewReader(data)).Decode(&dest)
		if err == nil || (bytes.Equal(data, definition) && err != io.ErrUnexpectedEOF) {
			t.Fatalf("unexpected Go decode result for malformed gob: %v", err)
		}
	}
	firstUse := func(value any) []byte {
		t.Helper()
		data := gobBytes(t, gobEnvelope{Any: value, Tail: "after interface"})
		var decoded gobEnvelope
		if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&decoded); err != nil || decoded.Tail != "after interface" {
			t.Fatalf("Go failed to decode first-use interface: %v", err)
		}
		return data
	}
	items := make([]any, 256)
	for i := range items {
		items[i] = gobInner{Label: "clean"}
	}
	firstUseCollection := gobBytes(t, items)
	var decodedItems []any
	if err := gob.NewDecoder(bytes.NewReader(firstUseCollection)).Decode(&decodedItems); err != nil || len(decodedItems) != len(items) {
		t.Fatalf("Go failed to decode first-use interface collection: %v", err)
	}
	for _, tc := range []struct {
		name       string
		data       []byte
		wantFail   bool
		wantOutput string
	}{
		{"first-use interface", firstUse(gobInner{Label: "clean"}), false, "decoded binary scanned"},
		{"first-use interface collection", firstUseCollection, false, "decoded binary scanned"},
		{"nested first-use interface", firstUse(gobNestedInterface{
			Static: gobDependency{Text: "dependency"},
			Inside: gobInner{Label: "clean"},
		}), false, "decoded binary scanned"},
		{"planted nested first-use interface", firstUse(gobNestedInterface{
			Static: gobDependency{Text: "dependency"},
			Inside: gobInner{Label: token},
		}), true, "denylist"},
		{"clean gob", clean, false, "decoded binary scanned"},
		{"clean top-level string", gobBytes(t, "plain"), false, "decoded binary scanned"},
		{"two values", gobBytes(t, base(), base()), false, "decoded binary scanned"},
		{"planted string", with(func(o *gobOuter) { o.Name = "x " + token + " y" }), true, "denylist"},
		{"planted bytes", with(func(o *gobOuter) { o.Opaque = []byte("a\x00" + token) }), true, "denylist"},
		{"planted nested label", with(func(o *gobOuter) { o.Items[0].Label = token }), true, "denylist"},
		{"planted nested raw", with(func(o *gobOuter) { o.Items[0].Raw = []byte(token) }), true, "denylist"},
		{"planted map key", with(func(o *gobOuter) { o.ByKey[token] = gobInner{} }), true, "denylist"},
		{"planted map value", with(func(o *gobOuter) { o.Items[0].Tags["k"] = token }), true, "denylist"},
		{"planted interface value", with(func(o *gobOuter) { o.Any = gobInner{Label: token} }), true, "denylist"},
		{"planted top-level string", gobBytes(t, token), true, "denylist"},
		{"personal path", with(func(o *gobOuter) { o.Name = personal }), true, "personal-path"},
		{"denylist across chunks", gobBytes(t, strings.Repeat("x", (64<<10)-5)+token), true, "denylist"},
		{"denylist split between values", gobBytes(t, token[:5], token[5:]), false, "decoded binary scanned"},
		{"runner paths", gobBytes(t, strings.Repeat("/ho"+"me/runner/", 12000)), false, "decoded binary scanned"},
		{"long split home path", gobBytes(t, "/ho"+"me/"+strings.Repeat("x", 128<<10)+"/tail"), true, "personal-path"},
		{"valid array", array, false, "decoded binary scanned"},
		{"empty array", gobBytes(t, [0]int{}), false, "decoded binary scanned"},
		{"type definition only", definition, true, "binary change cannot be scanned"},
		{"type definition after a value", append(gobBytes(t, "plain"), definition...), true, "binary change cannot be scanned"},
		{"duplicate type definition", duplicate, true, "binary change cannot be scanned"},
		{"array count mismatch", mismatched, true, "binary change cannot be scanned"},
		{"truncated", clean[:len(clean)-3], true, "binary change cannot be scanned"},
		{"trailing garbage", append(append([]byte{}, clean...), 0x05), true, "binary change cannot be scanned"},
		{"not gob", []byte("plain text, not a gob stream"), true, "binary change cannot be scanned"},
		{"empty", nil, true, "binary change cannot be scanned"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, git := gobTestRepo(t)
			if err := os.WriteFile(filepath.Join(dir, "base"), []byte("base\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			git("add", "base")
			git("commit", "-qm", "base")
			if err := os.WriteFile(filepath.Join(dir, "cache.gob"), tc.data, 0o644); err != nil {
				t.Fatal(err)
			}
			git("add", "cache.gob")
			git("commit", "-qm", "change")
			cmd := exec.Command("bash", script, "--range", "HEAD~1..HEAD")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "LEAK_SCAN_DENYLIST="+token)
			out, err := cmd.CombinedOutput()
			if tc.wantFail != (err != nil) || !strings.Contains(string(out), tc.wantOutput) {
				t.Fatalf("want failure %v and %q; got %v: %s", tc.wantFail, tc.wantOutput, err, out)
			}
			if strings.Contains(string(out), "someone") || strings.Contains(string(out), token) {
				t.Fatalf("scanner exposed matched content: %s", out)
			}
		})
	}
}

func TestLeakScanGobRecordBound(t *testing.T) {
	const chunk = 64 << 10
	for _, tc := range []struct {
		name string
		text string
	}{
		{"ASCII", strings.Repeat("a", 2*chunk)},
		{"UTF-8 crossing boundary", strings.Repeat("a", chunk-1) + "é" + strings.Repeat("b", chunk-1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command("python3", "-c", `
import runpy
import sys

helper = runpy.run_path("leak-scan-expand-gzip.py")
helper["decoded_records"](helper["gob_chunks"](sys.stdin.buffer.read()), sys.stdout.buffer)
`)
			cmd.Stdin = bytes.NewReader(gobBytes(t, tc.text))
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			var joined bytes.Buffer
			for _, record := range bytes.Split(bytes.TrimSuffix(out, []byte("\n")), []byte("\n")) {
				// Each AWK record has a one-byte protocol prefix.
				if len(record) < 1 || len(record) > chunk+1 {
					t.Fatalf("record length %d outside 1..%d", len(record), chunk+1)
				}
				joined.Write(record[1:])
			}
			if joined.String() != tc.text {
				t.Fatal("decoded records lost field content")
			}
		})
	}
}

func TestLeakScanGobEditedRename(t *testing.T) {
	script, err := filepath.Abs("leak-scan.sh")
	if err != nil {
		t.Fatal(err)
	}
	const token = "synthetic-private-token"
	for _, tc := range []struct {
		name       string
		suffix     string
		wantFail   bool
		wantOutput string
	}{
		{"clean", "clean after rename", false, "decoded binary scanned"},
		{"denylisted", token, true, "denylist"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, git := gobTestRepo(t)
			git("config", "diff.renames", "true")
			payload := strings.Repeat("a", 8192)
			write := func(path, suffix string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, path), gobBytes(t, payload+suffix+strings.Repeat(" ", 32-len(suffix))), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write("cache.gob", "clean before rename")
			git("add", "cache.gob")
			git("commit", "-qm", "base")
			git("mv", "cache.gob", "renamed-cache.gob")
			write("renamed-cache.gob", tc.suffix)
			git("add", "renamed-cache.gob")
			git("commit", "-qm", "edited rename")
			if status := git("diff", "--name-status", "HEAD~1..HEAD"); !strings.HasPrefix(status, "R099\t") {
				t.Fatalf("wanted an R099 rename, got %q", status)
			}
			cmd := exec.Command("bash", script, "--range", "HEAD~1..HEAD")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "LEAK_SCAN_DENYLIST="+token)
			out, err := cmd.CombinedOutput()
			if tc.wantFail != (err != nil) || !strings.Contains(string(out), tc.wantOutput) {
				t.Fatalf("want failure %v and %q; got %v: %s", tc.wantFail, tc.wantOutput, err, out)
			}
		})
	}
}
