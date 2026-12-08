package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestMixedSourceAPINativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_mixed_api"
	const path = dir + "/org.tsv"
	rows := readNativeTSV(t, path)
	if len(rows) != 198 {
		t.Fatalf("expected 198 mixed API and namespace rows, got %d", len(rows))
	}
	type observation struct {
		line   int
		fields map[string]string
	}
	groups := map[string]map[string]observation{}
	for i, row := range rows {
		api, method := row["run_api"], row["case"]
		if groups[api] == nil {
			groups[api] = map[string]observation{}
		}
		if _, duplicate := groups[api][method]; duplicate {
			t.Fatalf("%s:%d duplicate method %s at API %s", path, i+2, method, api)
		}
		groups[api][method] = observation{i + 2, row}
	}
	source := func(file string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for run := 50; run <= 68; run++ {
		api := fmt.Sprintf("%d.0", run)
		t.Run(api, func(t *testing.T) {
			expected := groups[api]
			for _, method := range []string{"dateNull", "dateNullStrict"} {
				row := expected[method].fields
				if row["status"] != "NOT-CAPTURABLE" || row["route"] != "namespaced-istest" || row["message"] == "" {
					t.Fatalf("missing namespace availability at API %s for %s", api, method)
				}
				delete(expected, method)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeComponent := func(name, body, version string) {
				t.Helper()
				if version == "" {
					t.Fatalf("missing metadata version for %s", name)
				}
				folder, kind := "classes", "ApexClass"
				if filepath.Ext(name) == ".trigger" {
					folder, kind = "triggers", "ApexTrigger"
				}
				path := filepath.Join(root, "force-app/main/default", folder, name)
				writeFile(t, path, body)
				writeFile(t, path+"-meta.xml", fmt.Sprintf(`<%[1]s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%[2]s</apiVersion><status>Active</status></%[1]s>`, kind, version))
			}
			helperAPI := expected["savedClass"].fields["helper_api"]
			jobAPI := expected["savedQueueable"].fields["source_api"]
			for _, method := range []string{"savedClass", "savedTrigger", "savedFuture", "savedQueueable"} {
				row := expected[method].fields
				if helperAPI != row["helper_api"] || helperAPI == api || jobAPI == api {
					t.Fatalf("inconsistent version matrix for %s: %v", method, row)
				}
			}
			if expected["savedFuture"].fields["source_api"] != jobAPI || expected["savedClass"].fields["source_api"] != api {
				t.Fatal("inconsistent source versions in saved test and async routes")
			}
			writeComponent("WeekdayFormat.cls", source("WeekdayFormat.cls"), helperAPI)
			writeComponent("WeekdayTrigger.trigger", source("WeekdayTrigger.trigger"), expected["savedTrigger"].fields["source_api"])
			writeComponent("WeekdayJob.cls", source("WeekdayJob.cls"), jobAPI)
			var methods []string
			if run >= 62 {
				scope, method := source("FinalScope.cls.in"), strings.TrimSpace(source("FinalMethod.apex.in"))
				for v := 50; v <= 61; v++ {
					number := strconv.Itoa(v)
					row := expected["single"+number].fields
					if row["source_api"] != number+".0" {
						t.Fatalf("missing single-write row for class API %d", v)
					}
					writeComponent("FinalScope"+number+".cls", strings.ReplaceAll(scope, "VERSION", number), row["source_api"])
					methods = append(methods, strings.ReplaceAll(method, "VERSION", number))
				}
			}
			writeComponent("MixedObserver.cls", strings.Replace(source("MixedObserver.cls.in"), "// FINAL_METHODS", strings.Join(methods, "\n"), 1), api)
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"MixedObserver"}, Parallelism: 1, NoDiskCache: true})
			if len(report.Suites) != 1 {
				t.Fatalf("expected one saved test suite, got %+v", report.Suites)
			}
			for _, result := range report.Suites[0].Cases {
				obs, ok := expected[result.MethodName]
				if !ok {
					t.Fatalf("unexpected saved method %s", result.MethodName)
				}
				row := obs.fields
				citation := fmt.Sprintf("NATIVE %s internal/apextest/%s:%d %s %s", result.MethodName, path, obs.line, row["route"], api)
				if row["status"] != "Fail" || result.Status != testreport.StatusFail || result.Problem == nil {
					t.Errorf("%s expected a native assertion observation, got %+v", citation, result)
				} else if got := result.Problem.Type + ": " + result.Problem.Message; got != row["message"] {
					t.Errorf("%s: native %q; Glade %q", citation, row["message"], got)
				}
				delete(expected, result.MethodName)
			}
			if len(expected) != 0 {
				t.Fatalf("missing saved methods: %v", expected)
			}
		})
	}
}
