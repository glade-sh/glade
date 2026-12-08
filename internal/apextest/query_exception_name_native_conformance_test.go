package apextest

import (
	"bytes"
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

type nativeReportedException struct {
	Type    string `json:"exception_type"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

func nativeReportedExceptionRows(t *testing.T, family string, count int) [][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", family, "tier2", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != count+1 || lines[0] != "id\tapi\troute\tchannel\tentry\tobservation_json" {
		t.Fatalf("unexpected native matrix: %d data rows", len(lines)-1)
	}
	rows := make([][]string, 0, count)
	for _, line := range lines[1:] {
		row := strings.SplitN(line, "\t", 6)
		if len(row) != 6 || row[2] != "istest" {
			t.Fatalf("invalid saved-test row: %s", line)
		}
		rows = append(rows, row)
	}
	return rows
}

func runReportedExceptionMethod(t *testing.T, index typesys.Index, entry string) testreport.Case {
	t.Helper()
	class, method, _ := strings.Cut(entry, ".")
	run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("%s: expected one selected method, got %+v", entry, run.Summary())
	}
	return run.Suites[0].Cases[0]
}

func assertNativeReportedException(t *testing.T, got testreport.Case, observation string) {
	t.Helper()
	var rows []nativeReportedException
	if err := json.Unmarshal([]byte(observation), &rows); err != nil || len(rows) != 1 {
		t.Fatalf("invalid native observation %s: %v", observation, err)
	}
	want := rows[0]
	if string(got.Status) != want.Status || got.Problem == nil || got.Problem.Type != want.Type || got.Problem.Message != want.Message {
		t.Fatalf("native %+v, Glade status %s problem %+v", want, got.Status, got.Problem)
	}
}

func TestQueryExceptionNameNativeConformance(t *testing.T) {
	const source = `@IsTest private class QueryExceptionNameTest {
		@IsTest static void empty() {
			Account row = [SELECT Id FROM Account LIMIT 1];
		}
		@IsTest static void search() {
			Search.query('FIND {unrelated} RETURNING Gl_Obj__c(Id ORDER BY Open__c) WITH USER_MODE');
		}
		@IsTest static void dynamicQuery() {
			Database.query('SELECT Id FROM gl_obj__c');
		}
		@IsTest static void caught() {
			try {
				Account row = [SELECT Id FROM Account LIMIT 1];
				System.assert(false, 'expected query failure');
			} catch (System.QueryException e) {
				System.assertEquals('System.QueryException', e.getTypeName());
				System.assertEquals('List has no rows for assignment to SObject', e.getMessage());
			}
		}
		@IsTest static void custom() {
			throw new ProjectErrors.QueryException('custom query');
		}
	}`
	const controls = `public class ProjectErrors { public class QueryException extends Exception {} }`
	rows := nativeReportedExceptionRows(t, "single_sobject_query_exception", 28)
	for _, api := range []string{"50.0", "58.0", "62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndex(t, api, map[string]string{"QueryExceptionNameTest": source, "ProjectErrors": controls}, nil)
			reports := map[string]testreport.Case{}
			for _, method := range []string{"empty", "search", "dynamicQuery", "caught", "custom"} {
				reports[method] = runReportedExceptionMethod(t, index, "QueryExceptionNameTest."+method)
			}
			for _, row := range rows {
				if row[1] != api {
					continue
				}
				if row[4] == "VersionProbed78253a2abfe.probe" {
					assertNativeReportedException(t, reports["search"], row[5])
					assertNativeReportedException(t, reports["dynamicQuery"], row[5])
				} else {
					assertNativeReportedException(t, reports["empty"], row[5])
				}
			}
			if caught := reports["caught"]; caught.Status != testreport.StatusPass {
				t.Fatalf("caught built-in query exception: %+v", caught.Problem)
			}
			if custom := reports["custom"]; custom.Problem == nil || custom.Problem.Type != "ProjectErrors.QueryException" || custom.Problem.Message != "custom query" {
				t.Fatalf("custom exception report: %+v", custom.Problem)
			}
		})
	}
}

func TestCountQueryDateTimeLexerFailureArtifacts(t *testing.T) {
	const query = "SELECT COUNT() FROM Event WHERE Id IN :recordIds AND StartDateTime = 2025-01-01T00:00:00.xyzZ"
	const nativeMessage = "line 1:89 required (...)+ loop did not match anything at character 'x'"
	const class = "CountQueryDateTimeTest"
	const source = `@IsTest private class CountQueryDateTimeTest {
		@IsTest static void invalidFraction() {
			Set<Id> recordIds = new Set<Id>();
			Database.countQuery('` + query + `');
		}
	}`
	index := nativeBoundaryIndex(t, "67.0", map[string]string{class: source}, nil)
	run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test case, got %+v", run.Summary())
	}
	result := run.Suites[0].Cases[0]
	if result.Problem == nil || result.Problem.Type != "System.QueryException" || result.Problem.Message != nativeMessage {
		t.Fatalf("expected native query exception, got %+v", result.Problem)
	}
	const detail = `generated SOQL "` + query + `"`
	if !strings.Contains(result.Problem.Detail, detail) {
		t.Fatalf("generated query missing from problem detail: %q", result.Problem.Detail)
	}
	want := nativeMessage + " " + result.Problem.Detail

	var annotations bytes.Buffer
	if err := testreport.WriteGitHubAnnotations(&annotations, run); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(annotations.String(), "title=System.QueryException::"+want+"\n") {
		t.Errorf("GitHub annotation missing the native message and generated query: %s", annotations.String())
	}

	var report bytes.Buffer
	if err := testreport.WriteHTML(&report, run, testreport.HTMLReportOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report.String(), html.EscapeString("System.QueryException "+want)) {
		t.Errorf("HTML report missing the native message and generated query: %s", report.String())
	}
}
