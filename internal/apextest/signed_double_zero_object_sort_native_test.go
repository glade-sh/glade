package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE testdata/signed_double_zero_object_sort/org.tsv records Object-list
// sorting on anonymous and named test routes.
func TestSignedDoubleZeroObjectSortNative(t *testing.T) {
	dir := filepath.Join("testdata", "signed_double_zero_object_sort")
	caseNames := []string{"orders", "duplicates", "boundaries"}
	for _, version := range signedZeroNativeRows(t, dir, caseNames, nativeAPIs50Through68()...) {
		api := version.api
		suffix := signedZeroSourceSuffix(api, "62.0", "67.0", "68.0")
		probe := "ZeroObjectSort" + suffix
		classes := map[string]string{}
		entries, err := os.ReadDir(filepath.Join(dir, "classes"))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), probe) || !strings.HasSuffix(entry.Name(), ".cls") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, "classes", entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			classes[strings.TrimSuffix(entry.Name(), ".cls")] = string(b)
		}
		index := nativeBoundaryIndex(t, api, classes, nil)
		if index.HasErrors() {
			t.Fatalf("index: %v", index.Diagnostics)
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		for _, row := range version.rows {
			id, route, want := row[0], row[2], row[3]
			t.Run(api+"/"+id+"/"+route, func(t *testing.T) {
				machine := runner.newMachine()
				var executionError error
				switch route {
				case "anonymous":
					b, err := os.ReadFile(filepath.Join(dir, strings.SplitN(id, "_", 2)[0]+suffix+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					program, err := vm.CompileAnonymousWithOptions(string(b), vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, executionError = machine.Execute(program)
				case "istest":
					method := strings.SplitN(id, "_", 2)[0]
					class := probe + strings.ToUpper(method[:1]) + method[1:] + "Test"
					cases := Discover(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe"})
					if len(cases) != 1 {
						t.Fatalf("named discovery: %d", len(cases))
					}
					methods, methodErrors := compileTestMethods(cases)
					programs, programErrors := compileTestInvokePrograms(cases)
					key := testCaseKey(cases[0])
					if methodErrors[key] != nil || programErrors[key] != nil {
						t.Fatalf("compile: %v %v", methodErrors[key], programErrors[key])
					}
					if err := machine.RegisterMethod(methods[key]); err != nil {
						t.Fatal(err)
					}
					machine.EnableTestContext()
					_, executionError = machine.ExecuteInClass(programs[key], cases[0].ClassName)
				default:
					t.Fatalf("invalid route %q", route)
				}
				var fault *vm.RuntimeError
				if !errors.As(executionError, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
					t.Fatalf("expected observation assertion: %v", executionError)
				}
				observation := strings.TrimPrefix(fault.ExceptionMessage(), "Assertion Failed: ")
				if observation != want {
					t.Fatalf("got %s\nwant %s", observation, want)
				}
			})
		}
	}
}
