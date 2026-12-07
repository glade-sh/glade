package scripts

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// int6MetadataTempDir matches the resolved path the generator computes for its
// own location, so the audit hooks below compare the same spelling where the
// temp directory is a symlink (macOS /var).
func int6MetadataTempDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestInt6ProbeMetadataRetry(t *testing.T) {
	dir := int6MetadataTempDir(t)
	script := filepath.Join(dir, "scripts/materialize-int6-probe-metadata.py")
	writeReleaseFixtureFile(t, script, string(mustReadFile(t, "materialize-int6-probe-metadata.py")))
	root := filepath.Join(dir, "internal/gladecli/testdata/conformance/int6-probes")
	const tag = "<apiVersion>{apiVersion}</apiVersion>"
	const first = "sources/s/a/A.cls-meta.xml"
	const second = "sources/s/b/B.cls-meta.xml"
	const fixed = "sources/s/a/Fixed.cls-meta.xml"
	const floor = "<apiVersion>50.0</apiVersion>"
	writeReleaseFixtureFile(t, filepath.Join(root, first), tag)
	writeReleaseFixtureFile(t, filepath.Join(root, second), tag+tag)
	writeReleaseFixtureFile(t, filepath.Join(root, fixed), floor)
	writeReleaseFixtureFile(t, filepath.Join(root, "cases.json"), `{
		"s/a": [{"Files": {"A": "`+first+`", "Fixed": "`+fixed+`"}, "APIs": ["50.0", "68.0"]}],
		"s/b": [{"Files": {"B": "`+second+`"}, "APIs": ["50.0", "68.0"]}]
	}`)

	index := filepath.Join(root, "row-api-metadata.json")
	if err := exec.Command("python3", "-B", script).Run(); err == nil {
		t.Fatal("materialized invalid metadata")
	}
	if got := string(mustReadFile(t, filepath.Join(root, first))); got != tag {
		t.Errorf("validation failure changed the first XML to %q", got)
	}
	if _, err := os.Stat(index); !os.IsNotExist(err) {
		t.Errorf("expected no index after validation failure, got %v", err)
	}

	writeReleaseFixtureFile(t, filepath.Join(root, second), tag)
	if out, err := exec.Command("python3", "-B", script).CombinedOutput(); err != nil {
		t.Fatalf("retry: %v\n%s", err, out)
	}
	var versions map[string]string
	if err := json.Unmarshal(mustReadFile(t, index), &versions); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{first, second} {
		if versions[path] != "50.0" || string(mustReadFile(t, filepath.Join(root, path))) != floor {
			t.Errorf("retry did not index %s at its stored floor for replay at 50.0 and 68.0: %v", path, versions)
		}
	}
	if _, ok := versions[fixed]; ok {
		t.Error("retry marked fixed metadata as varying by row")
	}

	// Change the floor of already indexed files, then interrupt publication of
	// the second change. A retry must recognize both old and new disk states.
	manifest := filepath.Join(root, "cases.json")
	writeReleaseFixtureFile(t, manifest, strings.ReplaceAll(string(mustReadFile(t, manifest)), "50.0", "51.0"))
	const interrupt = `
import runpy, sys
def stop(event, args):
    if event == "os.rename" and args[1] == sys.argv[2]:
        sys.exit(91)
    if event == "open" and args[:2] == (sys.argv[2], "w"):
        sys.exit(91)
sys.addaudithook(stop)
runpy.run_path(sys.argv[1], run_name="__main__")
`
	cmd := exec.Command("python3", "-B", "-c", interrupt, script, filepath.Join(root, second))
	out, err := cmd.CombinedOutput()
	var status *exec.ExitError
	if !errors.As(err, &status) || status.ExitCode() != 91 {
		t.Fatalf("expected interruption while writing the second XML: %v\n%s", err, out)
	}
	// Read the interrupted project directly, before the retry can repair it.
	if got := string(mustReadFile(t, filepath.Join(root, first))); got != "<apiVersion>51.0</apiVersion>" {
		t.Errorf("first XML after interruption = %q, want concrete new floor", got)
	}
	if got := string(mustReadFile(t, filepath.Join(root, second))); got != floor {
		t.Errorf("second XML after interruption = %q, want concrete old floor", got)
	}
	// The manifest can change again while the index still records 50.0 and
	// the first XML contains the previously published floor of 51.0.
	writeReleaseFixtureFile(t, manifest, strings.ReplaceAll(string(mustReadFile(t, manifest)), `"51.0"`, `"52.0"`))
	if out, err := exec.Command("python3", "-B", script).CombinedOutput(); err != nil {
		t.Fatalf("retry interrupted version change: %v\n%s", err, out)
	}
	versions = nil
	if err := json.Unmarshal(mustReadFile(t, index), &versions); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{first, second} {
		if versions[path] != "52.0" || string(mustReadFile(t, filepath.Join(root, path))) != "<apiVersion>52.0</apiVersion>" {
			t.Errorf("interrupted update left stale metadata for %s: %v", path, versions)
		}
	}
	if _, ok := versions[fixed]; ok || string(mustReadFile(t, filepath.Join(root, fixed))) != floor {
		t.Error("interrupted update changed fixed metadata")
	}
}

func TestInt6ProbeMetadataOverlappingPublishers(t *testing.T) {
	dir := int6MetadataTempDir(t)
	script := filepath.Join(dir, "scripts/materialize-int6-probe-metadata.py")
	writeReleaseFixtureFile(t, script, string(mustReadFile(t, "materialize-int6-probe-metadata.py")))
	root := filepath.Join(dir, "internal/gladecli/testdata/conformance/int6-probes")
	const artifact = "sources/s/a/A.cls-meta.xml"
	xml := filepath.Join(root, artifact)
	writeReleaseFixtureFile(t, xml, "<apiVersion>{apiVersion}</apiVersion>")
	writeReleaseFixtureFile(t, filepath.Join(root, "cases.json"), `{"s/a":[{"Files":{"A":"`+artifact+`"},"APIs":["60.0","68.0"]}]}`)
	index := filepath.Join(root, "row-api-metadata.json")
	writeReleaseFixtureFile(t, index, "{}")

	// Start another publisher after the first has seen an empty index. It
	// replaces the manifest, then either waits for the lock or finishes the import
	// before the first reads its XML.
	driver := filepath.Join("testdata", "int6-metadata", "overlap.py")
	for _, args := range [][]string{{"-B", driver, script, xml, filepath.Join(root, "cases.json")}, {"-B", script}} {
		if out, err := exec.Command("python3", args...).CombinedOutput(); err != nil {
			t.Fatalf("materialize: %v\n%s", err, out)
		}
		var versions map[string]string
		if err := json.Unmarshal(mustReadFile(t, index), &versions); err != nil {
			t.Fatal(err)
		}
		if versions[artifact] != "60.0" || string(mustReadFile(t, xml)) != "<apiVersion>60.0</apiVersion>" {
			t.Errorf("expected concrete XML with indexed floor for replay, got %v", versions)
		}
	}
}
