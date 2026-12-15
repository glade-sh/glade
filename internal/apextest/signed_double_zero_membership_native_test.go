package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE testdata/signed_double_zero_membership/org.tsv.
func TestSignedDoubleZeroMembershipNative(t *testing.T) {
	dir := filepath.Join("testdata", "signed_double_zero_membership")
	for _, version := range signedZeroNativeRows(t, dir, nil, nativeAPIs50Through68()...) {
		api := version.api
		suffix := signedZeroSourceSuffix(api, "62.0", "67.0")
		classes := map[string]string{}
		for _, prefix := range []string{"ZeroMembership", "ZeroMembershipTest"} {
			name := prefix + suffix
			b, err := os.ReadFile(filepath.Join(dir, "classes", name+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			classes[name] = string(b)
		}
		index := nativeBoundaryIndex(t, api, classes, nil)
		if index.HasErrors() {
			t.Fatalf("index: %v", index.Diagnostics)
		}
		org := orgFromIndex(index)
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		for _, row := range version.rows {
			t.Run(api+"/"+row[1], func(t *testing.T) {
				machine := runner.newMachine()
				var observation string
				switch row[1] {
				case "anonymous":
					p, err := vm.CompileAnonymousWithOptions("String observed=ZeroMembership"+suffix+".probe();", vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(p); err != nil {
						t.Fatal(err)
					}
					observation = machine.Globals["observed"].Text
				case "istest":
					cases := Discover(index, Options{SelectedClasses: []string{"ZeroMembershipTest" + suffix}, SelectedMethod: "membership"})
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
					_, err := machine.ExecuteInClass(programs[key], cases[0].ClassName)
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
						t.Fatalf("expected assertion: %v", err)
					}
					var found bool
					_, observation, found = strings.Cut(fault.ExceptionMessage(), "Actual: ")
					if !found {
						t.Fatalf("missing observation: %v", err)
					}
				default:
					t.Fatalf("invalid route %q", row[1])
				}
				if observation != row[2] {
					t.Fatalf("got %s\nwant %s", observation, row[2])
				}
			})
		}
	}
}
