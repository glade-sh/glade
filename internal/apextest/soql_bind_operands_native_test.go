package apextest

import (
	"cmp"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE internal/apextest/testdata/conformance/soql_bind_operands/org.tsv anonymous and saved 50.0, 62.0, 67.0, 68.0
func TestSOQLBindOperandsNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/soql_bind_operands"
	text := func(encoded string) (out string) {
		if encoded == "" {
			return ""
		}
		if err := json.Unmarshal([]byte(encoded), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	lines := func(name string) []string {
		return strings.Split(strings.TrimSpace(readTestFile(t, filepath.Join(fixture, name))), "\n")[1:]
	}
	type nativeCase struct{ source, run string }
	cases := map[string]nativeCase{}
	for _, line := range lines("cases.tsv") {
		row := strings.Split(line+"\t", "\t")
		cases[row[0]] = nativeCase{text(row[2]), text(row[3])}
	}
	className := regexp.MustCompile(`class (\w+)`)
	rows := lines("org.tsv")
	want := 0
	for _, c := range cases {
		want += 3 // A compile-only case has rows at 50.0, 62.0 and 68.0.
		if c.run != "" || !strings.HasPrefix(c.source, "public class") {
			want++
		}
	}
	if len(rows) != want {
		t.Fatalf("%d rows for %d cases, want %d", len(rows), len(cases), want)
	}
	for _, line := range rows {
		row := strings.Split(line, "\t")
		name, api, route, native := row[0], row[1], row[2], row[4]
		c, ok := cases[name]
		if !ok {
			t.Fatalf("no case %s", name)
		}
		runConformanceSubtestParallel(t, name+"/"+api, func(t *testing.T) {
			root := emptyProjectAtAPI(t, api)
			code, got := c.source, ""
			if route == "saved" {
				class := className.FindStringSubmatch(c.source)[1]
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, c.source)
				writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
				code = c.run
				native = strings.TrimPrefix(native, class+": ")
			}
			index := loadTestIndex(t, root)
			for _, item := range sema.Analyze(index).Diagnostics {
				if item.Severity == diagnostic.Error && got == "" {
					got = cmp.Or(item.NativeMessage, item.Message)
				}
			}
			if got == "" && native == "class deployed" {
				got = native
			}
			if got == "" {
				got = bindAnonymousOutcome(t, index, code, api)
			}
			if !strings.Contains(got, strings.TrimPrefix(strings.TrimPrefix(native, "System.AssertException: "), "System.")) {
				t.Fatalf("native = %s\n glade = %s", native, got)
			}
		})
	}
}

// bindAnonymousOutcome runs anonymous Apex that may declare classes and gives
// its first compile error or its exception.
func bindAnonymousOutcome(t *testing.T, index typesys.Index, code, api string) string {
	t.Helper()
	prepared, err := PrepareAnonymousSource(code, index, api)
	defer prepared.Close()
	if err != nil {
		return err.Error()
	}
	for _, item := range sema.AnalyzeAnonymous(prepared.Index, prepared.Body, api).Diagnostics {
		if item.Severity == diagnostic.Error {
			return cmp.Or(item.NativeMessage, item.Message)
		}
	}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return err.Error()
	}
	org := orgFromIndex(index)
	org.APIVersion = api
	runtime := CompileProjectRuntimeForRequest(index)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
	if _, err = runner.execute(program, func(machine *vm.VM) {
		if err := prepared.RegisterRuntime(machine); err != nil {
			t.Fatal(err)
		}
	}); err != nil {
		return err.Error()
	}
	return "no exception"
}

// runBindClasses runs the test classes of a project and requires each to pass.
func runBindClasses(t *testing.T, api string, files map[string]string) {
	t.Helper()
	root := emptyProjectAtAPI(t, api)
	for name, source := range files {
		folder, kind := "classes", "ApexClass"
		if strings.HasSuffix(name, ".trigger") {
			folder, kind = "triggers", "ApexTrigger"
		}
		path := filepath.Join(root, "force-app/main/default", folder, name)
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
	}
	index := loadTestIndex(t, root)
	for _, item := range sema.Analyze(index).Diagnostics {
		if item.Severity == diagnostic.Error {
			t.Fatalf("%s: %s", item.File, item.Message)
		}
	}
	report := Run(index, Options{Parallelism: 1, NoDiskCache: true})
	passed := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				t.Errorf("%s.%s: %s", c.ClassName, c.Name, c.Problem.ResultMessage())
			}
			passed++
		}
	}
	if passed == 0 {
		t.Fatalf("no test ran: %+v", report.Summary())
	}
}
