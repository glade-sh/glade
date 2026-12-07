package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBatchLocatorExecuteFailureNamedNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g10/batch_locator_fault_r3g6"
	read := func(name string) string { return readR3G6FlowFixture(t, fixture, name) }
	for _, line := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		row := strings.SplitN(line, "\t", 3)
		if row[1] != "istest" {
			continue
		}
		api, observation := row[0], row[2]
		t.Run(api, func(t *testing.T) {
			version := strings.TrimSuffix(api, ".0")
			root := setupR3G6FlowProject(t, api)
			meta := filepath.Join(root, "force-app/main/default")
			for _, name := range []string{"R3G6LocatorVERSION", "R3G6LocatorVERSIONTest"} {
				source := strings.ReplaceAll(read(name+".cls"), "VERSION", version)
				writeR3G6FlowClass(t, meta, strings.ReplaceAll(name, "VERSION", version), api, source)
			}
			trigger := filepath.Join(meta, "triggers/R3G6BatchIngress.trigger")
			writeFile(t, trigger, read("R3G6BatchIngress.trigger"))
			writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>")
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"R3G6Locator" + version + "Test"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one named case, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || !strings.Contains(problem.ResultMessage(), "R3G6_BATCH|"+observation) {
				t.Fatalf("named outcome = %+v, native = %s", problem, observation)
			}
		})
	}
}

func readR3G6FlowFixture(t *testing.T, dir, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func setupR3G6FlowProject(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	return root
}

func writeR3G6FlowClass(t *testing.T, meta, class, api, body string) {
	t.Helper()
	path := filepath.Join(meta, "classes", class+".cls")
	writeFile(t, path, body)
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
}
