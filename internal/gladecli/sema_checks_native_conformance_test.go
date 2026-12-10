package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
)

func TestFieldsPre51DuplicateDiagnosticNativeConformance(t *testing.T) {
	checkSemaNativeRows(t, "fields-pre51-duplicate-diagnostic", 57)
}

func TestImplicitOverrideVisibilityNativeConformance(t *testing.T) {
	checkSemaNativeRows(t, "implicit-override-visibility", 19)
}

func TestPrivateOverrideDiagnosticNativeConformance(t *testing.T) {
	checkSemaNativeRows(t, "private-override-diagnostic", 38)
}

func TestSOQLDepthDuplicateDiagnosticsNativeConformance(t *testing.T) {
	checkSemaNativeRows(t, "soql-depth-duplicate-diagnostics", 19)
}

func TestSOQLDiagnosticColumnNativeConformance(t *testing.T) {
	checkSemaNativeRows(t, "soql-diagnostic-column", 133)
}

type nativeSemaProblem struct {
	Message string
	Line    int
	Column  int
}

func readSemaNativeTSV(t *testing.T, dir, name string) [][]string {
	t.Helper()
	input, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	reader := csv.NewReader(input)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func checkSemaNativeRows(t *testing.T, family string, count int) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	cases := readSemaNativeTSV(t, dir, "cases.tsv")
	dependencyColumn := slices.Index(cases[0], "dependencies")
	sources := make(map[string][]string)
	expected := make(map[string]int)
	for _, row := range cases[1:] {
		files := []string{row[2]}
		if dependencyColumn >= 0 {
			for _, dep := range strings.Fields(row[dependencyColumn]) {
				files = append(files, filepath.Join(filepath.Dir(row[2]), dep))
			}
		}
		sources[row[0]] = files
		apis := strings.Fields(row[len(row)-1])
		if family == "fields-pre51-duplicate-diagnostic" {
			apis = testutil.ApexCaptureAPIs()
		}
		for _, api := range apis {
			captures := 1
			// The API sweep repeated the selected-test captures at 52–68.
			if family == "fields-pre51-duplicate-diagnostic" && row[1] == "istest" && api >= "52.0" {
				captures++
			}
			expected[row[0]+"/"+api] = captures
		}
	}
	rows := readSemaNativeTSV(t, dir, "org.tsv")
	if len(expected) != count || !slices.Equal(rows[0], []string{"id", "api", "route", "observation"}) {
		t.Fatalf("unexpected native matrix: %d cases, %d rows", len(expected), len(rows)-1)
	}
	requireNativeCaptureRows(t, rows[1:], expected, func(row []string) string {
		return row[0] + "/" + row[1]
	})
	for _, row := range rows[1:] {
		id, api, route, observation := row[0], row[1], row[2], []byte(row[3])
		key := id + "/" + api
		t.Run(key, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			for _, file := range sources[id] {
				source, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, "force-app/main/default/classes", filepath.Base(file))
				writeTestFile(t, target, string(source))
				writeTestFile(t, target+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			class := strings.TrimSuffix(filepath.Base(sources[id][0]), ".cls")
			switch route {
			case "istest":
				checkSemaNativeTest(t, root, class, observation)
			case "test-deploy", "metadata-deploy":
				checkSemaNativeCompile(t, root, class, route, observation)
			default:
				t.Fatalf("unknown route %q", route)
			}
		})
	}
}

// requireNativeCaptureRows checks the complete capture matrix, including
// explicitly recorded repeat runs, and returns every row for replay.
func requireNativeCaptureRows[K comparable](t *testing.T, rows [][]string, expected map[K]int, key func([]string) K) map[K][][]string {
	t.Helper()
	indexed := make(map[K][][]string, len(expected))
	for _, row := range rows {
		k := key(row)
		group := indexed[k]
		if len(group) >= expected[k] {
			t.Fatalf("unexpected capture for %v", k)
		}
		if len(group) > 0 && !slices.Equal(group[0], row) {
			t.Fatalf("conflicting repeat capture for %v", k)
		}
		indexed[k] = append(group, row)
	}
	for k, count := range expected {
		if got := len(indexed[k]); got != count {
			t.Fatalf("capture count for %v = %d, want %d", k, got, count)
		}
	}
	return indexed
}

var nativeSemaDiagnosticPrefix = regexp.MustCompile(`(?m)^.*\.cls:([0-9]+):([0-9]+): [A-Z_0-9]+: `)

func checkSemaNativeCompile(t *testing.T, root, class, route string, observation []byte) {
	t.Helper()
	var want struct {
		Success     bool
		Errors      []nativeSemaProblem
		Diagnostics []nativeSemaProblem
		nativeSemaProblem
	}
	if err := json.Unmarshal(observation, &want); err != nil {
		t.Fatal(err)
	}
	if route == "test-deploy" {
		expected := want.Diagnostics
		if want.Message != "" {
			expected = []nativeSemaProblem{want.nativeSemaProblem}
		}
		c := runSemaNativeTest(t, root, class, 1)
		if want.Success || c.Status != testreport.StatusCompileError || c.Problem == nil {
			t.Fatalf("expected selected test to fail during compilation, got %+v", c)
		}
		text := c.Problem.ResultMessage()
		prefixes := nativeSemaDiagnosticPrefix.FindAllStringSubmatchIndex(text, -1)
		var actual []nativeSemaProblem
		for i, prefix := range prefixes {
			line, err := strconv.Atoi(text[prefix[2]:prefix[3]])
			if err != nil {
				t.Fatal(err)
			}
			column, err := strconv.Atoi(text[prefix[4]:prefix[5]])
			if err != nil {
				t.Fatal(err)
			}
			end := len(text)
			if i+1 < len(prefixes) {
				end = prefixes[i+1][0] - 1
			}
			actual = append(actual, nativeSemaProblem{Message: text[prefix[1]:end], Line: line, Column: column})
		}
		if !slices.Equal(actual, expected) {
			t.Fatalf("native diagnostics=%+v, Glade compile problem=%q", expected, text)
		}
		return
	}

	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode compile report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	var actual []nativeSemaProblem
	for _, d := range report.Diagnostics {
		if d.Severity == diagnostic.Error {
			actual = append(actual, nativeSemaProblem{Message: d.Message})
		}
	}
	if (code == 0) != want.Success || !slices.Equal(actual, want.Errors) {
		t.Fatalf("native success=%t diagnostics=%+v, Glade exit=%d diagnostics=%+v", want.Success, want.Errors, code, actual)
	}
}

