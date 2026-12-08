package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDMLFieldAccessTestResultNativeConformance(t *testing.T) {
	const api = "67.0"
	const message = "Operation failed due to fields being inaccessible on Sobject ValidationParent__c, check errors on Exception or Result!"
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "validation_rule_formula_semantics", "project")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	path := filepath.Join(root, "force-app/main/default/classes/ValidationFieldAccessTest.cls")
	// The API 67 F4 scratch probe reported the ungranted insert without the
	// trailing space returned by the catchable field-access DML exception.
	writeTestFile(t, path, fmt.Sprintf(`
@IsTest private class ValidationFieldAccessTest {
    private static void insertWithoutGrant() {
        insert new List<ValidationParent__c>{
            new ValidationParent__c(Name='Blocked Parent', Gate__c=true),
            new ValidationParent__c(Name='Open Parent', Gate__c=false)
        };
    }
    @IsTest static void unhandledDenial() {
        insertWithoutGrant();
    }
    @IsTest static void caughtDenial() {
        try {
            insertWithoutGrant();
        } catch (DmlException fault) {
            System.assertEquals('%s ', fault.getMessage());
            return;
        }
        System.assert(false, 'Expected a field-access exception');
    }
}
`, message))
	writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	var stdout, stderr bytes.Buffer
	args := []string{"--project", root, "--class", "ValidationFieldAccessTest", "--no-serve", "--no-cache", "--no-progress", "--json"}
	// Keep the CLI command's raw run alongside its JSON output.
	run, err := runTest(context.Background(), args, &stdout, &stderr)
	if err != nil {
		t.Fatalf("glade test --json: %v; stderr=%q stdout=%q", err, stderr.String(), stdout.String())
	}
	var got struct {
		Tests []testreport.Case `json:"tests"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, stdout.String())
	}
	if len(got.Tests) != 2 {
		t.Fatalf("expected two field-access test results: %s", stdout.String())
	}
	wantStatuses := map[string]testreport.Status{
		"caughtDenial":    testreport.StatusPass,
		"unhandledDenial": testreport.StatusFail,
	}
	for _, row := range got.Tests {
		want, ok := wantStatuses[row.MethodName]
		if !ok {
			t.Errorf("unexpected test method %s", row.MethodName)
			continue
		}
		delete(wantStatuses, row.MethodName)
		if row.Status != want {
			t.Errorf("%s: status %s, want %s; problem %+v", row.MethodName, row.Status, want, row.Problem)
		}
		if row.MethodName == "unhandledDenial" {
			if row.Problem == nil || row.Problem.Type != "System.DmlException" {
				t.Errorf("unhandledDenial: expected System.DmlException, got %+v", row.Problem)
			} else if row.Problem.Message != message {
				t.Errorf("unhandledDenial: JSON problem.message = %q, want %q", row.Problem.Message, message)
			}
		}
	}
	if len(run.Suites) != 1 {
		t.Fatalf("expected one field-access suite: %+v", run.Summary())
	}
	rawProblems := make(map[string]*testreport.Problem)
	for _, row := range run.Suites[0].Cases {
		rawProblems[row.MethodName] = row.Problem
	}
	if problem, want := rawProblems["unhandledDenial"], message+" "; problem == nil || problem.Message != want {
		t.Errorf("unhandledDenial: raw problem = %+v, want message %q", problem, want)
	}
}
