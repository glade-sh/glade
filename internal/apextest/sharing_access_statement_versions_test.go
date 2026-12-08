package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestSharingAccessStatementVersions(t *testing.T) {
	const family = "testdata/conformance/sharing_access_statement_versions"
	rows := readReleaseGateTSV(t, filepath.Join(family, "org.tsv"), "api,class,method,observation")
	if len(rows) != 102 {
		t.Fatalf("got %d native observations, want 102", len(rows))
	}
	root := t.TempDir()
	project := "testdata/conformance/sharing_access_modes/project"
	base := "force-app/main/default"
	for _, path := range []string{"sfdx-project.json", base + "/objects", base + "/permissionsets", base + "/classes/SamFmt.cls", base + "/classes/SamFmt.cls-meta.xml"} {
		copyDiskRuntimeScopeProject(t, filepath.Join(project, path), filepath.Join(root, path))
	}

	expected := make(map[string]string)
	classes := make(map[string]bool)
	for _, row := range rows {
		api, class, method := row[0], row[1], row[2]
		expected[class+"."+method] = row[3]
		if classes[class] {
			continue
		}
		classes[class] = true
		var template string
		switch {
		case strings.HasPrefix(class, "Gate"):
			template = filepath.Join(family, "AccountInsert.cls")
		case strings.HasPrefix(class, "Del"):
			template = filepath.Join(family, "ReadOnlyDelete.cls")
		case class == "SamNeighbor54":
			template = "testdata/sharing_access_neighbors/classes/SamNeighbor54.cls"
		default:
			t.Fatalf("unknown capture class %s", class)
		}
		body, err := os.ReadFile(template)
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimSuffix(filepath.Base(template), ".cls")
		path := filepath.Join(root, base, "classes", class+".cls")
		writeFile(t, path, strings.Replace(string(body), "class "+name+" {", "class "+class+" {", 1))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}

	if len(expected) != len(rows) {
		t.Fatal("duplicate class and method in native observations")
	}
	index := loadTestIndex(t, root)
	opts := Options{NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict}
	var cases []TestCase
	for _, c := range Discover(index, opts) {
		if _, ok := expected[c.ClassName+"."+c.MethodName]; ok {
			cases = append(cases, c)
		}
	}
	run := RunCasesContext(t.Context(), index, opts, cases)
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			name := c.ClassName + "." + c.MethodName
			want, ok := expected[name]
			if !ok || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.Message != "Assertion Failed: RESULT => "+want {
				t.Errorf("%s: got %+v, want RESULT => %s", name, c.Problem, want)
			}
			delete(expected, name)
		}
	}
	if len(expected) != 0 {
		t.Errorf("missing observations: %v", expected)
	}
}
