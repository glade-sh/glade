package apextest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

// flowNullRecordVariableRun copies a captured probe project with its classes
// at the row's API (the flows stay at their committed API, as in the capture's
// per-version class copies) and runs its one @IsTest method.
func flowNullRecordVariableRun(t *testing.T, projectDir, api, testClass string) testreport.Case {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(projectDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(projectDir, path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".cls-meta.xml") {
			source = []byte(strings.ReplaceAll(string(source), "62.0", api))
		}
		writeFile(t, filepath.Join(root, rel), string(source))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native source compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{testClass}, SelectedMethod: "observeMatchesGlade", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected selection: %+v", run.Summary())
	}
	return run.Suites[0].Cases[0]
}

// flowNullRecordVariableObservation decodes the OBS|{...} map that leads an
// assertion message; the text after the map is ignored. A JSON null stays nil.
func flowNullRecordVariableObservation(t *testing.T, cite, message string) map[string]*string {
	t.Helper()
	_, payload, ok := strings.Cut(message, "OBS|")
	var got map[string]*string
	if !ok || json.NewDecoder(strings.NewReader(payload)).Decode(&got) != nil {
		t.Fatalf("%s: invalid observation: %s", cite, message)
	}
	return got
}

func flowNullRecordVariableText(value *string) string {
	if value == nil {
		return "<null>"
	}
	return "\"" + *value + "\""
}

// flowNullRecordVariableRows reads a capture table (id, api, route, compiled,
// success, outcome, ...) and returns each row's line, API, success and outcome.
func flowNullRecordVariableRows(t *testing.T, path string) [][4]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if !strings.HasPrefix(lines[0], "id\tapi\troute\tcompiled\tsuccess\toutcome\t") {
		t.Fatalf("unexpected capture header: %s", lines[0])
	}
	var rows [][4]string
	for index, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) < 6 || fields[2] != "istest" || !strings.EqualFold(fields[3], "true") {
			t.Fatalf("%s:%d is not a compiled @IsTest row", path, index+2)
		}
		rows = append(rows, [4]string{filepath.ToSlash(path) + ":" + strconv.Itoa(index+2), fields[1], fields[4], fields[5]})
	}
	return rows
}

// A null single SObject variable assigned to another SObject variable, or to
// an automatically stored first-record Get Records output, through
// Flow.Interview (dyn) and the Apex Invocable.Action call (inv), with the
// record input passed as an explicit null or omitted. The flows are at API
// 62.0 (WdParentV<v> at flow API <v>); the probe classes at class API
// 50.0-68.0.
//
// routes/org.tsv: WdProbeTest asserts the values Glade returned before this
// change, so every row fails and carries the native observation of all 50
// keys. Each key is compared.
//
// neighbours/org.tsv: FxProbeTest asserts the null result for 14 more cells
// (omitted input through Flow.Interview, a target never assigned, a non-input
// source, a decision or field read after the clear with an explicit null
// through the action). Every row passed natively, so the Glade run must pass.
func TestFlowNullRecordVariableAssignmentNativeConformance(t *testing.T) {
	const directory = "testdata/conformance/flow_lookup_null_assignment"
	routes := flowNullRecordVariableRows(t, filepath.Join(directory, "routes", "org.tsv"))
	if len(routes) != 19 {
		t.Fatalf("routes rows=%d, want 19", len(routes))
	}
	for _, row := range routes {
		cite, api := row[0], row[1]
		t.Run("routes/"+api, func(t *testing.T) {
			want := flowNullRecordVariableObservation(t, cite, row[3])
			if row[2] != "Failed" || len(want) != 50 {
				t.Fatalf("incomplete native row %s", cite)
			}
			result := flowNullRecordVariableRun(t, filepath.Join(directory, "routes", "project"), api, "WdProbeTest")
			if result.Problem == nil || !strings.HasSuffix(result.Problem.Type, "AssertException") {
				// A passing probe means Glade returned the pre-change values
				// the probe asserts, which every native row contradicts.
				t.Fatalf("NATIVE flow-null-record-variable-assignment %s istest %s: native Failed with an observation; Glade problem=%+v", cite, api, result.Problem)
			}
			got := flowNullRecordVariableObservation(t, cite, result.Problem.Message)
			for key, expected := range want {
				actual, present := got[key]
				if !present || flowNullRecordVariableText(actual) != flowNullRecordVariableText(expected) {
					t.Errorf("NATIVE flow-null-record-variable-assignment %s istest %s %s: native=%s; Glade=%s present=%t", cite, api, key, flowNullRecordVariableText(expected), flowNullRecordVariableText(actual), present)
				}
			}
			if len(got) != len(want) {
				t.Errorf("%s: key count=%d, want %d", cite, len(got), len(want))
			}
		})
	}
	neighbours := flowNullRecordVariableRows(t, filepath.Join(directory, "neighbours", "org.tsv"))
	if len(neighbours) != 19 {
		t.Fatalf("neighbours rows=%d, want 19", len(neighbours))
	}
	for _, row := range neighbours {
		cite, api := row[0], row[1]
		t.Run("neighbours/"+api, func(t *testing.T) {
			if row[2] != "Passed" {
				t.Fatalf("native row %s did not pass", cite)
			}
			result := flowNullRecordVariableRun(t, filepath.Join(directory, "neighbours", "project"), api, "FxProbeTest")
			if result.Problem != nil {
				t.Errorf("NATIVE flow-null-record-variable-assignment %s istest %s: native Passed; Glade %s: %s", cite, api, result.Problem.Type, result.Problem.Message)
			}
		})
	}
}

