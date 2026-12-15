package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestTypeLookupNamespaceNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "type-lookup-namespace", 19, "", 60)
}

type vmCoreNativeObservation struct {
	Status        testreport.Status
	Method        string
	ExceptionType string `json:"exception_type"`
	Message       string
	Debug         []string
}

func replayVMCoreNativeTests(t *testing.T, family string, rowCount int, extendCase string, boundaries ...int) {
	t.Helper()
	replayVMCoreNativeTestsWithAPIs(t, family, rowCount, extendCase, nil, boundaries...)
}

func replayVMCoreNativeTestsWithAPIs(t *testing.T, family string, rowCount int, extendCase string, additionalAPIs []string, boundaries ...int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	scratchDef, err := os.ReadFile(filepath.Join(dir, "project-scratch-def.json"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	type probe struct {
		file, method string
		declaredAPIs []string
		native       map[string]vmCoreNativeObservation
	}
	probes := map[string]probe{}
	var ids []string
	for _, row := range readVMCoreNativeTSV(t, dir, "cases.tsv")[1:] {
		if (len(row) != 4 && len(row) != 5) || row[1] != "istest" {
			t.Fatalf("invalid case: %q", row)
		}
		if _, duplicate := probes[row[0]]; duplicate {
			t.Fatalf("duplicate case: %s", row[0])
		}
		method := ""
		if len(row) == 5 {
			method = strings.TrimPrefix(row[3], strings.TrimSuffix(filepath.Base(row[2]), ".cls")+".")
		}
		ids = append(ids, row[0])
		probes[row[0]] = probe{row[2], method, append(strings.Fields(row[len(row)-1]), additionalAPIs...), map[string]vmCoreNativeObservation{}}
	}

	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != rowCount+1 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatalf("unexpected native matrix: %d rows", len(rows)-1)
	}
	for _, row := range rows[1:] {
		source, ok := probes[row[0]]
		if !ok || row[2] != "istest" || !slices.Contains(source.declaredAPIs, row[1]) {
			t.Fatalf("unexpected native row: %q", row[:3])
		}
		if _, duplicate := source.native[row[1]]; duplicate {
			t.Fatalf("duplicate native row: %q", row[:3])
		}
		var observations []vmCoreNativeObservation
		if err := json.Unmarshal([]byte(row[3]), &observations); err != nil {
			t.Fatal(err)
		}
		if len(observations) != 1 || (source.method != "" && observations[0].Method != source.method) {
			t.Fatalf("invalid native observation: %q", row[:3])
		}
		source.native[row[1]] = observations[0]
	}

	for _, boundary := range boundaries {
		before, at := fmt.Sprintf("%d.0", boundary-1), fmt.Sprintf("%d.0", boundary)
		confirmed := false
		for _, source := range probes {
			left, hasLeft := source.native[before]
			right, hasRight := source.native[at]
			confirmed = confirmed || (hasLeft && hasRight && left.Message != right.Message)
		}
		if !confirmed {
			t.Fatalf("missing native change at API %s", at)
		}
	}
	for _, id := range ids {
		source := probes[id]
		if len(source.declaredAPIs) != len(source.native) {
			t.Fatalf("%s: incomplete native API coverage", id)
		}
		body, err := os.ReadFile(filepath.Join(dir, source.file))
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range source.declaredAPIs {
			t.Run(id+"/"+api, func(t *testing.T) {
				runVMCoreSavedTest(t, source.file, body, scratchDef, api, source.native[api])
			})
		}
		if id != extendCase {
			continue
		}
		// Exercise the runtime between captures using the preceding oracle
		// result. Keep these checks out of the native row count.
		var preceding vmCoreNativeObservation
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			if want, captured := source.native[api]; captured {
				preceding = want
				continue
			}
			t.Run(id+"/between-captures/"+api, func(t *testing.T) {
				if preceding.Method == "" {
					t.Fatal("missing earlier native observation")
				}
				runVMCoreSavedTest(t, source.file, body, scratchDef, api, preceding)
			})
		}
	}
}

func readVMCoreNativeTSV(t *testing.T, dir, name string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(dir, name))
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
	if len(rows) == 0 {
		t.Fatalf("empty table: %s", name)
	}
	return rows
}

func runVMCoreSavedTest(t *testing.T, file string, source, scratchDef []byte, api string, want vmCoreNativeObservation, dependencies ...string) {
	t.Helper()
	runVMCoreSavedTestWithDebug(t, file, source, scratchDef, api, want, slices.Equal[[]string], dependencies...)
}

