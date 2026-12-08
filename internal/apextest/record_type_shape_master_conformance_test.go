package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDescribeMasterRecordTypeNativeGrid(t *testing.T) {
	const dir = "testdata/conformance/record_type_shape"
	rows := strings.Split(strings.TrimSuffix(readTestFile(t, filepath.Join(dir, "g3-master-org.tsv")), "\n"), "\n")
	if len(rows) != 20 || rows[0] != "class\tmethod\tmessage" {
		t.Fatal("incomplete native class API 50-68 grid")
	}

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"),
		readTestFile(t, filepath.Join(dir, "project/config/project-scratch-def.json")))
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	source := readTestFile(t, filepath.Join(dir, "G3Shape50Test.cls"))
	meta := readTestFile(t, filepath.Join(dir, "project/force-app/main/default/classes/LgShapeProbeTest.cls-meta.xml"))
	want := make(map[string]string)
	for i, row := range rows[1:] {
		version := fmt.Sprintf("%d.0", 50+i)
		name := fmt.Sprintf("G3Shape%dTest", 50+i)
		fields := strings.Split(row, "\t")
		if len(fields) != 3 || fields[0] != name || fields[1] != "observe" || !strings.HasPrefix(fields[2], "System.AssertException: Assertion Failed: OBS|") {
			t.Fatalf("invalid native row for %s", version)
		}
		want[name] = fields[2]
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, strings.ReplaceAll(source, "G3Shape50Test", name))
		writeFile(t, path+"-meta.xml", strings.ReplaceAll(meta, "62.0", version))
	}

	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			message, ok := want[result.ClassName]
			if !ok || result.MethodName != "observe" || result.Status != testreport.StatusFail || result.Problem == nil {
				t.Fatalf("unexpected case %+v", result)
			}
			if got := result.Problem.Type + ": " + result.Problem.Message; got != message {
				t.Errorf("%s: native %q, Glade %q", result.ClassName, message, got)
			}
			delete(want, result.ClassName)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing native cases: %v", want)
	}
}
