package gladecli

import (
	"encoding/json"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A replay can observe publication in progress. The checked-in capture must
// still have exactly the concrete API version recorded for each indexed file.
func TestInt6ProbeCheckedInMetadataVersions(t *testing.T) {
	script, scratch := int6MetadataGenerator(t)
	snapshot := filepath.Join("../..", "scripts/testdata/int6-metadata/snapshot.py")
	if out, err := exec.Command("python3", "-B", snapshot, scratch).CombinedOutput(); err != nil {
		t.Fatalf("snapshot checked-in fixture: %v\n%s", err, out)
	}
	index := filepath.Join(scratch, "row-api-metadata.json")
	wantIndex := readInt6ProbeFile(t, index)
	var versions map[string]string
	if err := json.Unmarshal(wantIndex, &versions); err != nil {
		t.Fatal(err)
	}
	for artifact, version := range versions {
		source := string(readInt6ProbeFile(t, filepath.Join(scratch, artifact)))
		stored := "<apiVersion>" + version + "</apiVersion>"
		if strings.Count(source, "<apiVersion>") != 1 || strings.Count(source, stored) != 1 {
			t.Errorf("%s: expected one %s", artifact, stored)
		}
	}
	// An interrupted publisher wrote 52.0 while the index still recorded
	// 51.0. Retrying at the checked-in 50.0 floor must restore this capture.
	const artifact = "sources/design-a7c424/int6-pfg2-guided-final-15--invalid-child-field-invalid-filter-saved/classes/Int6SoqlCompileSaved.cls-meta.xml"
	path := filepath.Join(scratch, artifact)
	want := string(readInt6ProbeFile(t, path))
	if versions[artifact] != "50.0" {
		t.Fatalf("expected indexed 50.0 fixture at %s", artifact)
	}
	writeTestFile(t, path, strings.Replace(want, "<apiVersion>50.0</apiVersion>", "<apiVersion>52.0</apiVersion>", 1))
	versions[artifact] = "51.0"
	stale, err := json.Marshal(versions)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, index, string(stale))
	if out, err := exec.Command("python3", "-B", script).CombinedOutput(); err != nil {
		t.Fatalf("restore checked-in floor: %v\n%s", err, out)
	}
	if string(readInt6ProbeFile(t, path)) != want ||
		string(readInt6ProbeFile(t, index)) != string(wantIndex) {
		t.Fatal("retry did not restore the checked-in metadata and index")
	}
}

func int6MetadataGenerator(t *testing.T) (string, string) {
	t.Helper()
	const generator = "scripts/materialize-int6-probe-metadata.py"
	script := readInt6ProbeFile(t, filepath.Join("../..", generator))
	// The generator resolves its own path. Match it so the hooks below compare
	// the same spelling where the temp directory is a symlink (macOS /var).
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(repo, generator), string(script))
	root := filepath.Join(repo, "internal/gladecli/testdata/conformance/int6-probes")
	return filepath.Join(repo, generator), root
}

func TestInt6ProbeMetadataRetry(t *testing.T) {
	script, root := int6MetadataGenerator(t)
	const fixture = "C.cls-meta.xml"
	const template = "<apiVersion>{apiVersion}</apiVersion>"
	a := filepath.Join(root, "sources/s/a", fixture)
	b := filepath.Join(root, "sources/s/b", fixture)
	writeTestFile(t, a, template)
	writeTestFile(t, b, template+template)
	writeTestFile(t, filepath.Join(root, "cases.json"), `{
		"s/a": [{"Files": {"C.cls-meta.xml": "sources/s/a/C.cls-meta.xml"}, "APIs": ["50.0","68.0"]}],
		"s/b": [{"Files": {"C.cls-meta.xml": "sources/s/b/C.cls-meta.xml"}, "APIs": ["50.0","68.0"]}]
	}`)
	writeTestFile(t, filepath.Join(root, "s/org.tsv"),
		"id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue\n"+
			"a\t50.0\t\t\t\t\t\t\t\na\t68.0\t\t\t\t\t\t\t\n"+
			"b\t50.0\t\t\t\t\t\t\t\nb\t68.0\t\t\t\t\t\t\t\n")
	materialize := func() ([]byte, error) {
		return exec.Command("python3", "-B", script).CombinedOutput()
	}
	if out, err := materialize(); err == nil || !strings.Contains(string(out), "metadata does not match its owning case") {
		t.Fatalf("invalid metadata: err=%v, output=%s", err, out)
	}
	if got := string(readInt6ProbeFile(t, a)); got != template {
		t.Errorf("valid template changed during failed validation: %q", got)
	}
	writeTestFile(t, b, template)
	if out, err := materialize(); err != nil {
		t.Fatalf("retry: %v\n%s", err, out)
	}
	checkReplay := func(t *testing.T) {
		t.Helper()
		for _, path := range []string{a, b} {
			if got := string(readInt6ProbeFile(t, path)); got != "<apiVersion>50.0</apiVersion>" {
				t.Errorf("materialized %s: got %q, want capture floor 50.0", path, got)
			}
		}
		for _, row := range loadInt6ProbeRows(t, root) {
			want := "<apiVersion>" + row.APIVersion + "</apiVersion>"
			if got := row.Files[fixture]; got != want {
				t.Errorf("replay %s/%s: got %q, want %q", row.ID, row.APIVersion, got, want)
			}
		}
	}
	checkReplay(t)

	fixturePaths := func(t *testing.T) []string {
		t.Helper()
		var paths []string
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			paths = append(paths, path)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return paths
	}
	publishedPaths := fixturePaths(t)

	// Simulate process death before the index is published, and partway
	// through rendering. A already has a concrete version that needs updating.
	index := filepath.Join(root, "row-api-metadata.json")
	for _, stopBefore := range []string{index, b} {
		t.Run("interrupt-before-"+filepath.Base(stopBefore), func(t *testing.T) {
			writeTestFile(t, a, "<apiVersion>49.0</apiVersion>")
			writeTestFile(t, b, template)
			writeTestFile(t, index, `{"sources/s/a/C.cls-meta.xml":"49.0"}`)
			const interrupt = `import os, runpy, sys
target = os.path.abspath(sys.argv[2])
def stop(event, args):
    if event == "os.rename" and os.path.abspath(args[1]) == target:
        os._exit(75)
sys.addaudithook(stop)
runpy.run_path(sys.argv[1], run_name="__main__")`
			cmd := exec.Command("python3", "-B", "-c", interrupt, script, stopBefore)
			output, err := cmd.CombinedOutput()
			if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 75 {
				t.Fatalf("interrupt before %s: %v\n%s", stopBefore, err, output)
			}
			if out, err := materialize(); err != nil {
				t.Fatalf("retry after interruption: %v\n%s", err, out)
			}
			checkReplay(t)
			if got := fixturePaths(t); !slices.Equal(got, publishedPaths) {
				t.Errorf("fixture paths after retry = %v, want %v", got, publishedPaths)
			}
		})
	}

	// Replay both rows after two publishers contend for the same inputs.
	t.Run("concurrent materialization", func(t *testing.T) {
		writeTestFile(t, a, template)
		writeTestFile(t, b, template)
		writeTestFile(t, index, "{}")
		driver := filepath.Join("../..", "scripts/testdata/int6-metadata/overlap.py")
		cmd := exec.Command("python3", "-E", "-B", driver, script, a, filepath.Join(root, "cases.json"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("concurrent materialization: %v\n%s", err, out)
		}
		checkReplay(t)
	})
}
