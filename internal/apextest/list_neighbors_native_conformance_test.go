package apextest

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

type listNeighborOutcome struct {
	outcome, exceptionType, message string
}

type listNeighborRow struct {
	id, api, route string
	line           int
	want           listNeighborOutcome
}

type listNeighborCase struct {
	body, helpers, ledger string
}

func TestListNeighborsNativeConformanceAPIThrough51(t *testing.T) {
	checkListNeighborsNative(t, apexversion.Range{Until: 52})
}

func TestListNeighborsNativeConformanceAPI52To56(t *testing.T) {
	checkListNeighborsNative(t, apexversion.Range{Since: 52, Until: 57})
}

func TestListNeighborsNativeConformanceAPI57To62(t *testing.T) {
	checkListNeighborsNative(t, apexversion.Range{Since: 57, Until: 63})
}

func TestListNeighborsNativeConformanceAPI63AndLater(t *testing.T) {
	checkListNeighborsNative(t, apexversion.Range{Since: 63})
}

func checkListNeighborsNative(t *testing.T, versions apexversion.Range) {
	t.Helper()
	const dir = "testdata/conformance/g2p_lists"
	const wantCases, wantExisting, wantNew = 103, 207, 4505
	cases := make(map[string]listNeighborCase)
	uncovered := make(map[[3]string]bool)
	for _, row := range readScopeRunnerTSV(t, filepath.Join(dir, "cases.tsv"), []string{"id", "body", "helpers", "ledger_rows", "apis", "routes"}) {
		id := row[0]
		if id == "" || row[1] == "" || row[3] == "" || cases[id].body != "" {
			t.Fatalf("empty or repeated list probe %q", id)
		}
		cases[id] = listNeighborCase{row[1], row[2], row[3]}
		low, high, ok := strings.Cut(row[4], "-")
		first, firstErr := strconv.Atoi(strings.TrimSuffix(low, ".0"))
		last, lastErr := strconv.Atoi(strings.TrimSuffix(high, ".0"))
		if !ok || firstErr != nil || lastErr != nil || first > last || first < 31 || last > 68 ||
			fmt.Sprintf("%d.0-%d.0", first, last) != row[4] {
			t.Fatalf("%s: invalid API range %q", id, row[4])
		}
		for _, route := range strings.Split(row[5], ",") {
			if route != "anonymous" && route != "istest" {
				t.Fatalf("%s: unknown route %q", id, route)
			}
			for major := first; major <= last; major++ {
				key := [3]string{id, fmt.Sprintf("%d.0", major), route}
				if uncovered[key] {
					t.Fatalf("repeated case matrix cell %v", key)
				}
				uncovered[key] = true
			}
		}
	}
	if len(cases) != wantCases || len(uncovered) != wantExisting+wantNew {
		t.Fatalf("case matrix has %d cases and %d route/API cells", len(cases), len(uncovered))
	}
	existing := readScopeRunnerTSV(t, filepath.Join(dir, "existing.tsv"), []string{"ledger_rows", "id", "api", "route", "evidence"})
	if len(existing) != wantExisting {
		t.Fatalf("existing evidence has %d rows, want %d", len(existing), wantExisting)
	}
	for _, row := range existing {
		key := [3]string{row[1], row[2], row[3]}
		if !uncovered[key] || cases[row[1]].ledger != row[0] || row[4] == "" {
			t.Fatalf("invalid or duplicate existing evidence for %v: %q", key, row[4])
		}
		delete(uncovered, key)
	}

	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	header, err := reader.Read()
	if err != nil || !slices.Equal(header, []string{"id", "api", "route", "outcome", "exception_type", "message_json"}) {
		t.Fatalf("invalid native header: %v (%v)", header, err)
	}
	rows := make(map[string][]listNeighborRow)
	newCount := 0
	for {
		fields, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		line, _ := reader.FieldPos(0)
		id, api, route := fields[0], fields[1], fields[2]
		key := [3]string{id, api, route}
		if !uncovered[key] {
			t.Fatalf("invalid native cell %v on line %d", key, line)
		}
		switch fields[3] {
		case "pass", "exception", "compile-error":
		default:
			t.Fatalf("unrecognized native outcome %q on line %d", fields[3], line)
		}
		delete(uncovered, key)
		newCount++
		var message string
		if err := json.Unmarshal([]byte(fields[5]), &message); err != nil {
			t.Fatalf("invalid native message on line %d: %v", line, err)
		}
		want := listNeighborOutcome{fields[3], fields[4], message}
		rows[api] = append(rows[api], listNeighborRow{id, api, route, line, want})
	}
	for key := range uncovered {
		t.Fatalf("missing evidence for %v", key)
	}
	if newCount != wantNew {
		t.Fatalf("new native evidence has %d rows, want %d", newCount, wantNew)
	}
	var apis []string
	for api := range rows {
		apis = append(apis, api)
	}
	slices.Sort(apis)
	for _, api := range apis {
		if !versions.Allows(api) {
			continue
		}
		t.Run(api, func(apiTest *testing.T) {
			// Anonymous rows with the same deployed helper share a linked
			// project. Each execution receives a private org and VM clone.
			projects := make(map[string]*listNeighborAnonymous)
			var savedRows []listNeighborRow
			for _, row := range rows[api] {
				if row.route == "istest" {
					savedRows = append(savedRows, row)
				}
			}
			var saved map[string]listNeighborOutcome
			for _, row := range rows[api] {
				apiTest.Run(row.route+"/"+row.id, func(t *testing.T) {
					t.Logf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", row.id, dir, row.line, row.route, api)
					source := cases[row.id]
					var got listNeighborOutcome
					if row.route == "istest" {
						if saved == nil {
							saved = make(map[string]listNeighborOutcome, len(savedRows))
							listNeighborSaved(t, api, savedRows, cases, saved)
						}
						got = saved[row.id]
					} else {
						classes := make(map[string]string)
						body := source.addHelper(api, classes)
						project := projects[source.helpers]
						if project == nil {
							index := nativeBoundaryIndex(apiTest, api, classes, nil)
							project = &listNeighborAnonymous{index: index}
							if len(classes) != 0 {
								project.deployment, _ = listNeighborDeployment(index)
							}
							projects[source.helpers] = project
						}
						got = project.execute(t, api, body)
					}
					if got != row.want {
						t.Errorf("Glade %+v; native %+v", got, row.want)
					}
				})
			}
		})
	}
}

