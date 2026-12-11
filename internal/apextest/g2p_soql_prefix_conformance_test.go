package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestNativeSOQLPrefixNeighbors(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_prefix"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "ledger,api,route,method,behavior,outcome")
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			project := loadShareMdtProject(t, dir, api)
			observed := map[string]map[string]string{}
			decode := func(route, method, payload string) {
				t.Helper()
				var values map[string]string
				if err := json.Unmarshal([]byte(payload), &values); err != nil || len(values) == 0 {
					t.Fatalf("%s %s returned %q", route, method, payload)
				}
				observed[route+"/"+method] = values
			}
			for _, class := range []string{"S060PrefixTest", "S060CrossTest", "S060NeighborTest", "S060AccessChild"} {
				for method, answer := range project.runTestClass(t, class) {
					_, payload, ok := strings.Cut(answer, "OUT:")
					if !ok {
						t.Fatalf("%s.%s returned %q", class, method, answer)
					}
					decode("istest", method, payload)
				}
			}
			runner := prefixAnonymousRunner(t, project)
			decode("named", "threshold", prefixAnonymousAnswer(t, runner, project, filepath.Join(dir, "named.apex")))
			sources, err := filepath.Glob(filepath.Join(dir, "apex", "*.apex"))
			if err != nil || len(sources) != 5 {
				t.Fatalf("anonymous sources %v: %v", sources, err)
			}
			for _, source := range sources {
				decode("anonymous", strings.TrimSuffix(filepath.Base(source), ".apex"), prefixAnonymousAnswer(t, runner, project, source))
			}
			checked := 0
			for i, row := range rows {
				if row[1] != api {
					continue
				}
				route, method, behavior, want := row[2], row[3], row[4], row[5]
				values := observed[route+"/"+method]
				got, present := values[behavior]
				if !present || got != want {
					t.Errorf("NATIVE %s/%s internal/apextest/%s/org.tsv:%d %s %s: Glade %q present=%t, Salesforce %q", method, behavior, dir, i+2, route, api, got, present, want)
				}
				delete(values, behavior)
				checked++
			}
			if checked != 412 {
				t.Fatalf("%s consumed %d rows", api, checked)
			}
			for source, remaining := range observed {
				if len(remaining) != 0 {
					t.Errorf("%s has %d observations missing from org.tsv", source, len(remaining))
				}
			}
		})
	}
}

// The captured anonymous transactions could see the scratch org's committed
// records. Model the measured cardinalities with unrelated synthetic rows.
// Each call starts a new transaction against the same starting population.
func prefixAnonymousRunner(t *testing.T, project *shareMdtProject) *conformanceRunner {
	t.Helper()
	org := orgFromIndex(project.index)
	org.APIVersion = project.api
	for _, table := range []struct {
		object, field, prefix string
		count                 int
	}{
		{"Account", "Name", "001", 213}, {"Contact", "LastName", "003", 211},
	} {
		storage.EnsureStandardObject(&org, table.object)
		object := org.Objects[table.object]
		for n := len(object.Records); n < table.count; n++ {
			id := storage.ID(fmt.Sprintf("%s9%011d", table.prefix, n))
			object.PutRecord(id, storage.Record{ID: id, Object: table.object, Fields: map[string]storage.Value{
				table.field: storage.StringValue(fmt.Sprintf("S060Unrelated%d", n)),
			}})
		}
		org.Objects[table.object] = object
	}
	return newConformanceRunner(t, project.index, conformanceRunnerOptions{LinkProject: true, Org: &org})
}

func prefixAnonymousAnswer(t *testing.T, runner *conformanceRunner, project *shareMdtProject, file string) string {
	t.Helper()
	source, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	result, err := runAnonymousObservation(t, runner, project.index, string(source), project.api)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range result.Debug {
		if value, ok := strings.CutPrefix(line, "OUT:"); ok {
			return value
		}
	}
	t.Fatalf("missing OUT in %s", file)
	return ""
}

// replayPrefixWindowCapture submits the saved test with the same selector as
// the Salesforce request. The class has one test method, capture.
func replayPrefixWindowCapture(t *testing.T, project *shareMdtProject, method string) map[string]string {
	t.Helper()
	run := Run(project.index, Options{
		SelectedClasses: []string{"OrderFilterPrefixWindowTest"},
		SelectedMethod:  method, NoDiskCache: true, Parallelism: 1,
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("missing saved-test result: %+v", run.Summary())
	}
	result := run.Suites[0].Cases[0]
	if result.MethodName != "capture" || result.Problem == nil {
		t.Fatalf("missing capture assertion at %s", project.api)
	}
	_, payload, ok := strings.Cut(result.Problem.Message, "OUT:")
	if !ok {
		t.Fatalf("missing prefix observations at %s: %s", project.api, result.Problem.Message)
	}
	return filterOrderPrefixWindows(t, payload)
}

func checkPrefixWindowCapture(t *testing.T, dir, api, route string, rows [][]string, observed map[string]string) {
	t.Helper()
	cells := maps.Clone(observed)
	for i, row := range rows {
		if row[0] != api || row[1] != route {
			continue
		}
		behavior := row[2] + "/" + row[3]
		got, present := cells[behavior]
		if !present || got != row[4] {
			t.Errorf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s: Glade %q present=%t, Salesforce %q", behavior, dir, i+2, route, api, got, present, row[4])
		}
		delete(cells, behavior)
	}
	if len(cells) != 0 {
		t.Errorf("extra %s observations at %s: %v", route, api, cells)
	}
}

func TestNativeSOQLPrefixHistoricalRepeat(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_order_repeat"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,route,shape,window,outcome")
	if len(rows) != 60 {
		t.Fatalf("historical repeat has %d rows", len(rows))
	}
	for _, api := range []string{"62.0", "67.0"} {
		project := loadShareMdtProject(t, "testdata/conformance/soql_filter_order", api)
		cells := replayPrefixWindowCapture(t, project, "capture")
		checkPrefixWindowCapture(t, dir, api, "istest", rows, cells)
	}
}

