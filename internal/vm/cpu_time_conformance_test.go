package vm_test

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestCPUTimeNativeConformance(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	// The probes run 100,000-iteration loops in strict limit mode once per
	// captured API. Sample the full-walk heap check, as the apextest binary
	// does, so the 21 captures stay inside the package timeout.
	t.Cleanup(vm.SampleHeapVerificationForTest())
	root := filepath.Join("testdata", "conformance", "cpu_time")
	type capture struct {
		api       string
		versioned bool
	}
	captures := []capture{{"62.0", false}, {"67.0", false}}
	for version := 50; version <= 68; version++ {
		captures = append(captures, capture{fmt.Sprintf("%d.0", version), true})
	}
	for _, c := range captures {
		api := c.api
		dir := filepath.Join(root, "native", "api"+api[:2])
		name := api
		if c.versioned {
			dir = filepath.Join(root, "native", "versioned", "api"+api[:2])
			name = "versioned/" + api
		}
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			projectRoot := filepath.Join(root, "project")
			if c.versioned {
				projectRoot = cpuVersionedProject(t, root, api, dir, data)
			}
			p, err := project.Load(projectRoot)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			runtime, err := apextest.CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			r := csv.NewReader(strings.NewReader(string(data)))
			r.Comma = '\t'
			rows, err := r.ReadAll()
			if err != nil || len(rows) != 7 {
				t.Fatalf("native rows: %v, %v", rows, err)
			}
			if c.versioned {
				if strings.Join(rows[0], "\t") != "api\tid\troute\tresult\tvalue1\tvalue2\tvalue3" {
					t.Fatal("invalid versioned CPU header")
				}
				for i, row := range rows[1:] {
					if len(row) != 7 || row[0] != api {
						t.Fatalf("incorrect CPU row version: %v", row)
					}
					rows[i+1] = row[1:]
				}
				want := [][3]string{
					{"nonnegative", "anonymous", "PASS"}, {"work", "anonymous", "PASS"}, {"wait", "anonymous", "PASS"},
					{"reset", "IsTest", "PASS"}, {"async", "IsTest/Queueable", "PASS"}, {"exhaustion", "anonymous", "System.LimitException"},
				}
				for i, r := range want {
					if rows[i+1][0] != r[0] || rows[i+1][1] != r[1] || rows[i+1][2] != r[2] {
						t.Fatalf("unexpected CPU result: %v", rows[i+1])
					}
				}
				if rows[1][3] != rows[2][3] || rows[1][4] != rows[2][4] || rows[1][5] != rows[2][5] ||
					rows[3][5] != "200" || strings.Join(rows[4][3:], "/") != "fresh<=after/parent>=after/10000" ||
					strings.Join(rows[5][3:], "/") != "nonnegative/60000/PASS" ||
					rows[6][4] != "uncatchable" || rows[6][5] != rows[1][5] {
					t.Fatalf("incomplete native CPU observations: %v", rows)
				}
			}
			number := func(s string) int {
				n, err := strconv.Atoi(s)
				if err != nil {
					t.Fatal(err)
				}
				return n
			}
			if number(rows[1][3]) < 0 || number(rows[2][4]) <= number(rows[2][3]) || number(rows[2][5]) != 10000 || number(rows[3][3]) < 2000 || number(rows[3][4])*10 >= number(rows[3][3]) || rows[4][2] != "PASS" || rows[5][4] != "60000" || rows[6][2] != "System.LimitException" {
				t.Fatalf("native CPU contract changed: %v", rows)
			}
			t.Run("anonymous", func(t *testing.T) {
				// Use local output to park the VM between samples. Glade
				// does not run the native probe's HTTP transport.
				wait := &cpuConformanceWait{}
				machine := vm.New(wait)
				machine.SetLimitMode(vm.LimitModeStrict)
				source := fmt.Sprintf(`Integer before = Limits.getCpuTime();
Integer sum = 0;
for (Integer i=0;i<2000;i++) { sum += i; }
Integer after = Limits.getCpuTime();
System.assert(after >= before);
System.assertEquals(%d, Limits.getLimitCpuTime());
Integer waitStart = Limits.getCpuTime();
System.debug('wait');
Integer waitedCPU = Limits.getCpuTime() - waitStart;`, number(rows[2][5]))
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				before, after := result.Vars["before"].Int, result.Vars["after"].Int
				if before < 0 || after <= before {
					t.Fatalf("nonnegative/positive-work CPU contract: %dms -> %dms; native rows: %v", before, after, rows[1:3])
				}
				waitedCPU := result.Vars["waitedCPU"].Int
				if wait.elapsed == 0 || waitedCPU < 0 || waitedCPU*10 >= wait.elapsed.Milliseconds() {
					t.Fatalf("wait CPU contract: %dms CPU over %v; native row: %v", waitedCPU, wait.elapsed, rows[3])
				}
			})
			class := "CpuProbe" + api[:2] + "Test"
			t.Run("IsTest", func(t *testing.T) {
				machine := vm.New(nil)
				machine.SetLimitMode(vm.LimitModeStrict)
				if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
					t.Fatal(err)
				}
				org := apextest.OrgFromIndex(index)
				org.APIVersion = api
				machine.SetOrg(&org)
				machine.EnableTestContext()
				if err := apextest.RegisterTestMethodForRequest(machine, index, class, "observe"); err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(class+".observe();", vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.ExecuteTestInClass(program, class); err != nil {
					t.Fatal(err)
				}
			})
			for run := 0; run < 2; run++ {
				t.Run(fmt.Sprintf("project-warm-%d", run), func(t *testing.T) {
					report := apextest.Run(index, apextest.Options{SelectedClasses: []string{class}, SelectedMethod: "observe", Parallelism: 1, LimitMode: vm.LimitModeStrict})
					summary := report.Summary()
					if summary.Total != 1 || summary.Passed != 1 || summary.Failed != 0 || summary.Errors != 0 {
						t.Fatalf("project CPU conformance: %+v, %+v", summary, report)
					}
				})
			}
			t.Run("exhaustion", func(t *testing.T) {
				machine := vm.New(nil)
				machine.SetLimitMode(vm.LimitModeStrict)
				caps, _ := vm.LimitCapsForProfile("strict-sync")
				caps.CPUTimeMS = 2 // Exercise the captured rejection with a short local cap.
				machine.SetLimitCaps(caps)
				if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions("CpuProbe"+api[:2]+".exhaust();", vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := machine.Execute(program)
				var limitErr *vm.RuntimeError
				if !errors.As(err, &limitErr) || limitErr.Type != rows[6][2] || limitErr.Message != rows[6][3] || len(result.Debug) != 0 {
					t.Fatalf("captured exhaustion must escape the Apex catch: %v, debug=%v", err, result.Debug)
				}
				if result.Limits.CPUTimeMS <= caps.CPUTimeMS || len(result.LimitViolations) != 1 || result.LimitViolations[0].Used != result.Limits.CPUTimeMS {
					t.Fatalf("exhaustion units: limits=%+v, violations=%v", result.Limits, result.LimitViolations)
				}
			})
		})
	}
}

