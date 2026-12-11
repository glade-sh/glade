package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Native source, request and first-describe controls are in
// ../dml/testdata/locale_sid_key/cross-version/org.tsv.
func TestNativeLocaleDescribeMixedRoutes(t *testing.T) {
	fixture := filepath.Join("..", "dml", "testdata", "locale_sid_key", "cross-version")
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 39 || !reflect.DeepEqual(rows[0], []string{"route", "transport_api", "first_source_api", "second_source_api", "observation"}) {
		t.Fatalf("unexpected cross-version fixture shape: %d rows", len(rows))
	}
	intermediate := map[string]bool{}
	early := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) != 5 {
			t.Fatalf("bad cross-version row: %q", row)
		}
		version, _ := strconv.Atoi(strings.TrimSuffix(row[2], ".0"))
		if version >= 50 && version < 62 {
			if row[0] != "anonymous" || row[1] != row[2] || row[3] != "" || early[row[2]] {
				t.Fatalf("invalid early API control: %q", row)
			}
			early[row[2]] = true
			t.Run("anonymous/rest="+row[1]+"/"+row[2], func(t *testing.T) {
				const source = `List<Schema.PicklistEntry> entries = User.LocaleSidKey.getDescribe().getPicklistValues();
Set<String> values = new Set<String>();
for (Schema.PicklistEntry entry : entries) values.add(entry.getValue());
System.debug(JSON.serialize(new Map<String,Object>{'count'=>entries.size(),
    'en_BR'=>values.contains('en_BR'), 'en_MX'=>values.contains('en_MX'), 'en_SA'=>values.contains('en_SA')}));`
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row[1]})
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				org := storage.NewOrgState()
				org.APIVersion = row[1]
				machine.SetOrg(&org)
				result, err := machine.Execute(program)
				if err != nil || len(result.Debug) != 1 {
					t.Fatalf("expected one describe observation, got %v: %v", result.Debug, err)
				}
				var got, want map[string]any
				if err := json.Unmarshal([]byte(result.Debug[0]), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("native %v, Glade %v", want, got)
				}
			})
		}
		if row[2] == "63.0" || row[2] == "64.0" || row[2] == "65.0" || row[2] == "66.0" {
			var got map[string]any
			if err := json.Unmarshal([]byte(row[4]), &got); err != nil {
				t.Fatal(err)
			}
			if row[0] != "anonymous" || row[1] != row[2] || row[3] != "" || got["count"] != float64(279) || got["en_BR"] != false || got["en_MX"] != false || got["en_SA"] != false || intermediate[row[2]] {
				t.Fatalf("invalid intermediate control: %q", row)
			}
			intermediate[row[2]] = true
		}
	}
	if len(early) != 12 {
		t.Fatalf("missing early API controls: %v", early)
	}
	if len(intermediate) != 4 {
		t.Fatalf("missing intermediate controls: %v", intermediate)
	}
	index := loadTestIndex(t, filepath.Join(fixture, "project"))
	tests := Discover(index, Options{SelectedClasses: []string{"LocaleSingleTest", "LocaleWarmTest"}})
	methods, methodErrs := compileTestMethodsForIndex(&index, tests)
	programs, programErrs := compileTestInvokePrograms(tests)
	byName := map[string]TestCase{}
	for _, c := range tests {
		byName[c.ClassName+"."+c.MethodName] = c
	}
	for _, row := range rows[1:] {
		route, transport, first, second := row[0], row[1], row[2], row[3]
		if first != "62.0" && first != "67.0" && first != "68.0" {
			continue
		}
		name := strings.TrimSuffix(first, ".0")
		if second != "" {
			name += "-" + strings.TrimSuffix(second, ".0")
		}
		t.Run(route+"/rest="+transport+"/"+name, func(t *testing.T) {
			org := orgFromIndex(index)
			org.APIVersion = transport
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			var runErr error
			marker := "LOCALE_SINGLE|"
			if second != "" {
				marker = "LOCALE_WARM|"
			}
			if route == "anonymous" {
				fileName := "source" + strings.TrimSuffix(first, ".0") + ".apex"
				if second != "" {
					fileName = "warm-" + strings.TrimSuffix(first, ".0") + "-" + strings.TrimSuffix(second, ".0") + ".apex"
				}
				source, err := os.ReadFile(filepath.Join(fixture, "project", fileName))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: transport})
				if err != nil {
					t.Fatal(err)
				}
				_, runErr = machine.Execute(program)
			} else {
				keyName := "LocaleSingleTest.source" + strings.TrimSuffix(first, ".0")
				if second != "" {
					keyName = "LocaleWarmTest.first" + strings.TrimSuffix(first, ".0")
				}
				c, ok := byName[keyName]
				if !ok {
					t.Fatalf("missing method %s", keyName)
				}
				key := testCaseKey(c)
				if methodErrs[key] != nil || programErrs[key] != nil {
					t.Fatalf("compile: %v %v", methodErrs[key], programErrs[key])
				}
				machine.EnableTestContext()
				if err := machine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				_, runErr = machine.ExecuteTestInClass(programs[key], c.ClassName)
			}
			var runtimeErr *vm.RuntimeError
			if !errors.As(runErr, &runtimeErr) || !strings.HasSuffix(runtimeErr.Type, "AssertException") {
				t.Fatalf("native observation missing: %v", runErr)
			}
			_, payload, ok := strings.Cut(runtimeErr.ExceptionMessage(), marker)
			if !ok {
				t.Fatalf("missing %s: %s", marker, runtimeErr.ExceptionMessage())
			}
			var got, want any
			if err := json.Unmarshal([]byte(payload), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(row[4]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native %s, Glade %s", row[4], fmt.Sprint(got))
			}
		})
	}
}

