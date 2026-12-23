package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The nested-type visibility rule through the test-runner route, with every
// invalid user of a hidden nested type in the same project as the tests.
//
// Rule (all conditions must hold for "Type is not visible: <Outer.Inner>"):
//  1. the reference names a nested class, enum or interface of a source
//     top-level class in the project;
//  2. the nested type has neither public nor global;
//  3. the referencing code is outside that top-level class;
//  4. the type is not @TestVisible, or the referencing class is not @IsTest.
//
// The message spells the declared case, with the project namespace prefix in
// a namespaced org. The rule holds at every captured API, 50.0 through 68.0.
//
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:281 named 67.0 (plain, default access)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:283 named 67.0 (plain, private)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:285 named 67.0 (plain, @TestVisible from non-test class)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:300 named 67.0 (plain, @IsTest class; lines 4 and 5 absent)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:325 named 67.0 (plain, public nested type compiles)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:328 istest 67.0 (plain, declaring class still runs)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:112 named 67.0 (namespace owner, prefixed)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:365 named 50.0 (plain)
// NATIVE nested-type-not-visible internal/apextest/testdata/conformance/nested_type_visibility/org.tsv:1709 named 68.0 (plain)
//
// TestNestedTypeVisibilityNativeConformance checks each named class alone.
// This test loads them all into one project, as a project test run does. Each
// class with captured errors must be a compile-gate root with its first
// native error. Each class whose rows all compile must stay in. The
// V035VisRt istest rows must keep their native values beside the invalid
// classes.
//
// Merge-base pins (no native row for this route):
//   - Salesforce rejects a whole deploy that contains these classes. The
//     runner instead uses the dependency-scoped partial-run gate, and that
//     policy stays as it is.
//   - Plain-org W14 has no row. It keeps "Invalid type".
func TestNestedTypeVisibilityProjectRunNativeConformance(t *testing.T) {
	rows := readNestedVisibilityRows(t)
	named, err := os.ReadDir(filepath.Join(nestedVisibilityDir, "named"))
	if err != nil {
		t.Fatal(err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, kind := range []string{"plain", "ns"} {
			kind := kind
			t.Run(kind+"_"+api, func(t *testing.T) {
				classes := map[string]string{
					"V035Vis":   nestedVisibilityFixture(t, "classes/V035Vis.cls"),
					"V035VisRt": nestedVisibilityFixture(t, "rt/V035VisRt.cls"),
					// Only the V035VisOutT shapes native accepts: @TestVisible
					// nested types used from an @IsTest class.
					"NestedTestVisibleUseT": `@IsTest private class NestedTestVisibleUseT {
  @IsTest static void tv() { V035Vis.Tv v = new V035Vis.Tv(); System.assertEquals(9, v.y()); }
  @IsTest static void tdn() { V035Vis.Tdn v = new V035Vis.Tdn(); System.assertEquals(10, v.y()); }
}`,
				}
				for _, e := range named {
					classes[strings.TrimSuffix(e.Name(), ".cls")] = nestedVisibilityFixture(t, "named/"+e.Name())
				}
				type firstError struct {
					line     int
					messages map[string]bool
				}
				wantExcluded := map[string]*firstError{}
				compiles := map[string]bool{}
				var istest []nestedVisibilityRow
				for _, row := range rows {
					if row.API != api || row.Kind != kind {
						continue
					}
					switch row.Route {
					case "istest":
						istest = append(istest, row)
					case "named":
						if row.Compile != "COMPILE_ERROR" {
							compiles[row.Case] = true
							continue
						}
						m := nestedVisibilityPattern.FindStringSubmatch(row.Observed)
						line, _ := strconv.Atoi(m[1])
						if row.Case == "V035VisOutT" && (line == 4 || line == 5) {
							t.Fatalf("org.tsv: V035VisOutT line %d is an error; NestedTestVisibleUseT relies on it compiling", line)
						}
						f := wantExcluded[row.Case]
						if f == nil || line < f.line {
							f = &firstError{line: line, messages: map[string]bool{}}
							wantExcluded[row.Case] = f
						}
						if line == f.line {
							f.messages[m[3]] = true
						}
					}
				}
				if kind == "plain" {
					// Merge-base pin: no plain-org row for W14.
					if _, captured := wantExcluded["W14"]; captured {
						t.Fatalf("plain W14 now has a native row; replace the merge-base pin")
					}
					wantExcluded["W14"] = &firstError{line: 1, messages: map[string]bool{"Invalid type: GLADENS004.v035vis.PV": true}}
				}
				if len(wantExcluded) == 0 || len(istest) == 0 || !compiles["W13"] || !compiles["W15"] {
					t.Fatalf("org.tsv %s %s: excluded=%d istest=%d compiles=%v", kind, api, len(wantExcluded), len(istest), compiles)
				}

				index := nestedVisibilityProject(t, kind, api, classes)
				run := Run(index, Options{SelectedClasses: []string{"V035VisRt", "NestedTestVisibleUseT"}, NoDiskCache: true, Parallelism: 1})

				got := map[string]bool{}
				for _, x := range run.ExcludedClasses {
					got[x.ClassName] = true
					want, ok := wantExcluded[x.ClassName]
					if !ok {
						t.Errorf("%s excluded (%q); native compiles it", x.ClassName, x.Message)
						continue
					}
					if x.Root != x.ClassName || x.DependsOn != "" {
						t.Errorf("%s: root=%q dependsOn=%q, want its own error", x.ClassName, x.Root, x.DependsOn)
					}
					if x.Line != want.line || !want.messages[x.Message] {
						t.Errorf("%s: line %d %q; native first error line %d %v", x.ClassName, x.Line, x.Message, want.line, want.messages)
					}
				}
				var missing []string
				for class := range wantExcluded {
					if !got[class] {
						missing = append(missing, class)
					}
				}
				sort.Strings(missing)
				if len(missing) > 0 {
					t.Errorf("not excluded: %v; native rejects them", missing)
				}

				values := map[string]string{}
				passed := map[string]bool{}
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						if c.ClassName == "NestedTestVisibleUseT" {
							passed[c.MethodName] = c.Problem == nil
							continue
						}
						if c.Problem == nil {
							continue
						}
						for _, row := range istest {
							if c.MethodName == "m_"+row.Case {
								if _, value, ok := strings.Cut(c.Problem.Message, "OBS|"+row.Case+"|"); ok {
									values[row.Case] = value
								}
							}
						}
					}
				}
				for _, row := range istest {
					if got, ok := values[row.Case]; !ok || got != row.Observed {
						t.Errorf("%s istest beside invalid classes: Glade %q (seen %v); native %q (%s)", row.Case, got, ok, row.Observed, firstRunProblem(run))
					}
				}
				for _, method := range []string{"tv", "tdn"} {
					if !passed[method] {
						t.Errorf("NestedTestVisibleUseT.%s did not pass; native compiles @TestVisible use from @IsTest (%s)", method, firstRunProblem(run))
					}
				}
			})
		}
	}
}