// Capture gives helper and test classes content-derived names within each API.
func listNeighborClassName(prefix, api, source string) string {
	digest := sha256.Sum256([]byte(source))
	return fmt.Sprintf("%s%s%x", prefix, strings.TrimSuffix(api, ".0"), digest[:8])
}

func (c listNeighborCase) addHelper(api string, classes map[string]string) string {
	if c.helpers == "" {
		return c.body
	}
	name := listNeighborClassName("G2V", api, c.helpers)
	member := strings.ReplaceAll(c.helpers, "G2Helpers", name)
	classes[name] = "public class " + name + " {\n" + member + "\n}"
	return strings.ReplaceAll(c.body, "G2Helpers", name)
}

// A deployment or anonymous compilation reports its primary error to callers.
func listNeighborCompileProblem(diagnostics []diagnostic.Diagnostic) (listNeighborOutcome, bool) {
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error {
			message := d.NativeMessage
			if message == "" {
				message = d.Message
			}
			return listNeighborOutcome{outcome: "compile-error", message: message}, true
		}
	}
	return listNeighborOutcome{}, false
}

func listNeighborDeployment(index typesys.Index) (listNeighborOutcome, bool) {
	if failure, rejected := listNeighborCompileProblem(sema.NativeLifecycleDiagnostics(index, index.Diagnostics)); rejected {
		return failure, true
	}
	return listNeighborCompileProblem(sema.Analyze(index).Diagnostics)
}

