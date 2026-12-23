package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE a query the source API rejects is reported once, at its opening
// bracket, before or after the query's other errors as captured
// internal/apextest/testdata/conformance/soql_version_error_position/org.tsv istest and anonymous 50.0-68.0
func TestSOQLVersionErrorPositionNativeConformance(t *testing.T) {
	testSOQLErrorPositions(t, "testdata/conformance/soql_version_error_position", "N1Fc", 31*19)
}

// NATIVE an access mode belongs to the top-level query, and FORMULA is reported
// before every error except the outer query's unknown object
// internal/apextest/testdata/conformance/soql_nested_access_mode/org.tsv istest and anonymous 50.0-68.0
func TestSOQLNestedAccessModeNativeConformance(t *testing.T) {
	testSOQLErrorPositions(t, "testdata/conformance/soql_nested_access_mode", "N1Sn", 15*2*5)
}

func testSOQLErrorPositions(t *testing.T, fixture, prefix string, cells int) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	type key struct{ name, route, api string }
	type problem struct {
		Line, Column int
		Message      string
	}
	want := map[key][]problem{}
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 6 {
			t.Fatalf("bad native row %q", line)
		}
		k := key{row[0], row[1], row[2]}
		at, lineErr := strconv.Atoi(row[3])
		column, columnErr := strconv.Atoi(row[4])
		var message string
		if err := json.Unmarshal([]byte(row[5]), &message); err != nil || lineErr != nil || columnErr != nil {
			t.Fatalf("bad native row %v", row)
		}
		want[k] = append(want[k], problem{at, column, strings.TrimSpace(message)})
	}
	if len(want) != cells {
		t.Fatalf("native cells = %d, want %d", len(want), cells)
	}
	for k, native := range want {
		t.Run(k.name+"/"+k.route+"/"+k.api, func(t *testing.T) {
			file := prefix + k.name + ".cls"
			if k.route == "anonymous" {
				file = "a" + k.name + ".apex"
			}
			source, err := os.ReadFile(filepath.Join(fixture, file))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+k.api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			// Declared metadata makes a missing object or field known to be absent.
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Declared__c/Declared__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Declared</label><pluralLabel>Declared</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			if k.route == "istest" {
				path := filepath.Join(root, "force-app/main/default/classes", file)
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+k.api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			index := loadTestIndex(t, root)
			result := sema.Analyze(index)
			if k.route == "anonymous" {
				result = sema.AnalyzeAnonymous(index, string(source), k.api)
			}
			var got []problem
			for _, item := range result.Diagnostics {
				if item.Severity != diagnostic.Error {
					continue
				}
				found := problem{Message: strings.TrimSpace(item.Message)}
				if item.NativeMessage != "" {
					found.Message = strings.TrimSpace(item.NativeMessage)
				}
				if item.NativePosition != nil {
					found.Line, found.Column = item.NativePosition.Line, item.NativePosition.Column
				} else if item.Range != nil {
					found.Line, found.Column = item.Range.Start.Line, item.Range.Start.Column
				}
				got = append(got, found)
			}
			if native[0].Message == "" {
				native = nil
			}
			// Execute anonymous returns the first problem only.
			if k.route == "anonymous" && len(got) > 1 {
				got = got[:1]
			}
			if k.name == "Type" && k.api != "68.0" {
				// Glade also reports the assignment, which native skips once
				// the query itself is rejected.
				got = slices.DeleteFunc(got, func(item problem) bool { return strings.HasPrefix(item.Message, "Illegal assignment") })
			}
			versionError := func(item problem) bool {
				return strings.HasPrefix(item.Message, "FORMULA()") || strings.HasPrefix(item.Message, "WITH ") ||
					item.Message == "unexpected token: ')'"
			}
			if len(native) == 1 && !versionError(native[0]) && !strings.HasPrefix(native[0].Message, "Invalid type") {
				// Unknown fields and assignments have captures of their own. Here
				// they must be reported, in place of the version error.
				if len(got) == 0 || slices.ContainsFunc(got, versionError) {
					t.Fatalf("native = %+v\n glade = %+v", native, got)
				}
				return
			}
			byLine := func(a, b problem) int { return a.Line - b.Line }
			slices.SortStableFunc(got, byLine)
			if !reflect.DeepEqual(got, native) {
				t.Fatalf("native = %+v\n glade = %+v", native, got)
			}
		})
	}
}

// NATIVE internal/apextest/testdata/conformance/soql_nested_access_mode/dynamic.tsv anonymous 50.0-68.0
func TestSOQLNestedAccessModeDynamicNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_nested_access_mode"
	rows := tier2NativeRows(t, filepath.Join(fixture, "dynamic.tsv"))
	if len(rows) != 15*5 {
		t.Fatalf("native rows = %d", len(rows))
	}
	for _, row := range rows {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			index := loadTestIndex(t, emptyProjectAtAPI(t, row[1]))
			org := orgFromIndex(index)
			org.APIVersion = row[1]
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			program, err := vm.CompileAnonymousWithOptions(readTestFile(t, filepath.Join(fixture, "d"+row[0]+".apex")), vm.CompileOptions{APIVersion: row[1]})
			if err != nil {
				t.Fatal(err)
			}
			result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.TrimPrefix(strings.Join(result.Debug, "\n"), "OBS|"); got != row[2] {
				t.Fatalf("native = %s\n glade = %s", row[2], got)
			}
		})
	}
}

func emptyProjectAtAPI(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
	return root
}