type cpuConformanceWait struct {
	elapsed time.Duration
}

func (w *cpuConformanceWait) Write(p []byte) (int, error) {
	start := time.Now()
	time.Sleep(80 * time.Millisecond)
	w.elapsed = time.Since(start)
	return len(p), nil
}

func TestCPUTimeStrictBudgetTestRoutes(t *testing.T) {
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{
				"sfdx-project.json": fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api),
				"force-app/main/default/classes/CpuBudgetTest.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`,
				"force-app/main/default/classes/CpuBudgetTest.cls": `@IsTest private class CpuBudgetTest {
 @IsTest static void budget() {
  Integer until = Limits.getCpuTime() + 20;
  while (Limits.getCpuTime() < until) {}
  Test.startTest();
  System.assert(Limits.getCpuTime() < until);
  Integer childUntil = Limits.getCpuTime() + 20;
  while (Limits.getCpuTime() < childUntil) {}
  Test.stopTest();
  System.assert(Limits.getCpuTime() >= until);
  System.assert(Limits.getCpuTime() < Limits.getLimitCpuTime());
 }
}`,
			}
			for name, body := range files {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			s, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, s)
			runtime, err := apextest.CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Run("IsTest", func(t *testing.T) {
				machine := vm.New(nil)
				machine.SetLimitMode(vm.LimitModeStrict)
				if err := apextest.RegisterCompiledProjectRuntimeForRequest(machine, runtime); err != nil {
					t.Fatal(err)
				}
				org := apextest.OrgFromIndex(index)
				machine.SetOrg(&org)
				machine.EnableTestContext()
				if err := apextest.RegisterTestMethodForRequest(machine, index, "CpuBudgetTest", "budget"); err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions("CpuBudgetTest.budget();", vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.ExecuteTestInClass(program, "CpuBudgetTest"); err != nil {
					t.Fatal(err)
				}
			})
			for run := 0; run < 2; run++ {
				t.Run(fmt.Sprintf("project-warm-%d", run), func(t *testing.T) {
					report := apextest.Run(index, apextest.Options{SelectedClasses: []string{"CpuBudgetTest"}, SelectedMethod: "budget", Parallelism: 1, LimitMode: vm.LimitModeStrict})
					if summary := report.Summary(); summary.Total != 1 || summary.Passed != 1 {
						t.Fatalf("strict budget test: %+v", report)
					}
				})
			}
		})
	}
}

