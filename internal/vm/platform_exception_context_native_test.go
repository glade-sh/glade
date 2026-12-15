package vm

import (
	"encoding/csv"
	"errors"
	"os"
	"strings"
	"testing"
)

// Native controls: system_exception_hierarchy/native/winter27_context/org.tsv.
func TestPlatformExceptionConstructionContextNative(t *testing.T) {
	cases := []struct {
		name, expression string
		restricted       bool
	}{
		{"AuraHandledException", "new System.AuraHandledException('probe')", true},
		{"InvalidParameterValueException", "new System.InvalidParameterValueException('value','probe')", true},
		{"NoAccessException", "new System.NoAccessException()", true},
		{"NoDataFoundException", "new System.NoDataFoundException()", true},
		{"TouchHandledException", "new System.TouchHandledException('probe')", true},
		{"TypeException", "new System.TypeException()", false},
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, route := range []string{"anonymous", "isTest"} {
			for _, tc := range cases {
				t.Run(api+"/"+route+"/"+tc.name, func(t *testing.T) {
					machine := New(nil)
					if route == "isTest" {
						machine.EnableTestContext()
					}
					program, err := CompileAnonymousWithOptions("try { System.Exception e="+tc.expression+"; } catch(Exception e) { System.assert(false,'caught'); }", CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					_, err = machine.Execute(program)
					if tc.restricted && route == "anonymous" {
						var fault *RuntimeError
						if !errors.As(err, &fault) || fault.Type != "System.LimitException" || !strings.Contains(fault.Message, "Can only throw this exception type from VisualForce or Aura context") {
							t.Fatalf("native uncaught limit exception; local %v", err)
						}
					} else if err != nil {
						t.Fatalf("native constructor succeeded; local %v", err)
					}
				})
			}
		}
	}
	t.Run("savedRoutes", func(t *testing.T) {
		file, err := os.Open("../apextest/testdata/conformance/system_exception_hierarchy/native/winter27_context/org.tsv")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		if err != nil || len(rows) != 1+19*2*len(cases) || strings.Join(rows[0], ",") != "api,route,type,exceptionMessage" {
			t.Fatalf("invalid native context matrix: %v", err)
		}
		expressions := make(map[string]string, len(cases))
		for _, tc := range cases {
			expressions[tc.name] = tc.expression
		}
		seen := make(map[string]bool, len(rows)-1)
		for _, row := range rows[1:] {
			api, route, name, want := row[0], row[1], row[2], row[3]
			key := api + "/" + route + "/" + name
			expression := expressions[name]
			if expression == "" || (route != "named" && route != "isTest") || seen[key] {
				t.Fatalf("invalid native context case %s", key)
			}
			seen[key] = true
			t.Run(key, func(t *testing.T) {
				machine := New(nil)
				if route == "isTest" {
					machine.EnableTestContext()
				}
				source := "System.Exception value=" + expression + "; System.assert(false,'OBS|constructed');"
				program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = machine.ExecuteInClass(program, "ExceptionContextProbe")
				var fault *RuntimeError
				if !errors.As(err, &fault) || fault.Type+": "+fault.ExceptionMessage() != want {
					t.Fatalf("native=%s; Glade=%v", want, err)
				}
			})
		}
	})
}