// Native counts from separate Execute Anonymous requests and from the saved
// Queueable and finalizer, both live and at Test.stopTest.
func TestNativeLocaleDescribeTransactionBoundaries(t *testing.T) {
	fixture := filepath.Join("..", "dml", "testdata", "locale_sid_key", "cross-version")
	capture, err := os.ReadFile(filepath.Join(fixture, "transaction-boundaries", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	reader := csv.NewReader(strings.NewReader(string(capture)))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("expected three boundary observations, got %d", len(rows)-1)
	}
	index := loadTestIndex(t, filepath.Join(fixture, "project"))
	tests := Discover(index, Options{SelectedClasses: []string{"Fold9LocaleBoundaryTest"}})
	if len(tests) != 1 {
		t.Fatalf("expected one boundary Apex test, got %d", len(tests))
	}
	methods, methodErrs := compileTestMethodsForIndex(&index, tests)
	programs, programErrs := compileTestInvokePrograms(tests)
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			machine := runner.newMachine()
			run := func(api, source string) vm.Result {
				t.Helper()
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				return result
			}
			switch row[0] {
			case "anonymous-separate":
				const describe = "User.LocaleSidKey.getDescribe().getPicklistValues().size()"
				run(row[1], fmt.Sprintf("System.assertEquals(%s, %s);", row[3], describe))
				run(row[2], fmt.Sprintf("System.assertEquals(%s, %s);", row[4], describe))
			case "anonymous-finalizer":
				result := run(row[2], "System.enqueueJob(new Fold9LocaleQueue());")
				if err := machine.DrainCommittedAsync(&result, func() error { return nil }); err != nil {
					t.Fatal(err)
				}
				run(row[2], fmt.Sprintf(`
					System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='fold9-locale-parent-%s']);
					System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='fold9-locale-finalizer-%s']);
				`, row[3], row[4]))
			case "istest-finalizer":
				c := tests[0]
				key := testCaseKey(c)
				if methodErrs[key] != nil || programErrs[key] != nil {
					t.Fatalf("compile: %v %v", methodErrs[key], programErrs[key])
				}
				machine.EnableTestContext()
				if err := machine.RegisterMethod(methods[key]); err != nil {
					t.Fatal(err)
				}
				_, err := machine.ExecuteTestInClass(programs[key], c.ClassName)
				var runtimeErr *vm.RuntimeError
				want := fmt.Sprintf("FOLD9TEST|fold9-locale-finalizer-%s,fold9-locale-parent-%s", row[4], row[3])
				if !errors.As(err, &runtimeErr) || !strings.HasSuffix(runtimeErr.Type, "AssertException") ||
					!strings.HasSuffix(runtimeErr.ExceptionMessage(), want) {
					t.Fatalf("expected native observation %s, got %v", want, err)
				}
			default:
				t.Fatalf("unknown locale boundary route %q", row[0])
			}
		})
	}
}