// The same assignments over more sources and routes. QzProbe.observe returns
// 113 cells and every row carries all of them. "NULL" is an Apex null,
// "record" an SObject, "failed" an unsuccessful action result and "EX:<type>"
// a caught exception.
//
//   - outv/<v>/*: copy a Get Records output to an output record variable, then
//     assign a null record variable to it, with the flow at API <v>, 50-68;
//   - intgt/*: the target is an input record the caller passed;
//   - chain/*: the null source was itself assigned from a null variable;
//   - none/*: the null source is a manually stored Get Records output with no
//     match;
//   - typed/*: Flow.Interview.<Name>; bulk/*: one action call with two
//     invocations, a null then a record; trigger/*: a before-insert Apex
//     trigger starts the interview;
//   - afterlit/*, aftercopy/*, decname/dynnull: after a Get Records output is
//     cleared, a literal assignment, a copy of the output to a record
//     variable, and a decision on one of its fields.
//
// Each key ends in the route and input: dyn is createInterview, inv the Apex
// Invocable.Action call, null an explicit null input, omit an omitted one.
//
// Twelve cells are not compared.
//
// The last eleven cells of the probe (decname/dynomit, decname/inv*,
// beforedec/* and beforeread/*) ran after the transaction's 100th Get Records
// query. Their EX:System.FlowException and "failed" values are the query
// limit, not the flows: steps/org.tsv runs the same flows within the limit and
// they complete (TestFlowLookupOutputStepsNativeConformance). Glade does not
// reach that limit here.
//
// none/inv reads NULL natively. Glade's general Invocable.Action gate refuses
// a Get Records that stores into a record variable, so the action fails
// before the flow runs, as on the merge base. That gate is outside this rule;
// none/dyn runs the same flow and is compared.
//
// NATIVE flow-null-record-variable-assignment flow_lookup_null_assignment/shapes/org.tsv:2-20 istest 50.0-68.0
// NATIVE flow-null-record-variable-assignment flow_lookup_null_assignment/shapes/org.tsv:21-39 anonymous 50.0-68.0
func TestFlowNullRecordAssignmentShapesNativeConformance(t *testing.T) {
	const directory = "testdata/conformance/flow_lookup_null_assignment/shapes"
	const notModeled = "none/inv"
	pastQueryLimit := []string{"decname/dynomit", "decname/invnull", "decname/invomit"}
	for _, family := range []string{"beforedec", "beforeread"} {
		for _, route := range []string{"dynnull", "dynomit", "invnull", "invomit"} {
			pastQueryLimit = append(pastQueryLimit, family+"/"+route)
		}
	}
	anonymous, err := os.ReadFile(filepath.Join(directory, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(directory, "org.tsv")
	rows := flowLookupNullCaptureRows(t, path)
	if len(rows) != 38 {
		t.Fatalf("shape rows=%d, want 38", len(rows))
	}
	for _, row := range rows {
		t.Run(row.api+"/"+row.context, func(t *testing.T) {
			if len(row.want) != 113 || row.want["outv/50/dynnull"] != "NULL" || row.want["decname/dynnull"] != "null" {
				t.Fatalf("incomplete native row %s:%d", path, row.line)
			}
			got := flowLookupNullProbe(t, filepath.Join(directory, "project"), row.api, row.context, false, "QzProbeTest", "observeRecordClear", string(anonymous))
			if row.want[notModeled] != "NULL" || got[notModeled] != "failed" {
				t.Fatalf("%s: native=%q Glade=%q; compare the cell once the action gate runs this flow", notModeled, row.want[notModeled], got[notModeled])
			}
			delete(row.want, notModeled)
			delete(got, notModeled)
			for _, key := range pastQueryLimit {
				if value := row.want[key]; value != "EX:System.FlowException" && value != "failed" {
					t.Fatalf("%s:%d %s=%q is not a query-limit failure", path, row.line, key, value)
				}
				delete(row.want, key)
				delete(got, key)
			}
			flowLookupNullCompare(t, fmt.Sprintf("%s:%d %s %s", path, row.line, row.context, row.api), row.want, got)
		})
	}
}

// Decisions and assignments around the clear of a Get Records output, each
// flow at every API 50.0-68.0 and within the query limit. One probe class per
// flow family reports, per route, the result at each flow API as
// "<value>@<apis>", plus the result through Flow.Interview.<Name>:
//
//   - qycopy: a copy of the cleared output to a record variable reads NULL;
//   - qylit: a literal assignment after the clear runs;
//   - qydecname: a decision on a field of the cleared output takes the null
//     outcome;
//   - qybefdec: a decision on the output before the clear takes the default
//     outcome;
//   - qybefread: a field read before the clear returns the field;
//   - qytext and qytextanon: the last three through createInterview and the
//     action, @IsTest and anonymous, reporting any error text. None fails.
//
// Every cell of every row is compared.
//
// NATIVE flow-lookup-null-assignment flow_lookup_null_assignment/steps/org.tsv:2-115 istest 50.0-68.0
// NATIVE flow-lookup-null-assignment flow_lookup_null_assignment/steps/org.tsv:116-134 anonymous 50.0-68.0
func TestFlowLookupOutputStepsNativeConformance(t *testing.T) {
	const directory = "testdata/conformance/flow_lookup_null_assignment/steps"
	anonymous, err := os.ReadFile(filepath.Join(directory, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string][2]string{
		"qycopy": {"QyCopyTest", "observeFlowApis"}, "qylit": {"QyLitTest", "observeFlowApis"},
		"qydecname": {"QyDecNameTest", "observeFlowApis"}, "qybefdec": {"QyBefDecTest", "observeFlowApis"},
		"qybefread": {"QyBefReadTest", "observeFlowApis"}, "qytext": {"QyTextTest", "observeTexts"}, "qytextanon": {},
	}
	path := filepath.Join(directory, "org.tsv")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	rows := flowLookupNullCaptureRows(t, path)
	if len(rows) != 133 || len(lines) != 134 {
		t.Fatalf("step rows=%d lines=%d, want 133 and 134", len(rows), len(lines))
	}
	for index, row := range rows {
		id, _, _ := strings.Cut(lines[index+1], "\t")
		class, known := classes[id]
		if !known || len(row.want) != 6 {
			t.Fatalf("unexpected native row %s:%d", path, row.line)
		}
		t.Run(id+"/"+row.api+"/"+row.context, func(t *testing.T) {
			got := flowLookupNullProbe(t, filepath.Join(directory, "project"), row.api, row.context, false, class[0], class[1], string(anonymous))
			flowLookupNullCompare(t, fmt.Sprintf("%s:%d %s %s", path, row.line, row.context, row.api), row.want, got)
		})
	}
}