// Recreate the exact per-version sources used in the packed native capture.
func cpuVersionedProject(t *testing.T, fixture, api, dir string, rows []byte) string {
	t.Helper()
	type provenance struct {
		API      string
		ClassAPI string            `json:"class_metadata_api"`
		Named    string            `json:"named_passed"`
		Output   string            `json:"output_sha256"`
		Sources  map[string]string `json:"source_sha256"`
		Rows     int
	}
	raw, err := os.ReadFile(filepath.Join(dir, "provenance.json"))
	if err != nil {
		t.Fatal(err)
	}
	var captured provenance
	major := strings.TrimSuffix(api, ".0")
	if json.Unmarshal(raw, &captured) != nil || captured.API != api || captured.ClassAPI != api || captured.Named != "CpuProbe"+major+"Test.observe" || captured.Rows != 6 || len(captured.Sources) != 5 || captured.Output != fmt.Sprintf("%x", sha256.Sum256(rows)) {
		t.Fatal("CPU capture provenance does not match the versioned rows")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, template := range []string{"classes/CpuProbe62.cls", "classes/CpuProbe62.cls-meta.xml", "classes/CpuProbe62Test.cls", "classes/CpuProbe62Test.cls-meta.xml", "remoteSiteSettings/CpuProbe.remoteSite-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(fixture, "project/force-app/main/default", template))
		if err != nil {
			t.Fatal(err)
		}
		name := strings.ReplaceAll(template, "CpuProbe62", "CpuProbe"+major)
		source := string(body)
		if strings.HasSuffix(name, ".cls") {
			source = strings.ReplaceAll(source, "CpuProbe62", "CpuProbe"+major)
		} else if strings.HasSuffix(name, ".cls-meta.xml") {
			source = strings.ReplaceAll(source, ">62.0<", ">"+api+"<")
		}
		if fmt.Sprintf("%x", sha256.Sum256([]byte(source))) != captured.Sources[name] {
			t.Fatalf("CPU class or setting differs from capture: %s", name)
		}
		path := filepath.Join(root, "force-app/main/default", name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
