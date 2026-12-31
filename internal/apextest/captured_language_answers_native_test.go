package apextest

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// capturedAnswerKey names one answer of a capture: a test method, anonymous
// file or refused class, and the label of the line in its message.
type capturedAnswerKey struct{ id, label string }

var capturedRowsMessage = regexp.MustCompile(`(?s)^System\.AssertException: Assertion Failed: ROWS\n(.*)$`)

// capturedAnswers splits an outcome into its labelled lines. An outcome that
// is not a list of lines is one answer without a label.
func capturedAnswers(id, outcome string, into map[capturedAnswerKey]string) {
	m := capturedRowsMessage.FindStringSubmatch(outcome)
	if m == nil {
		into[capturedAnswerKey{id, ""}] = strings.TrimSpace(outcome)
		return
	}
	for line := range strings.SplitSeq(strings.TrimSpace(m[1]), "\n") {
		label, answer, _ := strings.Cut(line, ": ")
		into[capturedAnswerKey{id, label}] = strings.TrimSpace(answer)
	}
}

// capturedAnonymousAnswer runs one anonymous file under the limits of the org.
func capturedAnonymousAnswer(t *testing.T, f *routeRowsFixture, file string) string {
	t.Helper()
	prepared, err := PrepareAnonymousSource(f.anonymousSource(file), f.index, f.api)
	if err != nil {
		return err.Error()
	}
	defer prepared.Close()
	if errs := f.anonymousDiagnosticsIn(prepared.Index, prepared.Body); len(errs) > 0 {
		return routeRowsDiagnosticText(errs[0])
	}
	program, err := vm.CompileAnonymousWithOptions(prepared.Body, vm.CompileOptions{APIVersion: f.api})
	if err != nil {
		return err.Error()
	}
	machine, release := f.rowMachine()
	defer release()
	if err := prepared.RegisterRuntime(machine); err != nil {
		t.Fatal(err)
	}
	machine.SetSOAPExecuteAnonymous(true)
	machine.SetLimitMode(vm.LimitModeStrict)
	if _, err := machine.Execute(program); err != nil {
		return api68RuntimeErrorText(err)
	}
	return ""
}

// compareCapturedAnswers runs the force-app of a capture at every API of its
// org.tsv, with the classes and triggers saved at that API, and compares each
// answer. gaps.tsv lists every answer of Glade that differs, with the exact
// text of both sides: one more, one fewer or another text fails the test.
// An answer that changes from run to run is listed with "by chance: " and the
// texts seen, and is not compared.
var capturedMethodOutcome = regexp.MustCompile(`(?:; )?\b(\w+)=(?:Fail|Pass) ?`)

// The record Id in the message of a DmlException.
var capturedErrorID = regexp.MustCompile(` with id [0-9A-Za-z]{18};`)

// The record Ids and the link in the fault message of a flow.
var (
	capturedFaultIDs = regexp.MustCompile(` these records: [0-9A-Za-z]{18}\.`)
	capturedCallID   = regexp.MustCompile(`in this Api call: [0-9A-Za-z]{15,18}\.`)
	// The record of a refused update, in 15 characters.
	capturedCrossID = regexp.MustCompile(`on cross-reference id: [0-9A-Za-z]{15,18}:`)
	// The number of a Case that keeps its queue.
	capturedCaseNumber = regexp.MustCompile(`the following areas:: Case: [0-9]+`)
	// The internal error of a flow filter, which has another number for each element.
	capturedFilterFault = regexp.MustCompile(`^System\.UnexpectedException: Salesforce System Error: \d+-\d+ \(-690955705\) \(-690955705\)$`)
	capturedLink        = regexp.MustCompile(`href='https:[^']*'`)
)

// capturedObservation is what the assertion of a test method observed. Some captures hold
// the exception around it and some do not, and "ID" can stand for an Id. The rows stay as
// they were captured: both sides of the comparison come through here.
func capturedObservation(outcome string) string {
	observed, ok := strings.CutPrefix(outcome, "System.AssertException: Assertion Failed: OBS ")
	if !ok {
		return capturedFilterFault.ReplaceAllString(outcome, "System.UnexpectedException: internal error")
	}
	observed = capturedErrorID.ReplaceAllString(observed, " with id ID;")
	observed = capturedFaultIDs.ReplaceAllString(observed, " these records: ID.")
	observed = capturedKeyIDs.ReplaceAllString(observed, "external id field: [ID, ID]")
	observed = capturedCallID.ReplaceAllString(observed, "in this Api call: ID.")
	observed = capturedCrossID.ReplaceAllString(observed, "on cross-reference id: ID:")
	observed = capturedCaseNumber.ReplaceAllString(observed, "the following areas:: Case: NUMBER")
	return "OBS " + capturedLink.ReplaceAllString(observed, "href='URL'")
}