func runVMCoreSavedTestWithDebug(t *testing.T, file string, source, scratchDef []byte, api string, want vmCoreNativeObservation, equalDebug func([]string, []string) bool, dependencies ...string) {
	t.Helper()
	root := t.TempDir()
	base := filepath.Base(file)
	class := strings.TrimSuffix(base, ".cls")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if scratchDef != nil {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratchDef))
	}
	classes := filepath.Join(root, "force-app/main/default/classes")
	for _, dependency := range dependencies {
		body, err := os.ReadFile(dependency)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(classes, filepath.Base(dependency))
		writeFile(t, path, string(body))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	path := filepath.Join(classes, base)
	writeFile(t, path, string(source))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	assertVMCoreSavedTestWithDebug(t, root, class, want, equalDebug)
}

func runVMCoreSavedTestWithProject(t *testing.T, file string, source, scratchDef []byte, api string, want vmCoreNativeObservation, prepare func(string)) {
	t.Helper()
	root := t.TempDir()
	if prepare != nil {
		prepare(root)
	}
	base := filepath.Base(file)
	class := strings.TrimSuffix(base, ".cls")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if scratchDef != nil {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratchDef))
	}
	path := filepath.Join(root, "force-app/main/default/classes", base)
	writeFile(t, path, string(source))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	assertVMCoreSavedTestWithDebug(t, root, class, want, slices.Equal[[]string])
}

func assertVMCoreSavedTest(t *testing.T, root, class string, want vmCoreNativeObservation) {
	t.Helper()
	assertVMCoreSavedTestWithDebug(t, root, class, want, slices.Equal[[]string])
}

func assertVMCoreSavedTestWithDebug(t *testing.T, root, class string, want vmCoreNativeObservation, equalDebug func([]string, []string) bool) {
	t.Helper()
	var debug []string
	report := Run(loadTestIndex(t, root), Options{
		SelectedClasses: []string{class}, SelectedMethod: want.Method, Parallelism: 1, NoDiskCache: true,
		debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
	})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved test result, got %+v", report.Summary())
	}
	result := report.Suites[0].Cases[0]
	got := vmCoreNativeObservation{Status: result.Status, Method: result.MethodName, Debug: debug}
	if result.Problem != nil {
		got.ExceptionType, got.Message = result.Problem.Type, result.Problem.ResultMessage()
	}
	if got.Status != want.Status || got.Method != want.Method || got.ExceptionType != want.ExceptionType ||
		got.Message != want.Message || !equalDebug(want.Debug, got.Debug) {
		t.Fatalf("native %+v; Glade %+v", want, got)
	}
}

func TestTypeLookupNamespaceNeighborNativeConformance(t *testing.T) {
	dir := "testdata/conformance/type-lookup-namespace/r3g5-2"
	rows := readVMCoreNativeTSV(t, dir, "org.tsv")
	if len(rows) != 1+19 {
		t.Fatalf("expected 19 native rows, got %d", len(rows)-1)
	}
	for i, row := range rows[1:] {
		api := row[1]
		if row[0] != "R3G5-2" || api != fmt.Sprintf("%d.0", 50+i) || row[2] != "istest" ||
			row[3] != "true" || row[4] != "Failed" || row[6] != api {
			t.Fatalf("%s/org.tsv:%d: unexpected type-lookup row %q", dir, i+2, row)
		}
		t.Run(row[0]+"/"+api, func(t *testing.T) {
			t.Logf("NATIVE %s %s/org.tsv:%d %s %s", row[0], dir, i+2, row[2], api)
			runVMCoreSavedTestWithProject(t, "G5LookupProbe.cls", vmCoreNeighborSource(t, dir, "G5LookupProbe.cls"), nil, api,
				vmCoreNeighborAssert("namedHelper", "G5|", row[5]), func(root string) {
					writeVMCoreNeighborClass(t, root, dir, "G5LookupHelperProbe.cls", api)
				})
		})
	}
}

func vmCoreNeighborSource(t *testing.T, dir, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func vmCoreNeighborAssert(method, prefix, outcome string) vmCoreNativeObservation {
	return vmCoreNativeObservation{
		Status: testreport.Status("fail"), Method: method, ExceptionType: "System.AssertException",
		Message: "Assertion Failed: " + prefix + outcome,
	}
}

func writeVMCoreNeighborClass(t *testing.T, root, dir, file, api string) {
	t.Helper()
	path := filepath.Join(root, "force-app/main/default/classes", file)
	writeFile(t, path, string(vmCoreNeighborSource(t, dir, file)))
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
}