// The capture groups saved tests into one class at each API, bisecting a
// rejected deployment until each rejected method has its own diagnostic.
func listNeighborSaved(t *testing.T, api string, rows []listNeighborRow, cases map[string]listNeighborCase, observed map[string]listNeighborOutcome) {
	t.Helper()
	classes := make(map[string]string)
	methods := make([]string, 0, len(rows))
	for _, row := range rows {
		body := cases[row.id].addHelper(api, classes)
		methods = append(methods, "@IsTest static void "+row.id+"() {\n"+body+"\n}")
	}
	members := strings.Join(methods, "\n")
	name := listNeighborClassName("G2T", api, members)
	classes[name] = "@IsTest private class " + name + " {\n" + members + "\n}"
	index := nativeBoundaryIndex(t, api, classes, nil)
	if failure, rejected := listNeighborDeployment(index); rejected {
		if len(rows) == 1 {
			observed[rows[0].id] = failure
			return
		}
		middle := len(rows) / 2
		listNeighborSaved(t, api, rows[:middle], cases, observed)
		listNeighborSaved(t, api, rows[middle:], cases, observed)
		return
	}
	run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(rows) {
		t.Fatalf("saved group of %d methods yielded %+v", len(rows), run.Summary())
	}
	for _, result := range run.Suites[0].Cases {
		if result.ClassName != name || observed[result.MethodName].outcome != "" {
			t.Fatalf("unexpected saved test %s.%s", result.ClassName, result.MethodName)
		}
		observed[result.MethodName] = listNeighborSavedOutcome(t, result)
	}
}

func listNeighborSavedOutcome(t *testing.T, result testreport.Case) listNeighborOutcome {
	t.Helper()
	switch result.Status {
	case testreport.StatusPass:
		return listNeighborOutcome{outcome: "pass"}
	case testreport.StatusFail, testreport.StatusRuntimeError:
		if result.Problem != nil {
			return listNeighborOutcome{"exception", result.Problem.Type, result.Problem.NativeResultMessage()}
		}
	case testreport.StatusCompileError:
		if result.Problem != nil {
			return listNeighborOutcome{outcome: "compile-error", message: result.Problem.Message}
		}
	}
	t.Fatalf("unhandled saved-test status %s, problem %+v", result.Status, result.Problem)
	return listNeighborOutcome{}
}

type listNeighborAnonymous struct {
	index      typesys.Index
	runner     *conformanceRunner
	deployment listNeighborOutcome
}

func (p *listNeighborAnonymous) execute(t *testing.T, api, body string) listNeighborOutcome {
	t.Helper()
	if p.deployment.outcome == "compile-error" {
		return p.deployment
	}
	// The fixture supplies Apex statements. Helper types live in saved
	// classes and are resolved through the project index on both routes.
	if failure, rejected := listNeighborCompileProblem(sema.AnalyzeAnonymous(p.index, body, api).Diagnostics); rejected {
		return failure
	}
	approved := sema.ApprovedAnonymousPrefixStatements(p.index, body, api)
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api, ApprovedPrefixStatements: approved})
	if err != nil {
		message := err.Error()
		var syntax *vm.ApexSyntaxError
		if errors.As(err, &syntax) && syntax.NativeMessage != "" {
			message = syntax.NativeMessage
		}
		return listNeighborOutcome{outcome: "compile-error", message: message}
	}
	if p.runner == nil {
		org := capturedFixtureOrg(t, p.index, api)
		p.runner = newConformanceRunner(t, p.index, conformanceRunnerOptions{Org: &org, LinkProject: true})
	}
	_, err = p.runner.execute(program, func(machine *vm.VM) { machine.SetToolingExecuteAnonymous(true) })
	if err == nil {
		return listNeighborOutcome{outcome: "pass"}
	}
	var fault *vm.RuntimeError
	if !errors.As(err, &fault) {
		t.Fatalf("anonymous execution failed outside Apex: %v", err)
	}
	message := fault.Error()
	if fault.PlatformFault {
		message = fault.ExceptionMessage()
	} else if fault.Type == "System.QueryException" {
		message = fault.Type + ": " + fault.ExceptionMessage()
	}
	if captured, line := fault.CapturedAnonymousFailure(); line > 0 {
		message = captured
	}
	kind, detail, qualified := strings.Cut(message, ": ")
	if !qualified {
		return listNeighborOutcome{outcome: "exception", message: message}
	}
	return listNeighborOutcome{"exception", kind, detail}
}
