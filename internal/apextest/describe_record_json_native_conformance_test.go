package apextest

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDescribeRecordJSONNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/describe_record_json"
	const runtimeAPI = "68.0" // REST version observed in the native record URLs.
	native := map[string]string{}
	for _, row := range readNativeTSV(t, filepath.Join(fixture, "org.tsv")) {
		key := row["api"] + "/" + row["route"] + "/" + row["projection"]
		if _, duplicate := native[key]; duplicate {
			t.Fatalf("duplicate native row %s", key)
		}
		native[key] = row["observation"]
	}
	apis := nativeAPIs50Through68()
	if want := 4 * len(apis); len(native) != want {
		t.Fatalf("got %d native rows, want %d", len(native), want)
	}
	source := readTestFile(t, filepath.Join(fixture, "probe.apex"))
	for _, api := range apis {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
		class := "DescribeProjection" + strings.TrimSuffix(api, ".0") + "Test"
		path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
		writeFile(t, path, "@IsTest private class "+class+" { @IsTest static void capture() {\n"+source+"\n} }")
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		index := loadTestIndex(t, root)
		for _, route := range []string{"anonymous", "isTest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				var debug []string
				if route == "anonymous" {
					org := orgFromIndex(index)
					org.APIVersion = runtimeAPI
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org})
					result, err := runAnonymousObservation(t, runner, index, source, api)
					if err != nil {
						t.Fatal(err)
					}
					debug = result.Debug
				} else {
					run := Run(index, Options{
						SelectedClasses: []string{class}, SelectedMethod: "capture",
						RuntimeRESTAPIVersion: runtimeAPI, Parallelism: 1, NoDiskCache: true,
						debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
					})
					if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
						t.Fatalf("named run: %+v, %s", summary, firstRunProblem(run))
					}
				}
				if len(debug) != 2 {
					t.Fatalf("got %d debug rows, want 2", len(debug))
				}
				for i, projection := range []string{"withName", "withoutName"} {
					t.Run(projection, func(t *testing.T) {
						got, ok := strings.CutPrefix(debug[i], "PROBE|"+projection+"|")
						if !ok {
							t.Fatalf("unexpected debug row: %s", debug[i])
						}
						compareDescribeRecordJSON(t, got, native[api+"/"+route+"/"+projection])
					})
				}
			})
		}
	}
}

func compareDescribeRecordJSON(t *testing.T, actual, expected string) {
	t.Helper()
	decode := func(source string) map[string]any {
		t.Helper()
		var row map[string]any
		if err := json.Unmarshal([]byte(source), &row); err != nil {
			t.Fatal(err)
		}
		return row
	}
	got, want := decode(actual), decode(expected)
	for _, key := range []string{"raw", "direct", "literal", "reverse", "generator"} {
		gotText, gotOK := got[key].(string)
		wantText, wantOK := want[key].(string)
		if !gotOK || !wantOK || !reflect.DeepEqual(decode(gotText), decode(wantText)) {
			t.Fatalf("%s structure: Glade %v, native %v", key, got[key], want[key])
		}
	}
	// The outer map holds observations. Only the five strings inside it carry
	// JSON member order from the original serializer or generator.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Glade %v\nnative %v", got, want)
	}
}