func TestNativeSOQLPrefixPopulationControls(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_population_control"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,route,committed_accounts,committed_contacts,shape,window,outcome")
	// The synthetic method creates all its own data under ordinary @IsTest
	// isolation. Glade's saved-test entry point takes a project index and
	// exposes neither a committed business-data population nor a test launch
	// transport to its planner. Compare that execution with each native run.
	for _, api := range []string{"62.0", "67.0"} {
		project := loadShareMdtProject(t, "testdata/conformance/soql_filter_order", api)
		saved := replayPrefixWindowCapture(t, project, "capture")
		for _, population := range [][]string{{"1", "0"}, {"213", "211"}} {
			launches := []string{"istest-sync"}
			if api == "67.0" {
				launches = append(launches, "istest-async")
			}
			for _, route := range launches {
				t.Run(strings.Join([]string{api, route, population[0]}, "/"), func(t *testing.T) {
					cells := maps.Clone(saved)
					for i, row := range rows {
						if row[0] != api || row[1] != route || row[2] != population[0] || row[3] != population[1] {
							continue
						}
						behavior := row[4] + "/" + row[5]
						got, present := cells[behavior]
						if !present || got != row[6] {
							t.Errorf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s: Glade %q present=%t, Salesforce %q", behavior, dir, i+2, route, api, got, present, row[6])
						}
						delete(cells, behavior)
					}
					if len(cells) != 0 {
						t.Fatalf("missing native observations: %v", cells)
					}
				})
			}
		}
	}
	if len(rows) != 180 {
		t.Fatalf("population and launch controls contain %d rows; want 180", len(rows))
	}
}

func TestNativeSOQLPrefixSubmissionSequence(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_submission_sequence"
	const original = "testdata/conformance/soql_filter_order"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,route,shape,window,outcome")
	if len(rows) != 240 {
		t.Fatalf("submission controls contain %d rows; want 240", len(rows))
	}
	for _, api := range []string{"62.0", "67.0"} {
		project := loadShareMdtProject(t, original, api)
		checkPrefixWindowCapture(t, dir, api, "istest-class", rows, replayPrefixWindowCapture(t, project, ""))
		checkPrefixWindowCapture(t, dir, api, "istest-method", rows, replayPrefixWindowCapture(t, project, "capture"))

		runner := prefixAnonymousRunner(t, project)
		answer := prefixAnonymousAnswer(t, runner, project, filepath.Join(original, "apex", "prefix_windows.apex"))
		checkPrefixWindowCapture(t, dir, api, "anonymous", rows, filterOrderPrefixWindows(t, answer))
		checkPrefixWindowCapture(t, dir, api, "istest-after-anonymous", rows, replayPrefixWindowCapture(t, project, "capture"))
	}
}

func TestNativeSOQLPrefixPriorClassBaseline(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_class_baseline"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,route,shape,window,outcome")
	if len(rows) != 60 {
		t.Fatalf("class baseline contains %d rows; want 60", len(rows))
	}
	for _, api := range []string{"62.0", "67.0"} {
		project := loadShareMdtProject(t, "testdata/conformance/soql_filter_order", api)
		observed := replayPrefixWindowCapture(t, project, "")
		checkPrefixWindowCapture(t, dir, api, "istest", rows, observed)
	}
}

func TestNativeSOQLPrefixPriorRuns(t *testing.T) {
	const dir = "testdata/conformance/g2p_soql_prior_runs"
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "api,route,shape,window,outcome")
	if len(rows) != 150 {
		t.Fatalf("prior launches have %d observations, want 150", len(rows))
	}
	for _, api := range []string{"62.0", "67.0"} {
		project := loadShareMdtProject(t, "testdata/conformance/soql_filter_order", api)
		checkPrefixWindowCapture(t, dir, api, "istest-before", rows, replayPrefixWindowCapture(t, project, ""))
		for _, prior := range []struct{ class, route string }{
			{"OrderFilterOneTest", "istest-after-one"},
			{"OrderFilterTwoTest", "istest-after-two"},
		} {
			if api == "67.0" && prior.class == "OrderFilterTwoTest" {
				// The scratch run ended before returning a prefix result for this submission.
				break
			}
			for repeat := 0; repeat < 3; repeat++ {
				run := Run(project.index, Options{SelectedClasses: []string{prior.class}, Parallelism: 1, NoDiskCache: true})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 18 {
					t.Fatalf("%s prior launch %d: %+v", prior.class, repeat+1, run.Summary())
				}
				for _, c := range run.Suites[0].Cases {
					if c.Problem == nil || !strings.Contains(c.Problem.Message, "ORDER_ROWS|") {
						t.Fatalf("%s.%s failed to report the prior queries", prior.class, c.MethodName)
					}
				}
			}
			checkPrefixWindowCapture(t, dir, api, prior.route, rows, replayPrefixWindowCapture(t, project, ""))
		}
	}
}
