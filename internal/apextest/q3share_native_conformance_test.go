package apextest

import (
	"encoding/csv"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestQ3StandardSharingReasonNative(t *testing.T) {
	t.Run("recapture", checkQ3SharingNativeMatrix)
	const fixture = "testdata/conformance/q3share"
	rows := readQ3SharingRows(t)
	seen := map[string]bool{}
	for _, row := range rows {
		if row[2] != "standard_manual" {
			continue
		}
		api, route := row[0], row[1]
		key := api + "/" + route
		if seen[key] || row[3] != "AccountShare and OpportunityShare Manual each stringify to Manual" {
			t.Fatalf("bad row %v", row)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			name := stageQ3SharingClass(t, root, filepath.Join(fixture, "project/classes"), "Q3Share", api)
			index := loadTestIndex(t, root)
			if route == "istest" {
				run := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "observed", NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("named result: %+v; %s", s, firstRunProblem(run))
				}
				return
			}
			if route != "anonymous" {
				t.Fatalf("unexpected route %s", route)
			}
			body, err := os.ReadFile(filepath.Join(fixture, "standard.apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runner.newMachine().Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, api := range q3SharingAPIs(t) {
		if !seen[api+"/anonymous"] || !seen[api+"/istest"] {
			t.Fatalf("missing standard sharing routes for API %s", api)
		}
	}
}

func TestQ3StandardSharingReasonBoundaries(t *testing.T) {
	for _, api := range q3SharingAPIs(t) {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			body, err := os.ReadFile("testdata/conformance/q3share/boundary.apex")
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err := runner.newMachine().Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestQ3StandardSharingReasonUnknownRejected(t *testing.T) {
	for _, api := range q3SharingAPIs(t) {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			body, err := os.ReadFile("testdata/conformance/q3share/reject.apex")
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				return
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err = runner.newMachine().Execute(program); err == nil {
				t.Fatal("unknown sharing reason was accepted")
			}
		})
	}
}

func TestQ3CapturedProjectWarmRoutes(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, row := range []struct{ family, prefix, method string }{{"q3semijoin", "Q3Synthetic", "child"}, {"q3share", "Q3Share", "observed"}, {"shadow", "Q3ShadowTest", "observed"}} {
			t.Run(api+"/"+row.family, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				name := row.prefix + strings.TrimSuffix(api, ".0")
				sourceDir := filepath.Join("testdata/conformance", row.family, "project/classes")
				names := []string{name}
				if row.family == "shadow" {
					sourceDir = "testdata/conformance/q3share/shadow/classes"
					names = append(names, "Q3Shadow"+strings.TrimSuffix(api, ".0"))
				}
				for _, className := range names {
					for _, ext := range []string{".cls", ".cls-meta.xml"} {
						b, err := os.ReadFile(filepath.Join(sourceDir, className+ext))
						if err != nil {
							t.Fatal(err)
						}
						writeFile(t, filepath.Join(root, "force-app/main/default/classes", className+ext), string(b))
					}
				}
				if row.family == "q3semijoin" {
					for _, ext := range []string{".page", ".page-meta.xml"} {
						b, err := os.ReadFile(filepath.Join("testdata/conformance/q3semijoin/project/pages", "Q3MixedCase"+ext))
						if err != nil {
							t.Fatal(err)
						}
						writeFile(t, filepath.Join(root, "force-app/main/default/pages", "Q3MixedCase"+ext), string(b))
					}
				}
				index := loadTestIndex(t, root)
				opts := Options{SelectedClasses: []string{name}, SelectedMethod: row.method, Parallelism: 1, NoDiskCache: true, PerfCounters: true}
				for runNumber := 0; runNumber < 2; runNumber++ {
					if runNumber == 1 {
						ResetPerfCounters()
					}
					run := Run(index, opts)
					if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
						t.Fatalf("run %d: %+v; %s", runNumber, s, firstRunProblem(run))
					}
					if runNumber == 1 && SnapshotPerfCounters().Phases.MemoryCacheHits == 0 {
						t.Fatal("second run did not hit the runtime memory cache")
					}
				}
			})
		}
	}
}

func TestQ3SharingReasonVariableMemberRejected(t *testing.T) {
	for _, api := range q3SharingAPIs(t) {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			index := loadTestIndex(t, root)
			body, err := os.ReadFile("testdata/conformance/q3share/variable.apex")
			if err != nil {
				t.Fatal(err)
			}
			program, err := vm.CompileAnonymousWithOptions(string(body), vm.CompileOptions{APIVersion: api})
			if err != nil {
				return
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			if _, err = runner.newMachine().Execute(program); err == nil {
				t.Fatal("accepted a member on a field-token variable")
			}
		})
	}
}