// A capture whose metadata stayed at one version while the classes ran at
// each API names that version in metadataAPI.
func compareCapturedAnswers(t *testing.T, name string, metadataAPI ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", name)
	// The package compares every heap reading with a full walk and ends the
	// Apex test where they differ. They do where Glade holds one collection as
	// two (one_collection_many_holders), so the gaps are read without the check.
	// No other test runs beside this one, as it is not parallel itself.
	t.Cleanup(vm.SetHeapFullWalkVerification(false, false))
	type gapKey struct {
		capturedAnswerKey
		api string
	}
	gaps := map[gapKey][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,line,apis,native,glade") {
			row[3], row[4] = capturedObservation(deployCellText.Replace(row[3])), capturedObservation(deployCellText.Replace(row[4]))
			for api := range strings.FieldsSeq(row[2]) {
				gaps[gapKey{capturedAnswerKey{row[0], row[1]}, api}] = [2]string{row[3], row[4]}
			}
		}
	}
	native := map[string]map[capturedAnswerKey]string{}
	refused := map[string]map[string]bool{}
	classes := map[string]string{}
	if cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv")); err == nil {
		for line := range strings.SplitSeq(string(cases), "\n") {
			if row := strings.Split(line, "\t"); len(row) > 2 {
				classes[row[0]] = row[2]
			}
		}
	}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api") {
		id, api, outcome := row[0], row[1], deployCellText.Replace(row[5])
		if native[api] == nil {
			native[api], refused[api] = map[capturedAnswerKey]string{}, map[string]bool{}
		}
		if row[2] == "deploy" {
			refused[api][id] = true
			if strings.Contains(outcome, "Dependent class is invalid") {
				continue // Its cause has a row of its own.
			}
			outcome = "refused" // org.tsv holds the message of Salesforce.
		}
		methods := capturedMethodOutcome.FindAllStringSubmatchIndex(outcome, -1)
		if len(methods) == 0 || methods[0][0] != 0 {
			capturedAnswers(id, capturedObservation(outcome), native[api])
			continue
		}
		// One row of a test class holds each of its methods.
		for i, m := range methods {
			end := len(outcome)
			if i+1 < len(methods) {
				end = methods[i+1][0]
			}
			capturedAnswers(classes[id]+"."+outcome[m[2]:m[3]], capturedObservation(strings.TrimSpace(outcome[m[1]:end])), native[api])
		}
	}
	runConformanceAPIVersions(t, slices.Sorted(maps.Keys(native)), func(t *testing.T, api string) {
		project := func(keep func(class string) bool) *routeRowsFixture {
			root := t.TempDir()
			src := filepath.Join(dir, "force-app")
			err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				base, ext, _ := strings.Cut(entry.Name(), ".")
				if ext == "cls" && !keep(base) {
					return nil
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(dir, path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				if kind := map[string]string{"cls": "ApexClass", "trigger": "ApexTrigger"}[ext]; kind != "" {
					writeFile(t, filepath.Join(root, rel+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			// glade.yml assigns the permission set the capture assigned.
			if config, err := os.ReadFile(filepath.Join(dir, "glade.yml")); err == nil {
				writeFile(t, filepath.Join(root, "glade.yml"), string(config))
			}
			source := api
			if len(metadataAPI) != 0 {
				source = metadataAPI[0]
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+source+`"}`)
			return &routeRowsFixture{t: t, dir: dir, api: api, root: root, index: loadTestIndex(t, root)}
		}
		glade := map[capturedAnswerKey]string{}
		for class := range refused[api] {
			if _, ok := native[api][capturedAnswerKey{class, ""}]; !ok {
				continue
			}
			answer := "class saved"
			for _, d := range project(func(other string) bool { return other == class || !refused[api][other] }).projectErrors() {
				if filepath.Base(d.File) == class+".cls" {
					answer = "refused"
					break
				}
			}
			capturedAnswers(class, answer, glade)
		}
		saved := project(func(class string) bool { return !refused[api][class] })
		for _, d := range saved.projectErrors() {
			t.Errorf("%s %s: Glade refuses what Salesforce saved: %s %s %s", name, api, filepath.Base(d.File), routeRowsDiagnosticPosition(d), routeRowsDiagnosticText(d))
		}
		for _, suite := range Run(saved.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				outcome := ""
				if c.Problem != nil {
					outcome = strings.TrimPrefix(c.Problem.Type+": "+c.Problem.ResultMessage(), ": ")
					// Some captures hold only what the assertion observed, with "ID" for an Id.
					outcome = capturedObservation(outcome)
				}
				capturedAnswers(c.ClassName+"."+c.MethodName, outcome, glade)
			}
		}
		if files, err := os.ReadDir(filepath.Join(dir, "anonymous")); err == nil {
			for _, file := range files {
				outcome := capturedAnonymousAnswer(t, saved, file.Name())
				capturedAnswers(strings.TrimSuffix(file.Name(), ".apex"), outcome, glade)
			}
		}
		keys := maps.Clone(native[api])
		maps.Copy(keys, glade)
		for key := range keys {
			want, asked := native[api][key]
			got, answered := glade[key]
			if !asked {
				want = "(no answer)"
			}
			if !answered {
				got = "(no answer)"
			}
			gap, listed := gaps[gapKey{key, api}]
			switch {
			case listed && strings.HasPrefix(gap[1], "by chance: ") && gap[0] == want:
			case listed && want == got:
				t.Errorf("%s %s %s %s: listed in gaps.tsv and answers like Salesforce: %q", name, key.id, key.label, api, got)
			case listed && gap != [2]string{want, got}, !listed && want != got:
				t.Errorf("NATIVE %s/org.tsv\nDIFFERS\t%s\t%s\t%s\t%s\t%s", name, key.id, key.label, api, strconv.Quote(want), strconv.Quote(got))
			}
		}
	})
}

// The other holders of a list, set or map show each change made through one of
// them: a local, parameter, static, field, property, list element or map value,
// declared as the type itself, Object or Iterable. A job holds a copy.
func TestOneCollectionManyHoldersNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "one_collection_many_holders")
}

// A cast to another key or Set element type fails, and one that works is the
// same collection: values may be seen as a wider type, the element type stays.
func TestCollectionAfterACastNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "collection_after_a_cast")
}

