package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestCustomPlatformDescribeNativeConformanceRoutes(t *testing.T) {
	const fixture = "testdata/conformance/custom_platform_describe"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3001 {
		t.Fatal("incomplete native matrix")
	}
	read := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		wantPerCell := 28
		switch {
		case version < 54:
			wantPerCell = 24
		case version < 62:
			wantPerCell = 26
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/LinkProbe__c/LinkProbe__c.object-meta.xml"), read("LinkProbe__c.object-meta.xml"))
			for _, class := range []string{"CustomPlatformDescribeProbe", "CustomPlatformDescribeProbeTest"} {
				path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
				writeFile(t, path, read(class+".cls"))
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
				t.Fatalf("native accepted project; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
			}
			for _, typ := range index.Types {
				if typ.EffectiveAPIVersion != api {
					t.Fatalf("native source API %s; %s uses %s", api, typ.Name, typ.EffectiveAPIVersion)
				}
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			base := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
			counts := newConformanceCountLog(t, "CustomPlatformDescribe", api)
			for _, route := range []string{"anonymous", "named", "istest"} {
				for _, kind := range []string{"describe", "query"} {
					t.Run(route+"/"+kind, func(t *testing.T) {
						var want []string
						for _, row := range rows[1:] {
							if row[0] != api || row[1] != route || row[2] != kind {
								continue
							}
							if kind == "describe" {
								want = append(want, strings.Join(row[3:8], "|"))
							} else if row[8] == "reject" {
								want = append(want, row[3]+"|reject|"+row[9])
							} else {
								want = append(want, row[3]+"|"+row[9])
							}
						}
						if len(want) != wantPerCell {
							t.Fatalf("incomplete native route cell: got %d rows, want %d", len(want), wantPerCell)
						}
						sort.Strings(want)
						matchKind := "exact"
						if kind == "query" {
							matchKind = "category"
						}
						counts.TrackKind(t, route, matchKind, len(want))
						method, marker := "describeRows", "DESCRIBE_ROWS|"
						if kind == "query" {
							method, marker = "queryRows", "QUERY_ROWS|"
						}
						var message string
						if route == "istest" {
							run := Run(index, Options{SelectedClasses: []string{"CustomPlatformDescribeProbeTest"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
							if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
								t.Fatalf("native test selection: %+v", run.Summary())
							}
							problem := run.Suites[0].Cases[0].Problem
							if problem == nil || !strings.HasSuffix(problem.Type, "AssertException") {
								t.Fatalf("missing assertion transport: %+v", problem)
							}
							message = problem.Message
						} else {
							source := read("setup.apex")
							if route == "anonymous" {
								source += read(method + ".apex")
							} else {
								source += "System.debug(LoggingLevel.ERROR,'" + marker + "'+JSON.serialize(CustomPlatformDescribeProbe." + method + "()));"
							}
							if analysis := sema.AnalyzeAnonymous(index, source, api); analysis.HasErrors() {
								t.Fatalf("native anonymous accepted; Glade: %v", analysis.Diagnostics)
							}
							program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
							if err != nil {
								t.Fatal(err)
							}
							result, err := base.execute(program)
							if err != nil {
								t.Fatal(err)
							}
							for _, line := range result.Debug {
								if strings.HasPrefix(line, marker) {
									message = line
								}
							}
						}
						_, payload, found := strings.Cut(message, marker)
						var got []string
						if !found || json.Unmarshal([]byte(payload), &got) != nil {
							t.Fatalf("invalid observation: %s", message)
						}
						sort.Strings(got)
						if !reflect.DeepEqual(want, got) {
							t.Fatalf("native %s (%d entries)=%v; Glade (%d entries)=%v", kind, len(want), want, len(got), got)
						}
					})
				}
			}
		})
	}
}

func TestCustomPlatformChildQuerySavedSourceVersions(t *testing.T) {
	const fixture = "testdata/conformance/custom_platform_describe"
	const helper = "CustomPlatformDescribeProbe"
	const method = "queryRows"
	observations := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "source_versions", "org.tsv")) {
		if row["method"] == method {
			api := row["api"]
			if _, duplicate := observations[api]; duplicate {
				t.Fatalf("duplicate native query observation at API %s", api)
			}
			observations[api] = row["observation"]
		}
	}
	if len(observations) != 19 {
		t.Fatalf("got %d native query observations, want all 19 source versions", len(observations))
	}

	// Salesforce deployed all helper/test pairs at once using Metadata API 68.0.
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dest := filepath.Join(root, "force-app/main/default")
	copyTreePlain(t, filepath.Join(fixture, "LinkProbe__c.object-meta.xml"), filepath.Join(dest, "objects/LinkProbe__c/LinkProbe__c.object-meta.xml"))
	var classes []string
	want := map[string]string{}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		observation, ok := observations[api]
		if !ok {
			t.Fatalf("missing native query observation at API %s", api)
		}
		versionedHelper := fmt.Sprintf("%s%d", helper, version)
		for _, name := range []string{helper, helper + "Test"} {
			body, err := os.ReadFile(filepath.Join(fixture, name+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dest, "classes", strings.ReplaceAll(name, helper, versionedHelper)+".cls")
			writeFile(t, path, strings.ReplaceAll(string(body), helper, versionedHelper))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
		}
		class := versionedHelper + "Test"
		classes = append(classes, class)
		want[class] = "Assertion Failed: " + observation
	}

	index := loadTestIndex(t, root)
	report := Run(index, Options{SelectedClasses: classes, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	for _, suite := range report.Suites {
		for _, result := range suite.Cases {
			expected, ok := want[result.ClassName]
			if !ok || result.MethodName != method || result.Status != "fail" || result.Problem == nil ||
				result.Problem.Type != "System.AssertException" || result.Problem.Message != expected {
				t.Errorf("%s.%s: status %s, problem %+v, want System.AssertException %q", result.ClassName, result.MethodName, result.Status, result.Problem, expected)
			}
			delete(want, result.ClassName)
		}
	}
	if len(want) != 0 {
		t.Fatalf("%d saved query tests missing from the report", len(want))
	}
}