// TestNestedTypeVisibilityUncapturedOriginsKeepMergeBase pins origins and
// contexts that no native row covers: a trigger body, a with sharing class,
// and a System.runAs block in an @IsTest class. Each keeps its merge-base
// result. A hidden nested type is rejected with the same message as in a
// plain class. A @TestVisible nested type inside runAs in an @IsTest class
// still compiles and runs. APIs 50.0, 67.0 and 68.0 cover the range ends and
// the branch API.
func TestNestedTypeVisibilityUncapturedOriginsKeepMergeBase(t *testing.T) {
	for _, api := range []string{"50.0", "67.0", "68.0"} {
		for _, kind := range []string{"plain", "ns"} {
			t.Run(kind+"_"+api, func(t *testing.T) {
				want := "Type is not visible: V035Vis.Pv"
				namespace := ""
				if kind == "ns" {
					namespace = "gladens004"
					want = "Type is not visible: gladens004.V035Vis.Pv"
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"namespace":"`+namespace+`","sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				classMeta := "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>"
				classes := map[string]string{
					"V035Vis":            nestedVisibilityFixture(t, "classes/V035Vis.cls"),
					"HiddenUseShared":    "public with sharing class HiddenUseShared { public void m() { V035Vis.Pv v; } }",
					"HiddenUseRunAsT":    "@IsTest private class HiddenUseRunAsT { @IsTest static void m() { System.runAs(new User(Id = UserInfo.getUserId())) { V035Vis.Pv v; } } }",
					"TestVisibleRunAsT":  "@IsTest private class TestVisibleRunAsT { @IsTest static void m() { System.runAs(new User(Id = UserInfo.getUserId())) { V035Vis.Tv v = new V035Vis.Tv(); System.assertEquals(9, v.y()); } } }",
					"HiddenUseIndepTest": "@IsTest private class HiddenUseIndepTest { @IsTest static void m() { System.assertEquals(8, 8); } }",
				}
				for name, code := range classes {
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), code)
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"), classMeta)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/triggers/HiddenUseTrigger.trigger"), "trigger HiddenUseTrigger on Account (before insert) { V035Vis.Pv v; }")
				writeFile(t, filepath.Join(root, "force-app/main/default/triggers/HiddenUseTrigger.trigger-meta.xml"), "<ApexTrigger xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
				index := loadTestIndex(t, root)
				run := Run(index, Options{SelectedClasses: []string{"HiddenUseRunAsT", "TestVisibleRunAsT", "HiddenUseIndepTest"}, NoDiskCache: true, Parallelism: 1})

				excluded := map[string]string{}
				for _, x := range run.ExcludedClasses {
					excluded[x.ClassName] = x.Message
				}
				for _, name := range []string{"HiddenUseShared", "HiddenUseRunAsT", "HiddenUseTrigger"} {
					if got, ok := excluded[name]; !ok || got != want {
						t.Errorf("%s: excluded=%v message %q; merge base rejects with %q", name, ok, got, want)
					}
				}
				for _, name := range []string{"TestVisibleRunAsT", "HiddenUseIndepTest", "V035Vis"} {
					if got, ok := excluded[name]; ok {
						t.Errorf("%s excluded with %q; merge base compiles it", name, got)
					}
				}
				passed := map[string]bool{}
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						passed[c.ClassName] = c.Problem == nil
					}
				}
				if !passed["TestVisibleRunAsT"] || !passed["HiddenUseIndepTest"] {
					t.Errorf("runAs/@TestVisible or independent test did not pass: %v (%s)", passed, firstRunProblem(run))
				}
				if passed["HiddenUseRunAsT"] {
					t.Errorf("HiddenUseRunAsT passed; merge base reports a compile error")
				}
			})
		}
	}
}
