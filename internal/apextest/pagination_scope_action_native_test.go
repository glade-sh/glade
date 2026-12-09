package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestScopeOffsetsAndAuraCursorNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_scope_actions"
	t.Cleanup(InvalidateRuntimeCaches)
	cases := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "id,api,route,class,method")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,outcome,observation")
	if len(cases) != 99 || len(rows) != 99 {
		t.Fatalf("expected 99 cases and observations, got %d and %d", len(cases), len(rows))
	}
	type key struct{ id, api, route string }
	inputs := make(map[key][]string)
	for _, c := range cases {
		k := key{c[0], c[1], c[2]}
		if _, exists := inputs[k]; exists {
			t.Fatalf("duplicate input %+v", k)
		}
		inputs[k] = c
	}
	for version := 50; version <= 68; version++ {
		for _, id := range []string{"auracursor", "auracontrol", "aurareject"} {
			k := key{id, fmt.Sprintf("%d.0", version), "aura"}
			if _, ok := inputs[k]; !ok {
				t.Fatalf("missing Aura case %+v", k)
			}
		}
	}
	for _, version := range []int{51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 63, 64, 65, 66} {
		for _, id := range []string{"minesystem", "mineuser", "mineconflict"} {
			k := key{id, fmt.Sprintf("%d.0", version), "istest"}
			if _, ok := inputs[k]; !ok {
				t.Fatalf("missing scope case %+v", k)
			}
		}
	}
	templates := map[string]string{"minesystem": "Scope.cls", "mineuser": "Scope.cls", "mineconflict": "Scope.cls", "auracursor": "CursorAction.cls", "auracontrol": "ScalarAction.cls", "aurareject": "RejectAction.cls"}
	counts := make(map[string]int)
	handles := make(map[string]bool)
	for i, row := range rows {
		k := key{row[0], row[1], row[2]}
		c, ok := inputs[k]
		if !ok {
			t.Fatalf("missing or duplicate native row %+v", k)
		}
		delete(inputs, k)
		counts[k.route]++
		citation := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", k.id, dir, i+2, k.route, k.api)
		t.Run(k.id+"/"+k.api, func(t *testing.T) {
			t.Log(citation)
			template, known := templates[k.id]
			if !known || (template == "Scope.cls") != (k.route == "istest") {
				t.Fatalf("unexpected case %+v", k)
			}
			contents, err := os.ReadFile(filepath.Join(dir, "source", template))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			class, method := c[3], c[4]
			file := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, file, strings.ReplaceAll(string(contents), "G2PCase", class))
			writeFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+k.api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			if k.id == "aurareject" {
				if row[3] != "compile-error" {
					t.Fatalf("expected native compile rejection, got %q", row[3])
				}
				g2pScopeCheckRejection(t, index, row[4])
				return
			}
			if index.HasErrors() {
				t.Fatalf("native compiled, index errors %v", index.Diagnostics)
			}
			if a := sema.Analyze(index); a.HasErrors() {
				t.Fatalf("native compiled, Glade diagnostics %v", a.Diagnostics)
			}
			var outcome, got string
			switch k.route {
			case "istest":
				outcome, got = g2pScopeTestResult(t, index, class, method)
			case "aura":
				outcome, got = g2pScopeActionResult(t, index, class, method)
			default:
				t.Fatalf("invalid route %s", k.route)
			}
			if outcome != row[3] {
				t.Fatalf("native %s, Glade %s", row[3], outcome)
			}
			if outcome == "exception" && k.route == "istest" {
				if got != row[4] {
					t.Fatalf("native exception %q, Glade %q", row[4], got)
				}
				return
			}
			var native, local any
			if json.Unmarshal([]byte(row[4]), &native) != nil || json.Unmarshal([]byte(got), &local) != nil {
				t.Fatal("invalid observation JSON")
			}
			if k.id == "auracursor" && outcome == "observed" {
				object, ok := local.(map[string]any)
				if !ok {
					t.Fatal("cursor action must return an object")
				}
				handle, ok := object["queryId"].(string)
				if !ok || !g2pScopeCursorID.MatchString(handle) {
					t.Fatal("cursor action must return a 15-character alphanumeric queryId")
				}
				if handles[handle] {
					t.Fatal("distinct factory cursors returned the same queryId")
				}
				handles[handle] = true
				object["queryId"] = handle[:3] + "<12-alnum>"
			}
			if !reflect.DeepEqual(native, local) {
				if k.route == "aura" {
					t.Fatal("serialized Aura action differs from the native observation")
				}
				t.Fatalf("native %#v, Glade %#v", native, local)
			}
		})
	}
	if len(inputs) != 0 || counts["istest"] != 42 || counts["aura"] != 57 {
		t.Fatalf("incomplete matrix: remaining %d, routes %v", len(inputs), counts)
	}
}

func g2pScopeCheckRejection(t *testing.T, index typesys.Index, observation string) {
	t.Helper()
	type problem struct {
		Line    int    `json:"line"`
		Column  int    `json:"column"`
		Message string `json:"message"`
	}
	var want, got []problem
	if err := json.Unmarshal([]byte(observation), &want); err != nil || len(want) == 0 {
		t.Fatalf("invalid native compile errors: %q", observation)
	}
	analysis := sema.Analyze(index)
	for _, group := range [][]diagnostic.Diagnostic{index.Diagnostics, analysis.Diagnostics} {
		for _, d := range group {
			if d.Severity != diagnostic.Error {
				continue
			}
			item := problem{Message: d.Message}
			if d.NativeMessage != "" {
				item.Message = d.NativeMessage
			}
			if d.Range != nil {
				item.Line, item.Column = d.Range.Start.Line, d.Range.Start.Column
			}
			if d.NativePosition != nil {
				item.Line, item.Column = d.NativePosition.Line, d.NativePosition.Column
			}
			if d.NativeLine != nil {
				item.Line = *d.NativeLine
			}
			got = append(got, item)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("native diagnostics %+v, Glade diagnostics %+v", want, got)
	}
}

var g2pScopeCursorID = regexp.MustCompile(`^[A-Za-z0-9]{15}$`)

func g2pScopeTestResult(t *testing.T, index typesys.Index, class, method string) (string, string) {
	t.Helper()
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one selected test, got %+v", run.Summary())
	}
	c := run.Suites[0].Cases[0]
	if c.ClassName != class || c.MethodName != method || c.Status != testreport.StatusFail || c.Problem == nil {
		t.Fatalf("unexpected result for %s.%s: %s", class, method, c.Status)
	}
	if raw, ok := strings.CutPrefix(c.Problem.ResultMessage(), "Assertion Failed: G2POBS|"); ok && c.Problem.Type == "System.AssertException" {
		return "observed", raw
	}
	return "exception", c.Problem.Type + ": " + c.Problem.NativeResultMessage()
}

func g2pScopeActionResult(t *testing.T, index typesys.Index, class, method string) (string, string) {
	t.Helper()
	org := orgFromIndex(index)
	machine, err := NewProjectRuntimeForRequest(index)
	if err != nil {
		t.Fatal(err)
	}
	machine.SetOrg(&org)
	action, err := machine.InvokeAuraAction(class, method, nil)
	if err != nil {
		t.Fatal("failed to invoke Aura action")
	}
	value := action.ReturnValue
	outcome := "observed"
	if !action.Success {
		if action.Error == nil {
			t.Fatal("missing Aura exception")
		}
		value = []any{action.Error}
		outcome = "exception"
	}
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal("error encoding Aura response")
	}
	return outcome, string(b)
}