func readQ3SharingRows(t *testing.T) [][]string {
	t.Helper()
	f, err := os.Open("testdata/conformance/q3share/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("reading native sharing observations: %v", err)
	}
	return rows[1:]
}

func q3SharingAPIs(t *testing.T) []string {
	t.Helper()
	captures := map[string]int{}
	for _, row := range readQ3SharingRows(t) {
		captures[row[0]]++
	}
	if captures["62.0"] != 13 || captures["67.0"] != 13 {
		t.Fatal("incomplete original native sharing captures")
	}
	for api, count := range captures {
		if count != 13 {
			t.Fatalf("API %s has %d of 13 native sharing captures", api, count)
		}
	}
	return slices.Sorted(maps.Keys(captures))
}

func q3SharingSourceAPI(api string) string {
	if api >= "67.0" {
		return "67.0"
	}
	return "62.0"
}

func stageQ3SharingClass(t *testing.T, root, sourceDir, prefix, api string) string {
	t.Helper()
	sourceAPI := q3SharingSourceAPI(api)
	name := prefix + strings.TrimSuffix(sourceAPI, ".0")
	for _, ext := range []string{".cls", ".cls-meta.xml"} {
		body, err := os.ReadFile(filepath.Join(sourceDir, name+ext))
		if err != nil {
			t.Fatal(err)
		}
		source := string(body)
		if ext == ".cls-meta.xml" {
			source = strings.ReplaceAll(source, "<apiVersion>"+sourceAPI+"</apiVersion>", "<apiVersion>"+api+"</apiVersion>")
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+ext), source)
	}
	return name
}

const q3ShareFixture = "testdata/conformance/q3share"

type q3ShareProbe struct {
	anonymous string
	class     string
	success   string
}

func checkQ3SharingNativeMatrix(t *testing.T) {
	rows := readReleaseGateTSV(t, filepath.Join(q3ShareFixture, "org.tsv"), "source_api,route,case,result")
	wants := make(map[[3]string]string)
	for _, row := range rows {
		key := [3]string{row[0], row[1], row[2]}
		if _, duplicate := wants[key]; duplicate || row[3] == "" {
			t.Fatalf("bad native row %v", row)
		}
		wants[key] = row[3]
	}

	var catalog strings.Builder
	for _, row := range readReleaseGateTSV(t, filepath.Join(q3ShareFixture, "catalog.tsv"), "source_api,object,reason,anonymous,istest") {
		if row[0] == "62.0" {
			fmt.Fprintf(&catalog, "System.assertEquals('%s',String.valueOf(Schema.%s.RowCause.%s));\n", row[2], row[1], row[2])
		}
	}

	cases := []struct {
		id, namedRoute string
		probe          q3ShareProbe
	}{
		{"standard_manual", "istest", q3ShareProbe{"standard.apex", "project/classes/Q3Share", "AccountShare and OpportunityShare Manual each stringify to Manual"}},
		{"invalid_reason", "class_compile", q3ShareProbe{"reject.apex", "rejectclasses/Q3ShareReject", ""}},
		{"standard_boundary", "", q3ShareProbe{"boundary.apex", "", "AccountShare Owner and Rule each stringify to their name"}},
		{"variable_member", "class_compile", q3ShareProbe{"variable.apex", "rejectclasses/Q3VariableReject", ""}},
		{"shadowed_roots", "istest", q3ShareProbe{"shadow/shadow62.apex", "shadow/classes/Q3ShadowTest", "local AccountShare and Schema chains return local"}},
		{"catalog_reasons", "istest", q3ShareProbe{"", "Q3CatalogProbe", "all 52 catalog-listed reason members compiled and returned their names"}},
		{"variable_boundaries", "istest_compile", q3ShareProbe{}},
	}
	checks := 0
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, c := range cases {
			for _, route := range []string{"anonymous", c.namedRoute} {
				if route == "" {
					continue
				}
				checks++
				key := [3]string{api, route, c.id}
				want, ok := wants[key]
				if !ok {
					t.Errorf("missing native row %v", key)
					continue
				}
				t.Run(strings.Join(key[:], "/"), func(t *testing.T) {
					var got string
					if c.id == "variable_boundaries" {
						got = q3ShareVariableBoundaries(t, api, route)
					} else {
						got = q3ShareObservation(t, api, route, c.probe, catalog.String())
						if got == "" {
							got = c.probe.success
							if got == "" && route == "class_compile" {
								got = "compiled"
							}
							if got == "" {
								got = "compiled and executed"
							}
						}
					}
					if got != want {
						t.Errorf("Glade %q, native %q", got, want)
					}
				})
			}
		}
	}
	if checks != 19*13 || len(wants) != checks {
		t.Fatalf("checked %d of %d native rows", checks, len(wants))
	}
}

