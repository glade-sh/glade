package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const getCharsNativeFault = "System.UnexpectedException: Salesforce System Error"

// The scratch-org probes constructed receivers from UTF-16 units to exercise
// getChars independently of Apex literal decoding. The named probes reported
// successful values through an assertion message and faults by exception type.
func TestStringGetCharsNativeConformance(t *testing.T) {
	f, err := os.Open("../../testdata/conformance/string/getchars/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			var named strings.Builder
			named.WriteString("@IsTest private class GetCharsNativeTest {\n")
			anonymousCount := 0
			expected := map[string]string{}
			for _, row := range rows[1:] {
				if row[0] != api {
					continue
				}
				route, name, units, want := row[1], row[2], row[3], row[4]
				body := "String input = String.fromCharArray(new List<Integer>{" + units + "});\n"
				if want == getCharsNativeFault {
					body += "try { input.getChars(); } catch (Exception e) { System.assert(false, 'caught native fault'); } System.assert(false, 'missing native fault');"
				} else {
					body += "System.assertEquals(" + stringFamilyLiteral(want) + ", JSON.serialize(input.getChars()));"
				}
				switch route {
				case "anonymous":
					anonymousCount++
					t.Run(route+"/"+name, func(t *testing.T) {
						program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
						if err != nil {
							t.Fatal(err)
						}
						_, err = vm.New(nil).Execute(program)
						if want == getCharsNativeFault {
							var fault *vm.RuntimeError
							if !errors.As(err, &fault) || fault.Type+": "+fault.Message != want {
								t.Fatalf("got %v, want uncaught %s", err, want)
							}
						} else if err != nil {
							t.Fatal(err)
						}
					})
				case "@IsTest":
					fmt.Fprintf(&named, "@IsTest static void %s() {\n%s\n}\n", name, body)
					expected[name] = want
				default:
					t.Fatalf("unknown native route %q", route)
				}
			}
			if anonymousCount != 12 || len(expected) != 12 {
				t.Fatalf("native rows: anonymous=%d @IsTest=%d, want 12 each", anonymousCount, len(expected))
			}
			named.WriteString("}\n")
			t.Run("@IsTest", func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				path := filepath.Join(root, "force-app/main/default/classes/GetCharsNativeTest.cls")
				writeFile(t, path, named.String())
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{NoDiskCache: true})
				seen := 0
				for _, suite := range run.Suites {
					for _, result := range suite.Cases {
						want, ok := expected[result.MethodName]
						if !ok {
							t.Fatalf("unexpected test method %q", result.MethodName)
						}
						seen++
						t.Run(result.MethodName, func(t *testing.T) {
							if want == getCharsNativeFault {
								if result.Problem == nil || result.Problem.Type+": "+result.Problem.Message != want {
									t.Fatalf("got %+v, want uncaught %s", result.Problem, want)
								}
							} else if result.Status != testreport.StatusPass {
								t.Fatalf("got %+v, want %s", result.Problem, want)
							}
						})
					}
				}
				if seen != len(expected) {
					t.Fatalf("ran %d named tests, want %d", seen, len(expected))
				}
			})
		})
	}
}
