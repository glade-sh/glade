package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

const orgLimitsVisibility = "OrgLimits.getMap().containsKey('DailyFunctionsApiCallLimit')"

func TestOrgLimitsDeferredFutureNativeConformance(t *testing.T) {
	checkOrgLimitsFutureRows(t, "deferred-future", nil)
}

func readOrgLimitsFutureRows(t *testing.T, dir string) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) < 2 {
		t.Fatal("missing future observations")
	}
	observations := make([][]string, 0, len(rows)-1)
	for _, line := range rows[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 9 {
			t.Fatal(line)
		}
		observations = append(observations, row)
	}
	return observations
}

func checkOrgLimitsFutureRows(t *testing.T, fixture string, deferredOutcomes map[string]string) {
	t.Helper()
	dir := filepath.Join("testdata/conformance/orglimits-versioned-keys", fixture)
	for _, row := range readOrgLimitsFutureRows(t, dir) {
		t.Run(row[0], func(t *testing.T) {
			api, route, want := row[1], row[2], row[5]
			shape := strings.Split(row[0], "_")[1]
			body, err := os.ReadFile(filepath.Join(dir, shape+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			class := func(name, version, source string) {
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
			}
			futureAPI, futureBody := api, string(body)
			switch route {
			case "mixedfuture":
				futureAPI, futureBody = "67.0", "FutureLimitHelper.capture(key);"
				class("FutureLimitHelper", api, "public class FutureLimitHelper { public static void capture(String key) { "+string(body)+" } }")
			case "mixedtrigger":
				futureAPI, futureBody = "67.0", "insert new Account(Name=key);"
				path := filepath.Join(root, "force-app/main/default/triggers", "FutureLimitTrigger.trigger")
				writeFile(t, path, "trigger FutureLimitTrigger on Account (before insert) { for (Account item : Trigger.new) { item.Description=String.valueOf("+orgLimitsVisibility+"); } }")
				writeFile(t, path+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion></ApexTrigger>")
			}
			class("FutureLimitWorker", futureAPI, "public class FutureLimitWorker { @future public static void capture(String key) { "+futureBody+" } }")
			const submit = "FutureLimitWorker.capture('Future limit observation');"
			const query = "SELECT Description FROM Account WHERE Name='Future limit observation'"
			observe := "Boolean syncVisible=" + orgLimitsVisibility + "; List<Account> found=[" + query + "]; System.assert(false,'R3G1=sync='+syncVisible+',future='+(found.isEmpty()?'missing':found[0].Description));"
			var assertion string
			if route == "deferred" {
				assertion = observeDeferredOrgLimitsFuture(t, root, submit, observe)
			} else {
				class("FutureLimitTest", "67.0", fmt.Sprintf("@IsTest private class FutureLimitTest { @IsTest static void observe() { Test.startTest(); %s Test.stopTest(); %s } }", submit, observe))
				report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"FutureLimitTest"}, NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("missing test observation: %+v", report)
				}
				assertion = report.Suites[0].Cases[0].Problem.ResultMessage()
			}
			checkOrgLimitsFutureOutcome(t, assertion, want)
			if route == "mixedtest" {
				deferredWant, ok := deferredOutcomes[api]
				if !ok {
					t.Fatalf("missing native deferred control at API %s", api)
				}
				t.Run("same_worker_execute_anonymous", func(t *testing.T) {
					assertion := observeDeferredOrgLimitsFuture(t, root, submit, observe)
					checkOrgLimitsFutureOutcome(t, assertion, deferredWant)
				})
			}
		})
	}
}

func checkOrgLimitsFutureOutcome(t *testing.T, assertion, want string) {
	t.Helper()
	_, got, found := strings.Cut(assertion, "R3G1=")
	if !found || got != want {
		t.Fatalf("native %q; Glade %q", want, assertion)
	}
}

func observeDeferredOrgLimitsFuture(t *testing.T, root, submit, observe string) string {
	t.Helper()
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
	machine.EnableDeferredFutures()
	run := func(source string) (vm.Result, error) {
		t.Helper()
		program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: "67.0"})
		if err != nil {
			t.Fatal(err)
		}
		return machine.Execute(program)
	}
	result, err := run(submit + "Integer immediate = [SELECT COUNT() FROM Account WHERE Name='Future limit observation'];")
	if err != nil {
		t.Fatal(err)
	}
	if result.Vars["immediate"].Int != 0 {
		t.Errorf("native queues the future after anonymous execution; Glade ran it inline")
	}
	if ran, err := machine.DrainDeferredFutures(&vm.Result{}); !ran || err != nil {
		t.Fatalf("deferred future drain: ran=%v, err=%v", ran, err)
	}
	_, err = run(observe)
	return anonymousAssertionMessage(t, err)
}
func TestOrgLimitsFutureNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/orglimits-versioned-keys/G3-17"
	const testClass = "G3AlderLimitsTest"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), neighborProbeNativeHeader)
	if len(rows) != 9 {
		t.Fatalf("expected 9 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		api, want := row[1], "G3OUT="+row[5]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			for _, class := range []string{"G3AlderLimits", testClass} {
				file := class + ".cls"
				source, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app/main/default/classes", file)
				writeFile(t, path, string(source))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			got := runIsTestRouteProbe(t, loadTestIndex(t, root), testClass, "capture")
			if !strings.HasSuffix(got, "Assertion Failed: "+want) {
				t.Fatalf("native=%q; Glade=%q", want, got)
			}
		})
	}
}
