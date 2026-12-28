package apextest

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var unknownName = regexp.MustCompile(`(Nope[0-9]*__[cr])'`)

// NATIVE an access mode is checked after the selected names and before the filters
// internal/apextest/testdata/conformance/soql_access_mode_order/org.tsv anonymous 50.0, 66.0-68.0
func TestSOQLAccessModeOrderNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_access_mode_order"
	text := func(value string) (out string) {
		if err := json.Unmarshal([]byte(value), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	rows := func(name string) (out [][]string) {
		for _, line := range strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(fixture, name))), "\n")[1:] {
			out = append(out, strings.Split(line, "\t"))
		}
		return out
	}
	source := map[string]string{}
	for _, row := range rows("cases.tsv") {
		source[row[0]] = text(row[1])
	}
	native := rows("org.tsv")
	if len(native) != len(source)*4 {
		t.Fatalf("native rows = %d for %d cases", len(native), len(source))
	}
	indexes := map[string]typesys.Index{}
	for _, row := range native {
		if _, loaded := indexes[row[1]]; !loaded {
			root := emptyProjectAtAPI(t, row[1])
			// Declared metadata makes a missing object or field known to be absent.
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Declared__c/Declared__c.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Declared</label><pluralLabel>Declared</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><deploymentStatus>Deployed</deploymentStatus><sharingModel>ReadWrite</sharingModel></CustomObject>`)
			indexes[row[1]] = loadTestIndex(t, root)
		}
		index := indexes[row[1]]
		runConformanceSubtestParallel(t, row[0]+"/"+row[1], func(t *testing.T) {
			native, code := text(row[2]), source[row[0]]
			if code == "" {
				t.Fatal("no source")
			}
			got := accessModeOutcome(t, index, code, row[1])
			// The position and wording of a schema error have fixtures of their
			// own. Here it must be reported in place of the mode error.
			schemaError := slices.ContainsFunc([]string{"No such column ", "Didn't understand relationship ", "sObject type "}, func(text string) bool { return strings.Contains(native, text) })
			if schemaError && (row[0][0] == 'a' || strings.HasPrefix(row[0], "bTwo")) {
				if got == "ok" || strings.HasPrefix(got, "WITH ") {
					t.Fatalf("native = %s\n glade = %s", native, got)
				}
				// The error must name the same unknown object, field or relationship.
				if name := unknownName.FindStringSubmatch(native); name != nil && !strings.Contains(got, name[1]) {
					t.Fatalf("native = %s\n glade = %s", native, got)
				}
				return
			}
			if row[0] == "aGroup" || row[0] == "aOffset" {
				// Glade reports these two when the query runs. The prefix of
				// an uncaught error is not part of the reading order.
				bare := strings.NewReplacer("System.UnexpectedException: ", "", "System.QueryException: ", "", "QueryException: ", "")
				native, got = bare.Replace(native), bare.Replace(got)
			}
			// The capture cut the end of the unknown-method text.
			if got != native && !(row[0] == "bMethod" && strings.HasPrefix(got, native)) {
				t.Fatalf("native = %s\n glade = %s", native, got)
			}
		})
	}
}

func accessModeOutcome(t *testing.T, index typesys.Index, code, api string, permissionSets ...string) string {
	t.Helper()
	for _, item := range sema.AnalyzeAnonymous(index, code, api).Diagnostics {
		if item.Severity != diagnostic.Error {
			continue
		}
		if item.NativeMessage != "" {
			return item.NativeMessage
		}
		return item.Message
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	if len(permissionSets) != 0 {
		assignCapturedPermissionSets(t, &org, permissionSets...)
	}
	runtime := CompileProjectRuntimeForRequest(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	program, err := vm.CompileAnonymousWithOptions(code, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return err.Error()
	}
	result, err := runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
	if err != nil {
		return err.Error()
	}
	return strings.TrimPrefix(strings.Join(result.Debug, "\n"), "OBS|")
}
