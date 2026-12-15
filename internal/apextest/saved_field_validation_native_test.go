package apextest

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedFieldValidationNativeConformance(t *testing.T) {
	const dir = "testdata/native_conformance/saved_field_validation"
	receipts := map[string][][]string{}
	rows := strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(dir, "authenticated", "org.tsv"))), "\n")
	for _, line := range rows[1:] {
		r := strings.Split(line, "\t")
		if len(r) != 9 {
			t.Fatal("invalid saved-test receipt")
		}
		key := r[1] + "/" + r[0]
		receipts[key] = append(receipts[key], r)
	}
	cases := strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(dir, "cases.tsv"))), "\n")
	if len(cases) != 39 {
		t.Fatalf("got %d case rows, want 38", len(cases)-1)
	}
	for _, line := range cases[1:] {
		c := strings.Split(line, "\t")
		if len(c) != 4 {
			t.Fatal("invalid case row")
		}
		method, api, route := c[0], c[1], c[2]
		key := api + "/" + method
		nativeRows := receipts[key]
		delete(receipts, key)
		t.Run(key, func(t *testing.T) {
			var request struct {
				Tests []struct {
					ClassName   string
					TestMethods []string
				}
			}
			if err := json.Unmarshal([]byte(c[3]), &request); err != nil || len(request.Tests) != 1 || len(request.Tests[0].TestMethods) != 1 || request.Tests[0].TestMethods[0] != method {
				t.Fatal("invalid saved-test request")
			}
			class := request.Tests[0].ClassName
			stem := strings.TrimSuffix(class, strings.TrimSuffix(api, ".0"))
			fixtures := map[string]string{}
			if stem == "LeadDmlProbe" {
				const trigger = "LeadFieldErrors.trigger"
				fixtures["triggers/"+trigger] = readFixtureFile(t, filepath.Join(dir, trigger))
				fixtures["triggers/"+trigger+"-meta.xml"] = "<ApexTrigger><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>"
			}
			source := strings.ReplaceAll(readFixtureFile(t, filepath.Join(dir, stem+".cls")), stem, class)
			idx := contentChildIndex(t, api, fixtures, map[string]string{class: source})
			run := RunCasesContext(context.Background(), idx, Options{SelectedClasses: []string{class}, SelectedMethod: method}, nil)
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || len(nativeRows) != 2 {
				t.Fatal("expected one local result and two native receipts")
			}
			got := run.Suites[0].Cases[0]
			if got.ClassName != class || got.MethodName != method {
				t.Fatalf("unexpected local result for %s.%s", got.ClassName, got.MethodName)
			}
			for i, row := range nativeRows {
				if row[2] != route || row[3] != strconv.Itoa(i+1) || row[5] != "200" || row[6] != "application/json;charset=UTF-8" || row[7] != "" {
					t.Fatal("unexpected Tooling route, repeat, status or headers")
				}
				type result struct{ Name, MethodName, Message, StackTrace string }
				var body struct {
					NumTestsRun, NumFailures int
					Successes, Failures      []result
				}
				if err := json.Unmarshal([]byte(row[8]), &body); err != nil || body.NumTestsRun != 1 || body.NumFailures != len(body.Failures) || len(body.Successes)+len(body.Failures) != 1 {
					t.Fatal("invalid native result")
				}
				if len(body.Failures) == 1 {
					failure := body.Failures[0]
					if failure.Name != class || failure.MethodName != method || got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type+": "+got.Problem.NativeResultMessage() != failure.Message || got.Problem.ApexStackTrace != failure.StackTrace {
						t.Errorf("Glade %s %+v, native %+v", got.Status, got.Problem, failure)
					}
				} else if body.Successes[0].Name != class || body.Successes[0].MethodName != method || got.Status != testreport.StatusPass {
					t.Errorf("Glade %s %+v, native success", got.Status, got.Problem)
				}
			}
		})
	}
	if len(receipts) != 0 {
		t.Fatal("unused native receipts")
	}
}
