package apextest

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/vm"
)

const reviewDateWindowFixture = "testdata/conformance/flow_review_date_window"

func TestFlowReviewDateWindowNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(reviewDateWindowFixture, "org.tsv"))
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		statuses := []string{"Draft", "Active"}
		if api == "67.0" {
			statuses = append(statuses, "DecisionOnly")
		}
		for _, status := range statuses {
			t.Run(api+"/"+status, func(t *testing.T) {
				runReviewDateWindow(t, api, status, func(t *testing.T, logs []string, route string) {
					checkReviewDateRows(t, rows, logs, api, status, route)
				})
			})
		}
	}
}

func TestFlowReviewDateWindowBlankCutoff(t *testing.T) {
	const api = "67.0"
	rows := readNativeTSV(t, filepath.Join(reviewDateWindowFixture, "org.tsv"))
	runReviewDateWindow(t, api, "BlankCutoff", func(t *testing.T, logs []string, route string) {
		checkReviewDateRows(t, rows, logs, api, "BlankCutoff", route)
	})
}

func TestFlowReviewDateWindowAssignedCutoff(t *testing.T) {
	const api = "67.0"
	rows := readNativeTSV(t, filepath.Join(reviewDateWindowFixture, "org.tsv"))
	for _, status := range []string{"DirectCutoff", "AssignedCutoff"} {
		t.Run(status, func(t *testing.T) {
			runReviewDateWindow(t, api, status, func(t *testing.T, logs []string, route string) {
				// Both formulas produce the cutoff captured by the DecisionOnly flow.
				checkReviewDateRows(t, rows, logs, api, "DecisionOnly", route)
			})
		})
	}
}

func runReviewDateWindow(t *testing.T, api, status string, check func(*testing.T, []string, string)) {
	t.Helper()
	root := t.TempDir()
	copyTree(t, filepath.Join(reviewDateWindowFixture, "project"), root, api)
	base := filepath.Join(root, "force-app/main/default")
	flow := filepath.Join(base, "flows/Review_Window.flow-meta.xml")
	if status == "DecisionOnly" || status == "BlankCutoff" {
		writeFile(t, flow, readFixtureFile(t, filepath.Join(reviewDateWindowFixture, "DecisionOnly.flow-meta.xml")))
	}
	method := "observe"
	if status == "BlankCutoff" {
		method = "observeBlankCutoff"
		writeFile(t, flow, strings.Replace(readFixtureFile(t, flow), "{!$Flow.CurrentDate} + 365", "{!$Record.CutoffDate__c}", 1))
	}
	if status == "Draft" {
		writeFile(t, flow, strings.Replace(readFixtureFile(t, flow), "<status>Active</status>", "<status>Draft</status>", 1))
	}
	if status == "DirectCutoff" || status == "AssignedCutoff" {
		flowSource := readFixtureFile(t, flow)
		flowSource = strings.Replace(flowSource, "<assignToReference>CutoffDate</assignToReference>", "<assignToReference>$Record.CutoffDate__c</assignToReference>", 1)
		if status == "AssignedCutoff" {
			flowSource = strings.Replace(flowSource, "<rightValue><elementReference>WindowEnd</elementReference>", "<rightValue><elementReference>AssignedWindowEnd</elementReference>", 1)
			flowSource = strings.Replace(flowSource, "<interviewLabel>", "<formulas><name>AssignedWindowEnd</name><dataType>Date</dataType><expression>{!$Record.CutoffDate__c}</expression></formulas><interviewLabel>", 1)
		}
		writeFile(t, flow, flowSource)

		class := filepath.Join(base, "classes/ReviewWindowTest.cls")
		source := readFixtureFile(t, class)
		source = strings.Replace(source, "ReviewDate__c = reference);", "ReviewDate__c = reference, CutoffDate__c = reference);", 1)
		// Each attempted save starts with a blank cutoff in $Record. Verify
		// the Assignment also persists its computed Date on successful saves.
		source = strings.Replace(source, "ReviewDate__c = attempted);", "ReviewDate__c = attempted, CutoffDate__c = null);", 1)
		source = strings.Replace(source, "SELECT ReviewDate__c FROM Account", "SELECT ReviewDate__c, CutoffDate__c FROM Account", 1)
		source = strings.Replace(source, "List<String> errors =",
			"if (result.isSuccess()) System.assertEquals(reference.addDays(365), stored.CutoffDate__c);\n            List<String> errors =", 1)
		writeFile(t, class, source)
	}
	index := loadTestIndex(t, root)
	for _, route := range []string{"istest", "anonymous"} {
		t.Run(route, func(t *testing.T) {
			var logs []string
			if route == "istest" {
				result := Run(index, Options{
					SelectedClasses: []string{"ReviewWindowTest"}, SelectedMethod: method,
					NoDiskCache: true, Parallelism: 1,
					debugSink: func(_, _ string, lines []string) { logs = lines },
				})
				if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 {
					t.Fatalf("expected one case: %+v", result.Summary())
				}
				if c := result.Suites[0].Cases[0]; c.Status != "pass" {
					t.Fatalf("%s: %+v", c.Status, c.Problem)
				}
			} else {
				source := readFixtureFile(t, filepath.Join(base, "classes/ReviewWindowTest.cls"))
				_, body, found := strings.Cut(source, "static void "+method+"() {")
				body, _, closed := strings.Cut(body, "\n    }")
				if !found || !closed {
					t.Fatalf("missing %s method body", method)
				}
				program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				org := orgFromIndex(index)
				org.APIVersion = api
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
				result, err := runner.execute(program)
				if err != nil {
					t.Fatal(err)
				}
				logs = result.Debug
			}
			check(t, logs, route)
		})
	}
}

func checkReviewDateRows(t *testing.T, rows []map[string]string, logs []string, api, status, route string) {
	t.Helper()
	var got []string
	for _, line := range logs {
		if observation, ok := strings.CutPrefix(line, "WINDOW_ROW|"); ok {
			got = append(got, observation)
		}
	}
	if len(got) != 4 {
		t.Fatalf("expected four update results, got %q", got)
	}
	parseDate := func(s string) time.Time {
		day, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}
		return day
	}
	count := 0
	for _, row := range rows {
		if row["api"] != api || row["flow"] != status || row["route"] != route {
			continue
		}
		if count >= len(got) {
			t.Fatal("extra native row")
		}
		fields := strings.SplitN(got[count], "|", 6)
		if len(fields) != 6 {
			t.Fatalf("malformed update result %q", got[count])
		}
		// Replay on the local calendar, preserving each native date's distance
		// from the seed and the complete error code, message and field list.
		seed := parseDate(fields[1])
		nativeSeed := parseDate(row["seed"])
		date := func(column string) string {
			if row[column] == "null" {
				return "null"
			}
			return seed.Add(parseDate(row[column]).Sub(nativeSeed)).Format(time.DateOnly)
		}
		errorText := row["error"]
		if errorText == "-" {
			errorText = ""
		}
		want := strings.Join([]string{row["offset"], fields[1], date("attempted"), row["success"], date("stored"), errorText}, "|")
		if got[count] != want {
			t.Errorf("got %s, want %s", got[count], want)
		}
		count++
	}
	if count != len(got) {
		t.Fatalf("matched %d native rows for %d updates", count, len(got))
	}
}
