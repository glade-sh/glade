package sema

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestOrchestrationWorkItemSourceVersionNativeConformance(t *testing.T) {
	const classes = "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/project/force-app/main/default/classes"
	files := make(map[string]string)
	for _, file := range []string{"NullCore62.cls", "NullCore67.cls", "NullProbe62_00.cls", "NullProbe67_00.cls"} {
		source, err := os.ReadFile(filepath.Join(classes, file))
		if err != nil {
			t.Fatal(err)
		}
		files[file] = string(source)
	}

	rows := readQualifiedReceiverTSV(t, "../../docs/native-evidence/fixture-companion-deployment/live-deploy.tsv", 9)
	expected := make(map[string][]string)
	for _, row := range rows[1:] {
		api, bundle, name := row[0], row[1], row[4]
		file := name + ".cls"
		if _, found := files[file]; !found || bundle != "apex" {
			continue
		}
		if _, found := expected[api]; !found {
			expected[api] = nil
		}
		if row[7] != "" {
			expected[api] = append(expected[api], fmt.Sprintf("%s:%s:%s %s", file, row[5], row[6], row[7]))
		}
	}
	if len(expected) != 19 || len(expected["53.0"]) != 2 ||
		len(expected["50.0"]) != 14 || len(expected["51.0"]) != 14 || len(expected["52.0"]) != 14 {
		t.Fatalf("missing native rejection or acceptance rows: %v", expected)
	}
	native := readQualifiedReceiverTSV(t, "../apextest/testdata/conformance/nulls_order_orchestration_workitem_parent/org.tsv", 4)
	for _, row := range native[1:] {
		var obs struct {
			CompileError string `json:"compileError"`
		}
		if err := json.Unmarshal([]byte(row[3]), &obs); err != nil {
			t.Fatal(err)
		}
		if obs.CompileError == "" {
			continue
		}
		if !slices.ContainsFunc(expected[row[0]], func(problem string) bool {
			return strings.HasSuffix(problem, " "+obs.CompileError)
		}) {
			t.Errorf("API %s missing orchestration probe compile error %q", row[0], obs.CompileError)
		}
	}
	for _, api := range slices.Sorted(maps.Keys(expected)) {
		t.Run(api, func(t *testing.T) {
			checkWorkItemProblems(t, files, api, expected[api])
		})
	}
}

func TestOrchestrationWorkItemFieldReceiver(t *testing.T) {
	const source = `public class Probe {
		class Holder { public String SObjectType; }
		static Holder FlowOrchestrationWorkItem;
		static String read() { return FlowOrchestrationWorkItem.SObjectType; }
	}`
	const control = "public class Control { static Object read() { return FlowOrchestrationWorkItem.SObjectType; } }"
	checkWorkItemProblems(t, map[string]string{"Probe.cls": source, "Control.cls": control}, "53.0",
		[]string{"Control.cls:1:54 Variable does not exist: FlowOrchestrationWorkItem"})
}

// API 53 Developer scratch deployment, one saved class per expression.
func TestOrchestrationWorkItemTokenPositionsNativeConformance(t *testing.T) {
	const token = "FlowOrchestrationWorkItem.SObjectType"
	const missing = " Variable does not exist: FlowOrchestrationWorkItem"
	files := map[string]string{
		"WorkItemArgs.cls":     "public class WorkItemArgs {\nstatic void take(Object a,Object b) {}\nstatic void check(){ take(" + token + ",\n " + token + "); }\n}\n",
		"WorkItemList.cls":     "public class WorkItemList {\nstatic void check(){ List<Object> tokens = new List<Object>{" + token + ",\n " + token + "}; }\n}\n",
		"WorkItemDescribe.cls": "public class WorkItemDescribe {\nstatic Object read() { return " + token + ".getDescribe(); }\n}\n",
		"WorkItemNew.cls":      "public class WorkItemNew {\nstatic Object read() { return " + token + ".newSObject(); }\n}\n",
		"WorkItemField.cls":    "public class WorkItemField {\nstatic Schema.SObjectType token = " + token + ";\n}\n",
	}
	checkWorkItemProblems(t, files, "53.0", []string{
		"WorkItemArgs.cls:3:27" + missing, "WorkItemArgs.cls:4:2" + missing,
		"WorkItemList.cls:2:61" + missing, "WorkItemList.cls:3:2" + missing,
		"WorkItemDescribe.cls:2:31" + missing + ".SObjectType", "WorkItemNew.cls:2:31" + missing + ".SObjectType",
		"WorkItemField.cls:2:35" + missing,
	})
}

func checkWorkItemProblems(t *testing.T, files map[string]string, api string, want []string) {
	t.Helper()
	var got []string
	for _, item := range analyzeDeclarationProjectWithAPIVersion(t, files, api).Diagnostics {
		if item.Severity != diagnostic.Error {
			continue
		}
		if item.Range == nil {
			t.Fatalf("diagnostic has no range: %+v", item)
		}
		pos := item.Range.Start
		if !item.HasNativeTokenRange {
			pos.Column = 0
		}
		if item.NativePosition != nil {
			pos = *item.NativePosition
		}
		got = append(got, fmt.Sprintf("%s:%d:%d %s", filepath.Base(item.File), pos.Line, pos.Column, item.NativeMessage))
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("compile problems = %v, want %v", got, want)
	}
}
