package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestEmailRecipientGate68NativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "email_recipient_gate68")
	read := func(file string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, file))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	defaultDir := filepath.Join(root, "force-app", "main", "default")
	writeClass := func(name, source string, api int) {
		path := filepath.Join(defaultDir, "classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", fmt.Sprintf("<ApexClass><apiVersion>%d.0</apiVersion></ApexClass>", api))
	}
	worker := read("EmailGateWorker.cls.in")
	for api := 62; api < 68; api++ {
		version := fmt.Sprint(api)
		writeClass("EmailGateV"+version, strings.ReplaceAll(worker, "VERSION", version), api)
	}
	writeClass("EmailGateV68", read("EmailGateV68.cls"), 68)
	writeClass("EmailGateRoutes", read("EmailGateRoutes.cls"), 68)
	trigger := filepath.Join(defaultDir, "triggers", "EmailGateTrigger.trigger")
	writeFile(t, trigger, read("EmailGateTrigger.trigger"))
	writeFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>68.0</apiVersion></ApexTrigger>")

	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = "68.0"
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	triggers, errs := compileProjectTriggers(index)
	if len(errs) != 0 || len(triggers) != 1 {
		t.Fatalf("trigger compilation: %d triggers, errors %v", len(triggers), errs)
	}
	if err := runner.base.RegisterTrigger(triggers[0]); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymousWithOptions(read("observe.apex"), vm.CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := runner.execute(program)
	if err != nil || len(result.Debug) != 1 {
		t.Fatalf("anonymous observation: %v, %v", err, result.Debug)
	}
	var got, want map[string]string
	if err := json.Unmarshal([]byte(strings.TrimPrefix(result.Debug[0], "GATE|")), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(read("org.json")), &want); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		for route, expected := range want {
			if actual, ok := got[route]; !ok || actual != expected {
				t.Errorf("%s: got %q, native %q", route, actual, expected)
			}
		}
		if len(got) != len(want) {
			t.Errorf("got %d observations, native %d", len(got), len(want))
		}
	}
}
