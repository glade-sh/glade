package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Native self and different-lookup results: flow_relationship_id_target_boundary/org.tsv.
// This test exercises the different-lookup target.
func TestFlowRelationshipIDOtherLookupNativeRoutes(t *testing.T) {
	const fixture = "testdata/conformance/flow_relationship_id_target_boundary/sources/other"
	body := `Account parent = new Account(Name='Owned parent'); insert parent;
 Contact child = new Contact(LastName='Owned child', AccountId=parent.Id); insert child;
 Contact saved = [SELECT Other__c FROM Contact WHERE Id=:child.Id WITH SYSTEM_MODE];
 System.assertEquals(parent.Id, saved.Other__c);`
	for _, api := range []struct{ version, dir string }{{"62.0", "api62"}, {"67.0", "api67"}} {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api.version+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api.version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				for _, item := range []struct{ source, target string }{
					{filepath.Join(fixture, api.dir, "OwnedRel.flow-meta.xml"), "flows/OwnedRel.flow-meta.xml"},
					{filepath.Join(fixture, "Other__c.field-meta.xml"), "objects/Contact/fields/Other__c.field-meta.xml"},
				} {
					data, err := os.ReadFile(item.source)
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default", item.target), string(data))
				}
				if route == "istest" {
					path := filepath.Join(root, "force-app/main/default/classes/OwnedTargetTest.cls")
					writeFile(t, path, `@IsTest private class OwnedTargetTest { @IsTest static void sample() { `+body+` } }`)
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api.version+"</apiVersion></ApexClass>")
					run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
					if got := run.Summary(); got.Total != 1 || got.Failed != 0 {
						t.Fatalf("summary=%+v problem=%s", got, firstRunProblem(run))
					}
					return
				}
				index := loadTestIndex(t, root)
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api.version})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				if _, err = runner.execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// Native API 62/67 anonymous and @IsTest self-lookup rows 2-9 include
// both populated and empty triggering relationships.
func TestFlowRelationshipIDSelfLookupNativeRoutes(t *testing.T) {
	const fixture = "testdata/conformance/flow_relationship_id_target_boundary/sources/self"
	body := `Account parent = new Account(Name='Owned parent'); insert parent;
 Contact child = new Contact(LastName='Owned child', AccountId=parent.Id); insert child;
 Contact saved = [SELECT AccountId FROM Contact WHERE Id=:child.Id];
 System.assertEquals(parent.Id, saved.AccountId);
 Contact empty = new Contact(LastName='Empty child'); insert empty;
 Contact savedEmpty = [SELECT AccountId FROM Contact WHERE Id=:empty.Id];
 System.assertEquals(null, savedEmpty.AccountId);`
	for _, api := range []struct{ version, dir string }{{"62.0", "api62"}, {"67.0", "api67"}} {
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api.version+"/"+route, func(t *testing.T) {
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api.version+`","packageDirectories":[{"path":"force-app","default":true}]}`)
				data, err := os.ReadFile(filepath.Join(fixture, api.dir, "OwnedRel.flow-meta.xml"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/flows/OwnedRel.flow-meta.xml"), string(data))
				if route == "istest" {
					path := filepath.Join(root, "force-app/main/default/classes/OwnedSelfTargetTest.cls")
					writeFile(t, path, `@IsTest private class OwnedSelfTargetTest { @IsTest static void sample() { `+body+` } }`)
					writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api.version+"</apiVersion></ApexClass>")
					run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
					if got := run.Summary(); got.Total != 1 || got.Failed != 0 {
						t.Fatalf("summary=%+v problem=%s", got, firstRunProblem(run))
					}
					return
				}
				index := loadTestIndex(t, root)
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api.version})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				if _, err = runner.execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// Replay the native probe through both routes, including both values of the
// triggering relationship in every API and target combination.
func TestFlowRelationshipIDCapturedRows(t *testing.T) {
	const fixture = "testdata/conformance/flow_relationship_id_target_boundary"
	type cell struct{ api, target, route, populated string }
	want := map[cell][]string{}
	apis := []string{"62.0", "67.0"}
	knownAPI := map[string]bool{"62.0": true, "67.0": true}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		key := cell{row["api"], row["target"], row["route"], row["populated"]}
		if _, exists := want[key]; exists {
			t.Fatalf("duplicate native case %+v", key)
		}
		want[key] = []string{row["success"], row["same"], row["null"]}
		if !knownAPI[key.api] {
			knownAPI[key.api] = true
			apis = append(apis, key.api)
		}
	}
	slices.Sort(apis)
	for _, api := range apis {
		for _, target := range []string{"self", "other"} {
			t.Run(api+"/"+target, func(t *testing.T) {
				project := t.TempDir()
				base := filepath.Join(project, "force-app/main/default")
				source := filepath.Join(fixture, "sources", target)
				writeFile(t, filepath.Join(project, "sfdx-project.json"),
					fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				flow := readFixtureFile(t, filepath.Join(source, "api62", "OwnedRel.flow-meta.xml"))
				writeFile(t, filepath.Join(base, "flows/OwnedRel.flow-meta.xml"),
					strings.Replace(flow, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1))
				if target == "other" {
					writeFile(t, filepath.Join(base, "objects/Contact/fields/Other__c.field-meta.xml"),
						readFixtureFile(t, filepath.Join(source, "Other__c.field-meta.xml")))
				}
				classSource := source
				if target == "other" && api == "68.0" {
					// The API 67 probe already reads the custom lookup in system mode.
					classSource = filepath.Join(source, "api67", "classes")
				}
				for _, name := range []string{"OwnedRelProbe", "OwnedRelProbeTest"} {
					dest := filepath.Join(base, "classes", name+".cls")
					writeFile(t, dest, readFixtureFile(t, filepath.Join(classSource, name+".cls")))
					writeFile(t, dest+"-meta.xml",
						fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
				}
				index := loadTestIndex(t, project)
				for _, route := range []string{"anonymous", "istest"} {
					t.Run(route, func(t *testing.T) {
						var message string
						if route == "anonymous" {
							org := orgFromIndex(index)
							org.APIVersion = api
							runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
							_, err := runAnonymousObservation(t, runner, index, readFixtureFile(t, filepath.Join(source, "anonymous.apex")), api)
							message = anonymousAssertionMessage(t, err)
						} else {
							result := Run(index, Options{SelectedClasses: []string{"OwnedRelProbeTest"}, SelectedMethod: "sample", NoDiskCache: true, Parallelism: 1})
							if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
								t.Fatalf("expected one named test: %+v", result.Summary())
							}
							problem := result.Suites[0].Cases[0].Problem
							if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
								t.Fatalf("missing named observation: %+v", problem)
							}
							message = problem.Message
						}
						_, payload, found := strings.Cut(message, "CAPTURE|")
						var observations []struct{ Populated, Success, Same, Null *bool }
						if !found || json.Unmarshal([]byte(payload), &observations) != nil || len(observations) != 2 {
							t.Fatalf("invalid relationship observation: %q", message)
						}
						boolCell := func(value *bool) string {
							if value == nil {
								return "-"
							}
							return strconv.FormatBool(*value)
						}
						for _, observation := range observations {
							key := cell{api, target, route, boolCell(observation.Populated)}
							expected, ok := want[key]
							got := []string{boolCell(observation.Success), boolCell(observation.Same), boolCell(observation.Null)}
							if !ok || !slices.Equal(got, expected) {
								t.Errorf("native %v, Glade %v for %+v", expected, got, key)
							}
							delete(want, key)
						}
					})
				}
			})
		}
	}
	if len(want) != 0 {
		t.Fatalf("unreplayed native rows: %v", want)
	}
}
