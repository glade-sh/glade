package apextest

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// The SF-4 hidden-record grid: a default-mode update of a record the
// Standard User cannot see. Records created in the test or in @TestSetup report
// INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY; records that already exist in
// the org under SeeAllData=true report INSUFFICIENT_ACCESS_OR_READONLY.
func TestHiddenRecordGridNativeConformance(t *testing.T) {
	releaseRuntimeCachesAfterTest(t)
	dir := "testdata/conformance/hidden_record_grid"
	body, err := os.ReadFile(filepath.Join(dir, "rows.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	byAPI := map[string][][3]string{}
	for i, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		if i == 0 {
			continue
		}
		c := strings.Split(line, "\t")
		byAPI[c[0]] = append(byAPI[c[0]], [3]string{c[1], c[2], c[3]})
	}
	apis := make([]string, 0, len(byAPI))
	for api := range byAPI {
		apis = append(apis, api)
	}
	sort.Strings(apis)
	for _, api := range apis {
		api := api
		t.Run(api, func(t *testing.T) {
			root := gapFamily{dir: dir, adminFrom: []string{"AdminAccess"}}.writeProject(t, api)
			index := loadTestIndex(t, root)
			mask := regexp.MustCompile(`\b[a-zA-Z0-9]{15,18}\b`)
			for _, row := range byAPI[api] {
				class, method, want := row[0], row[1], row[2]
				t.Run(class+"."+method, func(t *testing.T) {
					opts := Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1}
					var got string
					if strings.HasSuffix(class, "C") {
						got = hiddenRecordGridPersisted(t, index, api, opts)
					} else {
						run := Run(index, opts)
						for _, suite := range run.Suites {
							for _, entry := range suite.Cases {
								if entry.Problem == nil {
									got = "pass"
								} else {
									got = entry.Problem.Type + ": " + entry.Problem.Message
								}
							}
						}
					}
					got = strings.TrimPrefix(got, "System.AssertException: Assertion Failed: ")
					if mask.MatchString(want) && got == "" {
						t.Fatal("no result")
					}
					if got != want {
						t.Fatalf("native=%q\nglade =%q", want, got)
					}
				})
			}
		})
	}
}

func hiddenRecordGridPersisted(t *testing.T, index typesys.Index, api string, opts Options) string {
	t.Helper()
	org, err := orgFromIndexWithError(index)
	if err != nil {
		t.Fatal(err)
	}
	initializeTestOrg(&org)
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	machine := runner.newMachine()
	machine.EnableTestContext()
	seed, err := vm.CompileAnonymousWithOptions(`
User actor = HidUser.get();
insert as system new List<HidRec__c>{
    new HidRec__c(Name='PreHiddenA', OwnerId=UserInfo.getUserId()),
    new HidRec__c(Name='PreHiddenB', OwnerId=UserInfo.getUserId()),
    new HidRec__c(Name='PreVisibleA', OwnerId=actor.Id)
};`, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(seed); err != nil {
		t.Fatalf("seed persisted controls: %v", err)
	}
	cases := Discover(index, opts)
	if len(cases) != 1 || !cases[0].SeeAllData {
		t.Fatal("missing SeeAllData test")
	}
	methods, methodErrs := compileTestMethodsForIndex(&index, cases)
	programs, programErrs := compileTestInvokePrograms(cases)
	key := testCaseKey(cases[0])
	if methodErrs[key] != nil || programErrs[key] != nil {
		t.Fatalf("compile test: %v %v", methodErrs[key], programErrs[key])
	}
	if err := machine.RegisterMethod(methods[key]); err != nil {
		t.Fatal(err)
	}
	machine.EnableTestContext()
	machine.SetTestPrivateRecordBaseline(machine.Org)
	machine.SetTestSeeAllData(true)
	machine.ResetLimits()
	_, err = machine.ExecuteTestInClass(programs[key], cases[0].ClassName)
	var runtimeErr *vm.RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("missing persisted observation: %v", err)
	}
	return userModeInaccessibleExceptionType(runtimeErr.Type) + ": " + runtimeErr.ExceptionMessage()
}