// The captured variable-boundary row combines four compile probes and one
// executing assertion. Replay each member separately so one error cannot mask
// the outcome of another.
func q3ShareVariableBoundaries(t *testing.T, api, route string) string {
	t.Helper()
	var results []string
	matched := true
	for _, member := range []string{"Manual", "Owner", "Name", "NotARealMember", "Valid"} {
		dir, expect := "invalidclasses", "Variable does not exist: "+member
		if member == "Valid" {
			dir, expect = "validclasses", ""
		}
		probe := q3ShareProbe{
			anonymous: "variable_boundaries/variable" + member + ".apex",
			class:     "variable_boundaries/" + dir + "/Q3Var" + member,
		}
		operation := route
		if route == "istest_compile" {
			operation = "class_compile"
			if member == "Valid" {
				operation = "istest"
			}
		}
		result := q3ShareObservation(t, api, operation, probe, "")
		if result != expect {
			matched = false
		}
		if result == "" {
			result = "success"
		}
		results = append(results, member+": "+result)
	}
	if !matched {
		return strings.Join(results, "; ")
	}
	if route == "anonymous" {
		return "Manual, Owner, Name, and NotARealMember reject; getDescribe().getName() returns RowCause"
	}
	return "Manual, Owner, Name, and NotARealMember reject; valid method test passes"
}

func q3ShareObservation(t *testing.T, api, route string, probe q3ShareProbe, catalog string) string {
	t.Helper()
	root := t.TempDir()
	version := strings.TrimSuffix(api, ".0")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf("{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":%q}", api))
	recaptured := version != "62" && version != "67"
	if recaptured {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), profilePermissionRecaptureShape)
	}
	classDir := filepath.Join(root, "force-app/main/default/classes")
	// Use the original source for the two reference releases. For another
	// source API specialize the same class name and its metadata together.
	templateVersion := "62"
	if version == "67" {
		templateVersion = "67"
	}
	load := func(path string) string {
		ref := strings.ReplaceAll(path, "62", templateVersion)
		text := readFixtureFile(t, filepath.Join(q3ShareFixture, ref))
		return strings.ReplaceAll(text, templateVersion, version)
	}
	addClass := func(path string) {
		name := filepath.Base(path) + version
		for _, ext := range []string{".cls", ".cls-meta.xml"} {
			writeFile(t, filepath.Join(classDir, name+ext), load(path+"62"+ext))
		}
	}
	name := filepath.Base(probe.class) + version
	if probe.class == "shadow/classes/Q3ShadowTest" {
		addClass("shadow/classes/Q3Shadow")
	}
	if route != "anonymous" {
		if probe.class == "Q3CatalogProbe" {
			writeFile(t, filepath.Join(classDir, name+".cls"), "@IsTest private class "+name+" { @IsTest static void observed() {\n"+catalog+"\n} }")
			writeFile(t, filepath.Join(classDir, name+".cls-meta.xml"), load("project/classes/Q3Share62.cls-meta.xml"))
		} else {
			addClass(probe.class)
		}
	}
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = api
	if recaptured && (!org.HasFeature(project.StandardFieldEditionDeveloper) || !org.HasFeature("PersonAccounts")) {
		t.Fatalf("API %s replay requires Developer edition and PersonAccounts, got features %v", api, org.Features)
	}
	if route != "anonymous" {
		run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
		summary := run.Summary()
		if summary.Total != 1 {
			t.Fatalf("expected one result for %s, got %+v", name, summary)
		}
		if summary.CompileErrors == 1 {
			for _, entry := range run.ExcludedClasses {
				if entry.ClassName != name {
					continue
				}
				if len(entry.Problems) < 2 {
					return entry.Message
				}
				var messages []string
				for _, problem := range entry.Problems {
					messages = append(messages, problem.Message)
				}
				return strings.Join(messages, " | ")
			}
			t.Fatalf("missing compile exclusion for %s: %s", name, firstRunProblem(run))
		}
		if route == "class_compile" || summary.Passed == 1 {
			return ""
		}
		return firstRunProblem(run)
	}
	body := catalog
	if probe.anonymous != "" {
		body = load(probe.anonymous)
	}
	for _, diag := range sema.AnalyzeAnonymous(index, body, api).Diagnostics {
		if diag.Severity == diagnostic.Error {
			return anonymousNativeMessage(diag)
		}
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
	if err != nil {
		return err.Error()
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	if _, err := runner.newMachine().Execute(program); err != nil {
		var exception *vm.RuntimeError
		if errors.As(err, &exception) {
			return exception.Type + ": " + exception.ExceptionMessage()
		}
		return err.Error()
	}
	return ""
}
