package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE testdata/signed_double_zero/org.tsv.
func TestSignedDoubleZeroNative(t *testing.T) {
	dir := filepath.Join("testdata", "signed_double_zero")
	for _, version := range signedZeroNativeRows(t, dir, nil, nativeAPIs50Through68()...) {
		api := version.api
		suffix := signedZeroSourceSuffix(api, "62.0", "67.0")
		classes := map[string]string{}
		for _, prefix := range []string{"ZeroProbe", "ZeroTest"} {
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
					p, err := vm.CompileAnonymousWithOptions("String observed=ZeroProbe"+suffix+".probe();", vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					if _, err := machine.Execute(p); err != nil {
						t.Fatal(err)
					}
					observation = machine.Globals["observed"].Text
				case "istest":
					cases := Discover(index, Options{SelectedClasses: []string{"ZeroTest" + suffix}, SelectedMethod: "zero"})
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

type signedZeroNativeVersion struct {
	api  string
	rows [][]string
}

// Every recorded API must carry both routes for every case.
func signedZeroNativeRows(t *testing.T, dir string, cases []string, requiredAPIs ...string) []signedZeroNativeVersion {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	header := "api\troute\tobservation"
	apiColumn := 0
	if len(cases) != 0 {
		header = "case\t" + header
		apiColumn = 1
	}
	if lines[0] != header {
		t.Fatal("invalid native table")
	}

	apis := nativeAPIs50Through68()
	rowsByAPI := make(map[string][][]string)
	seen := make(map[string]bool)
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != apiColumn+3 {
			t.Fatalf("invalid native row %q", line)
		}
		api, route := row[apiColumn], row[apiColumn+1]
		if !slices.Contains(apis, api) || (route != "anonymous" && route != "istest") {
			t.Fatalf("invalid native API or route in %q", line)
		}
		if apiColumn != 0 {
			name, suffix, ok := strings.Cut(row[0], "_")
			if !ok || suffix+".0" != api || !slices.Contains(cases, name) {
				t.Fatalf("invalid native case in %q", line)
			}
		}
		key := strings.Join(row[:apiColumn+2], "/")
		if seen[key] {
			t.Fatalf("duplicate native row %s", key)
		}
		seen[key] = true
		rowsByAPI[api] = append(rowsByAPI[api], row)
	}

	for _, api := range requiredAPIs {
		if len(rowsByAPI[api]) == 0 {
			t.Fatalf("missing native API %s", api)
		}
	}
	var versions []signedZeroNativeVersion
	for _, api := range apis {
		rows := rowsByAPI[api]
		if len(rows) == 0 {
			continue
		}
		if want := 2 * max(1, len(cases)); len(rows) != want {
			t.Fatalf("native API %s has %d rows, want %d", api, len(rows), want)
		}
		versions = append(versions, signedZeroNativeVersion{api, rows})
	}
	return versions
}

func signedZeroSourceSuffix(api string, retainedAPIs ...string) string {
	// The capture changes only the class name and compiled API for new versions.
	if !slices.Contains(retainedAPIs, api) {
		api = "62.0"
	}
	return strings.TrimSuffix(api, ".0")
}
