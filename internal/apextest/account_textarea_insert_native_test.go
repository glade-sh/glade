package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestAccountTextAreaInsertNative(t *testing.T) {
	const dir = "testdata/conformance/soql_quoted_numeric/textarea-access"
	root := t.TempDir()
	copyTreePlain(t, filepath.Join(dir, "project"), root)
	classes := filepath.Join(root, "force-app/main/default/classes")
	template := filepath.Join(classes, "MemoShape62Test.cls")
	source, meta := readTestFile(t, template), readTestFile(t, template+"-meta.xml")
	for version := 50; version <= 68; version++ {
		name := fmt.Sprintf("MemoShape%dTest", version)
		path := filepath.Join(classes, name+".cls")
		writeFile(t, path, strings.ReplaceAll(source, "MemoShape62Test", name))
		writeFile(t, path+"-meta.xml", strings.ReplaceAll(meta, "62.0", fmt.Sprintf("%d.0", version)))
	}
	want := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
		want[row["class"]+"."+row["method"]] = row["message"]
	}
	if len(want) != 19*6 {
		t.Fatal("expected six distinct native cases for each of 19 source versions")
	}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			key := c.ClassName + "." + c.MethodName
			message, ok := want[key]
			if !ok || c.Problem == nil {
				t.Fatalf("unexpected test result for %s", key)
			}
			if got := c.Problem.Type + ": " + c.Problem.ResultMessage(); got != message {
				t.Errorf("%s: got %q, want %q", key, got, message)
			}
			delete(want, key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing %d native cases", len(want))
	}
}
