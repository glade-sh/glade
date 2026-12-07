package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestG2PUserInsertNative(t *testing.T) {
	const dir = "testdata/conformance/g2p_user_insert"
	const existing = "testdata/conformance/user-insert-email-header-options/r3g5-12"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 6 || !slices.Equal(rows[0], []string{"ledger_row", "route", "api", "native_observation"}) {
		t.Fatal("incomplete User insert native table")
	}
	for i, row := range rows[1:] {
		if row[0] != strconv.Itoa(296+i) {
			t.Fatal("unexpected ledger order")
		}
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			versioned := func(s string) string { return strings.ReplaceAll(s, "Version", strconv.Itoa(major)) }
			source := func(name string) string { return versioned(string(vmCoreNeighborSource(t, dir, name))) }
			for _, file := range []string{"G5UserTestVersion.cls", "G5UserListVersion.cls", "G5UserCombinedVersion.cls", "G5UserAccessOverloadVersion.cls", "G5SavedUserVersion.cls", "G5UserTriggerVersion.trigger"} {
				folder, tag := "classes", "ApexClass"
				if strings.HasSuffix(file, ".trigger") {
					folder, tag = "triggers", "ApexTrigger"
				}
				path := filepath.Join(root, "force-app/main/default", folder, versioned(file))
				writeFile(t, path, source(file))
				writeFile(t, path+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", tag, api, tag))
			}
			for _, file := range []string{"G5UserOptionsProbe.cls", "G5UserAccessProbe.cls"} {
				writeVMCoreNeighborClass(t, root, existing, file, api)
			}
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("NATIVE combined options and mode compile %s/org.tsv:6 saved class %s; diagnostics %v %v", dir, api, index.Diagnostics, analysis.Diagnostics)
			}

			// The historical oracle groups contiguous APIs with the same outcome.
			native := func(line int, variant string) string {
				t.Helper()
				row := rows[line-1]
				prefix := variant + " " + row[2] + " "
				for _, field := range strings.Split(row[3], " | ") {
					if value, found := strings.CutPrefix(field, prefix); found {
						t.Logf("NATIVE %s %s/org.tsv:%d %s %s", variant, dir, line, row[1], api)
						return value
					}
				}
				t.Fatalf("missing %s in native row %d", variant, line)
				return ""
			}
			if got := native(6, "combined options and mode overload"); got != "compiles" {
				t.Fatal("unexpected native compilation outcome", got)
			}

			run := Run(index, Options{Parallelism: 1, NoDiskCache: true})
			cases := make(map[string]testreport.Case)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					cases[c.ClassName+"."+c.MethodName] = c
				}
			}
			checkTest := func(class, method, prefix, expected string) {
				t.Helper()
				key := versioned(class) + "." + method
				c, ok := cases[key]
				if !ok || c.Status != "fail" || c.Problem == nil || c.Problem.Type != "System.AssertException" {
					t.Fatalf("%s: expected observation assertion, got %+v", key, c.Problem)
				}
				got := c.Problem.ResultMessage()
				if got != "Assertion Failed: "+prefix+expected {
					t.Errorf("%s: native %s, Glade %s", key, expected, got)
				}
			}
			if major != 50 && major != 58 && major != 62 && major != 68 {
				t.Logf("NATIVE one successful SaveResult %s/org.tsv:2 istest %s", dir, api)
				if rows[1][3] != "One-element List<User> insert returned a successful SaveResult" {
					t.Fatal("unexpected saved single-row native observation")
				}
				checkTest("G5UserTestVersion", "singleList", "G5|", "ok")
			}
			checkTest("G5UserListVersion", "threeValid", "G5USER|", native(5, "three valid"))
			checkTest("G5UserListVersion", "mixedValidity", "G5USER|", native(5, "mixed validity"))
			checkTest("G5UserOptionsProbe", "partial", "G5USER|", native(6, "partial"))
			// The summary names the exception without its System namespace.
			checkTest("G5UserOptionsProbe", "atomic", "G5USER|", "System."+native(6, "atomic"))
			checkTest("G5UserOptionsProbe", "thirdFlagFalse", "G5USER|", native(6, "third flag false"))
			checkTest("G5UserAccessProbe", "systemMode", "G5USER|", native(6, "per-record SYSTEM_MODE"))
			checkTest("G5UserAccessProbe", "userMode", "G5USER|", native(6, "per-record USER_MODE"))
			checkTest("G5UserCombinedVersion", "systemMode", "G5USER|", native(6, "options plus SYSTEM_MODE"))
			checkTest("G5UserCombinedVersion", "userMode", "G5USER|", native(6, "options plus USER_MODE"))

			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			triggers, errs := compileProjectTriggers(index)
			if len(errs) > 0 || len(triggers) != 1 {
				t.Fatalf("compile User insertion trigger: %v", errs)
			}
			if err := runner.base.RegisterTrigger(triggers[0]); err != nil {
				t.Fatal(err)
			}
			machine := runner.newMachine()
			machine.SetToolingExecuteAnonymous(true)
			execute := func(file string) vm.Result {
				t.Helper()
				body := source(file)
				if a := sema.AnalyzeAnonymous(index, body, api); a.HasErrors() {
					t.Fatal(a.Diagnostics)
				}
				p, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(p)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			checkDebug := func(file, want string) {
				t.Helper()
				result := execute(file)
				if !slices.Equal(result.Debug, []string{"G5USER|" + want}) {
					t.Fatalf("%s: expected %q, got %q", file, want, result.Debug)
				}
			}
			checkDebug("user.apex", native(3, "one User"))
			checkDebug("invoke.apex", native(4, "ordinary method")+","+native(4, "trigger"))
			result := execute("enqueue.apex")
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			checkDebug("verify.apex", native(4, "queueable"))
		})
	}
}
