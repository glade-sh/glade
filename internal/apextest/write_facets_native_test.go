package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Each subtest names the exact native source, route and API for its observation.
func TestWriteFacetRoutesNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_write_facets"
	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	type row struct {
		line        int
		route, name string
		observation any
	}
	byAPI := make(map[string][]row)
	table := strings.Split(strings.TrimSuffix(read(fixture+"/org.tsv"), "\n"), "\n")
	if len(table) != 153 || table[0] != "source_api\troute\tcase\tobservation_json" {
		t.Fatal("invalid native table header")
	}
	for i, line := range table[1:] {
		fields := strings.SplitN(line, "\t", 4)
		if len(fields) != 4 {
			t.Fatalf("invalid native row %d", i+2)
		}
		var observation any
		if err := json.Unmarshal([]byte(fields[3]), &observation); err != nil {
			t.Fatal(err)
		}
		byAPI[fields[0]] = append(byAPI[fields[0]], row{i + 2, fields[1], fields[2], observation})
	}
	shape := read("testdata/conformance/org_commerce_b2b/shapes/b2b.json")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			if len(byAPI[api]) != 8 {
				t.Fatalf("missing native routes at %s", api)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), shape)
			var names []string
			for _, group := range []string{"Facets", "Access", "Crew"} {
				name := fmt.Sprintf("G2P021%s%d", group, version)
				names = append(names, name)
				source := strings.ReplaceAll(read(fixture+"/"+group+".cls.in"), "CLASSNAME", name)
				path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
				writeFile(t, path, source)
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: names, NoDiskCache: true, Parallelism: 1})
			messages := map[string]string{}
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Status != "fail" || c.Problem == nil || c.Problem.Type != "System.AssertException" {
						t.Fatalf("%s.%s: expected assertion, got %s %+v", c.ClassName, c.MethodName, c.Status, c.Problem)
					}
					messages[c.MethodName] = c.Problem.ResultMessage()
				}
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
			program, err := vm.CompileAnonymousWithOptions(read(fixture+"/anonymous.apex"), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			_, err = runner.execute(program)
			messages["anonymous"] = anonymousAssertionMessage(t, err)
			for _, oracle := range byAPI[api] {
				t.Run(fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", oracle.name, fixture, oracle.line, oracle.route, api), func(t *testing.T) {
					var got any
					key := oracle.name
					switch oracle.route {
					case "anonymous":
						key = "anonymous"
					case "saved-test":
					default:
						t.Fatalf("unknown route %q", oracle.route)
					}
					message := messages[key]
					payload, ok := strings.CutPrefix(message, "Assertion Failed: G2P021|")
					if !ok {
						t.Fatalf("expected captured assertion, got %s", message)
					}
					if err := json.Unmarshal([]byte(payload), &got); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, oracle.observation) {
						native, _ := json.Marshal(oracle.observation)
						local, _ := json.Marshal(got)
						t.Errorf("native %s\nGlade %s", native, local)
					}
				})
			}
		})
	}
}

func TestApprovalWriteFacetsDeveloperNative(t *testing.T) {
	const fixture = "testdata/conformance/g2p_approval_write_facets"
	const className = "G2PReviewProbe"
	source := readFixtureFile(t, fixture+"/anonymous.apex")
	table := strings.Split(strings.TrimSpace(readFixtureFile(t, fixture+"/org.tsv")), "\n")
	if len(table) != 13 || table[0] != "profile\tsource_api\troute\tcase\tobservation" {
		t.Fatal("incomplete Developer approval describe capture")
	}
	for i, line := range table[1:] {
		fields := strings.SplitN(line, "\t", 5)
		if len(fields) != 5 || fields[3] != "observe" {
			t.Fatalf("invalid approval describe row %d", i+2)
		}
		profile, api, route := fields[0], fields[1], fields[2]
		t.Run(fmt.Sprintf("NATIVE %s %s %s %s/org.tsv:%d", profile, api, route, fixture, i+2), func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			shape := readFixtureFile(t, "testdata/conformance/standard_describe_profiles/profiles/"+profile+".json")
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), shape)
			var message string
			switch route {
			case "anonymous":
				index := loadTestIndex(t, root)
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
				program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				_, err = runner.execute(program)
				message = anonymousAssertionMessage(t, err)
			case "saved-test":
				path := filepath.Join(root, "force-app/main/default/classes", className+".cls")
				writeFile(t, path, "@IsTest private class "+className+" { @IsTest static void observe() {\n"+source+"\n}}\n")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{className}, NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one saved test, got %+v", run.Summary())
				}
				result := run.Suites[0].Cases[0]
				if result.Status != "fail" || result.Problem == nil || result.Problem.Type != "System.AssertException" {
					t.Fatalf("expected captured assertion, got %s %+v", result.Status, result.Problem)
				}
				message = result.Problem.ResultMessage()
			default:
				t.Fatalf("unknown route %q", route)
			}
			payload, ok := strings.CutPrefix(message, "Assertion Failed: G2FACET|")
			if !ok {
				t.Fatalf("expected captured assertion, got %s", message)
			}
			var got, want map[string]string
			if err := json.Unmarshal([]byte(payload), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(fields[4]), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("native=%v Glade=%v", want, got)
			}
		})
	}
}