func runSemaNativeTest(t *testing.T, root, class string, wantExit int) testreport.Case {
	t.Helper()
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"test", "--project", root, "--class", class, "--json",
		"--no-progress", "--read-only", "--no-cache", "--no-serve", "--no-parallel-methods", "--parallelism", "1"}, &out, &stderr)
	var report struct {
		Tests []testreport.Case `json:"tests"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode selected test result: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	if code != wantExit || len(report.Tests) != 1 || report.Tests[0].ClassName != class {
		t.Fatalf("exit=%d, unexpected selected test report: %s\n%s", code, out.String(), stderr.String())
	}
	return report.Tests[0]
}

func checkSemaNativeTest(t *testing.T, root, class string, observation []byte) {
	t.Helper()
	type result struct {
		Exception string            `json:"exception_type"`
		Message   string            `json:"message"`
		Method    string            `json:"method"`
		Status    testreport.Status `json:"status"`
	}
	var want []result
	if err := json.Unmarshal(observation, &want); err != nil || len(want) != 1 {
		t.Fatalf("invalid native test observation %q: %v", observation, err)
	}
	wantExit := 1
	if want[0].Status == testreport.StatusFail {
		wantExit = 100
	}
	c := runSemaNativeTest(t, root, class, wantExit)
	actual := result{Method: c.MethodName, Status: c.Status}
	if c.Problem != nil {
		actual.Exception, actual.Message = c.Problem.Type, c.Problem.ResultMessage()
	}
	if actual != want[0] {
		t.Errorf("native=%+v Glade=%+v", want[0], actual)
	}
}

// The F3 API 59.0 deploy rejects both reads and writes of the named
// AuthProvider fields. The checked-in API 64.0 deploy accepts them.
// Only the rejection and its native message are asserted: the int6 sema path
// reports the enclosing member position, and no checked-in native evidence
// settles the token column that bfr-f3 asserted.
func TestHistoricalAuthProviderFlowDefaultsNativeConformance(t *testing.T) {
	for _, api := range []string{"59.0", "64.0"} {
		for _, field := range []string{"FlowDefaultAccountId", "FlowDefaultProfileId"} {
			for _, operation := range []string{"read", "write"} {
				t.Run(api+"/"+field+"/"+operation, func(t *testing.T) {
					root := t.TempDir()
					writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
						`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
					statement := "Id value=source." + field + ";"
					if operation == "write" {
						statement = "source." + field + "=null;"
					}
					source := "@IsTest private class AuthFlowProbe { @IsTest static void observe() { AuthProvider source=new AuthProvider(); " + statement + " } }"
					class := filepath.Join(root, "force-app/main/default/classes/AuthFlowProbe.cls")
					writeTestFile(t, class, source)
					writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
					var out, stderr bytes.Buffer
					code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
					var report diagnostic.Report
					if err := json.Unmarshal(out.Bytes(), &report); err != nil {
						t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
					}
					var actual []nativeSemaProblem
					for _, d := range report.Diagnostics {
						if d.Severity == diagnostic.Error && d.Range != nil {
							message := d.NativeMessage
							if message == "" {
								message = d.Message
							}
							if i := strings.LastIndex(message, "Variable does not exist: "); i >= 0 {
								message = message[i:]
							}
							actual = append(actual, nativeSemaProblem{Message: message})
						}
					}
					wantCode := 0
					var expected []nativeSemaProblem
					if api == "59.0" {
						wantCode = 1
						expected = []nativeSemaProblem{{Message: "Variable does not exist: " + field}}
					}
					if code != wantCode || !slices.Equal(actual, expected) {
						t.Errorf("native diagnostics=%+v, Glade exit=%d diagnostics=%+v", expected, code, actual)
					}
				})
			}
		}
	}
}

// The F3 ChangeEventFollowup project included this trigger without Parcel__c.
// Native deployment reports the trigger's name position at API 50, 62, 67 and 68.
func TestMissingChangeEventTriggerTargetNativeConformance(t *testing.T) {
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			trigger := filepath.Join(root, "force-app/main/default/triggers/ParcelDescribeObserver.trigger")
			writeTestFile(t, trigger, "trigger ParcelDescribeObserver on Parcel__ChangeEvent (after insert) {}")
			writeTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")

			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode compile report: %v\n%s\n%s", err, out.String(), stderr.String())
			}
			var actual []nativeSemaProblem
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error && d.Range != nil {
					actual = append(actual, nativeSemaProblem{Message: d.Message, Line: d.Range.Start.Line, Column: d.Range.Start.Column})
				}
			}
			expected := []nativeSemaProblem{{Message: "Invalid type: Schema.Parcel__ChangeEvent", Line: 1, Column: 9}}
			if code != 1 || !slices.Equal(actual, expected) {
				t.Fatalf("native diagnostics=%+v, Glade exit=%d diagnostics=%+v", expected, code, actual)
			}
		})
	}
}
