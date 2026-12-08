package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func runReviewDMLNativeRows(t *testing.T, family string, rowCount int) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", family)
	read := func(name string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	const frame = "System.debug( 'GLADE_R4G1|' + "
	probe := read("probe.apex")
	anonymous := probe
	if file, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex")); err == nil {
		anonymous = string(file)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	header, rows, ok := strings.Cut(strings.TrimSpace(read("org.tsv")), "\n")
	lines := strings.Split(rows, "\n")
	if !ok || header != "api\troute\tobservation" || len(lines) != rowCount {
		t.Fatalf("invalid %s native table", family)
	}
	for _, line := range lines {
		cells := strings.SplitN(line, "\t", 3)
		if len(cells) != 3 {
			t.Fatalf("invalid native row %q", line)
		}
		api, route, expected := cells[0], cells[1], cells[2]
		t.Run(api+"/"+route, func(t *testing.T) {
			source := probe
			if route == "anonymous" {
				source = anonymous
			}
			if !strings.Contains(source, frame) {
				t.Fatal("missing native observation")
			}
			source = strings.Replace(source, frame, "System.assertEquals('"+strings.ReplaceAll(expected, "'", "\\'")+"', ", 1)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			switch route {
			case "anonymous/insertAsync", "anonymous/insertImmediate", "istest/insertAsync", "istest/insertImmediate":
				replayRejectedUserInsertAlias(t, api, route, expected, anonymous, probe)
			case "anonymous":
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0o755); err != nil {
					t.Fatal(err)
				}
				index := loadTestIndex(t, root)
				org := orgFromIndex(index)
				org.APIVersion = api
				machine := vm.New(nil)
				machine.SetOrg(&org)
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			case "istest":
				dir := filepath.Join(root, "force-app", "main", "default", "classes")
				writeFile(t, filepath.Join(dir, "DMLObservation.cls"), "@IsTest private class DMLObservation { @IsTest static void probe() {\n"+source+"\n} }")
				writeFile(t, filepath.Join(dir, "DMLObservation.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				run := Run(loadTestIndex(t, root), Options{Parallelism: 1})
				if run.Summary().Passed != 1 {
					t.Fatalf("%+v: %s", run.Summary(), firstRunProblem(run))
				}
			default:
				t.Fatalf("unexpected route %q", route)
			}
		})
	}
}