// Which lists and maps of platform objects are live, copied when they are set
// or copied when they are read.
func TestPlatformCollectionGettersNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "platform_collection_getters") })
}

// A job has the state of the moment it was sent, and two holders of one list
// still share it there. A future method in a test runs with the lists of its
// caller. real.tsv has the same jobs outside a test; no test compares it.
func TestJobStateAtEnqueueNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "job_state_at_enqueue")
}

// The inputs of a flow are found by their exact name, variables that are read
// afterwards and the flow itself in any case.
func TestFlowInputsByCaseNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "flow_inputs_by_case")
}

// The exact name counts for inputs of every type.
func TestFlowInputsByCaseTypesNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_inputs_by_case_types") })
}

// A reverse loop starts at the last record. Criteria writes run triggers in Id order.
func TestFlowRecordOrderNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_record_order") })
}

// Keys of a Map and members of a Set never widen: no cast and no instanceof
// takes a Set<Id> for a Set<Object>.
func TestMapKeyInstanceofNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "map_key_instanceof") })
}

// The rows of a chunk choose the execute method: List<Account> where all of
// them are accounts, else List<SObject>. A chunk that no method takes is
// passed over without an error.
func TestBatchTwoExecuteMethodsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "batch_two_execute_methods")
}

// A lookup reads null while its target is in the recycle bin, on deleted and
// on other rows, and has its value again after the undelete. A lookup that
// restricts the delete stops it also where the cascade would delete both.
func TestCascadeDeleteLookupsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "cascade_delete_lookups")
}

// Limits.getHeapSize counts equal literals once, wherever the source has them,
// and every computed, queried or deserialized text for itself.
func TestHeapEqualTextsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "heap_equal_texts")
}

// A finally block runs whatever ends the try or the catch body: an exception
// thrown there or in a called method, return, break or continue. Its own
// exception, return, break or continue replaces the one before. Only an
// exception that can not be caught, a limit or a failed assertion, passes it.
func TestFinallyAfterFailedCatchNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		compareCapturedAnswers(t, "finally_after_failed_catch")
	})
}

// The receiver of a call is evaluated once, also when it throws or is null:
// the exception of its first and only run arrives.
func TestGetterThatThrowsNativeConformance(t *testing.T) {
	compareCapturedAnswers(t, "getter_that_throws")
}
