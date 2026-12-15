package apextest

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestFeatureManagementEmptyPermissionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/feature_management_empty_permission"
	bodies := readScopeRunnerTSV(t, filepath.Join(fixture, "cases.tsv"), []string{"case", "body"})
	type observation struct {
		kind, message string
	}
	rows := map[string]observation{}
	for _, row := range readScopeRunnerTSV(t, filepath.Join(fixture, "org.tsv"), []string{"api", "route", "case", "outcome", "exception_type", "receipt_sha256"}) {
		key := strings.Join(row[:3], "/")
		if _, exists := rows[key]; exists {
			t.Fatalf("duplicate native observation %s", key)
		}
		switch {
		case row[3] == "pass" && row[4] == "":
			rows[key] = observation{}
		case row[3] == "uncaught|Salesforce System Error" && row[4] == "System.UnexpectedException":
			rows[key] = observation{row[4], strings.TrimPrefix(row[3], "uncaught|")}
		default:
			t.Fatalf("invalid native observation %v", row)
		}
	}
	if len(bodies) != 7 || len(rows) != 266 {
		t.Fatalf("incomplete capture: %d cases, %d observations", len(bodies), len(rows))
	}
	want := func(t *testing.T, api, route, id string) observation {
		t.Helper()
		key := api + "/" + route + "/" + id
		observation, ok := rows[key]
		if !ok {
			t.Fatalf("missing native observation %s", key)
		}
		return observation
	}
	for _, api := range []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"} {
		runConformanceAPIVersion(t, api, func(t *testing.T) {
			class := "EmptyPermissionNative" + strings.TrimSuffix(api, ".0") + "B"
			var source strings.Builder
			fmt.Fprintf(&source, "@IsTest private class %s {\n", class)
			for _, row := range bodies {
				id, body := row[0], row[1]
				fmt.Fprintf(&source, "@IsTest static void %s() { %s }\n", id, body)
				t.Run("anonymous/"+id, func(t *testing.T) {
					expected := want(t, api, "anonymous", id)
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = vm.New(nil).Execute(program)
					if expected.kind == "" {
						if err != nil {
							t.Fatal(err)
						}
						return
					}
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || fault.Type != expected.kind || fault.ExceptionMessage() != expected.message {
						t.Fatalf("expected uncaught %s: %s, got %v", expected.kind, expected.message, err)
					}
				})
			}
			source.WriteString("}\n")

			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, source.String())
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native test sources rejected: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != len(bodies) {
				t.Fatalf("expected %d named cases, got %+v", len(bodies), run.Summary())
			}
			for _, suite := range run.Suites {
				for _, result := range suite.Cases {
					t.Run("isTest/"+result.MethodName, func(t *testing.T) {
						expected := want(t, api, "isTest", result.MethodName)
						if expected.kind == "" {
							if result.Status != testreport.StatusPass {
								t.Fatalf("native case passed, got %+v", result)
							}
							return
						}
						if result.Status != testreport.StatusFail || result.Problem == nil ||
							result.Problem.Type != expected.kind || result.Problem.Message != expected.message {
							t.Fatalf("expected uncaught %s: %s, got %+v", expected.kind, expected.message, result.Problem)
						}
					})
				}
			}
		})
	}
}
