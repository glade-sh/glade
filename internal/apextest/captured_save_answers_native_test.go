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

// saveAnswerKey names one answer of a capture: a test method, anonymous
// file or refused class, and the label of the line in its message.
type saveAnswerKey struct{ id, label string }

var saveRowsMessage = regexp.MustCompile(`(?s)^System\.AssertException: Assertion Failed: ROWS\n(.*)$`)

// saveOwnVersion marks a class that keeps a version of its own, for example
// SaveV62.
var saveOwnVersion = regexp.MustCompile(`V(\d\d)$`)

// saveErrorNumber is the changing number of an internal error; org.tsv leaves
// it out.
var saveErrorNumber = regexp.MustCompile(`(Internal Salesforce Error): [\d-]+(?: \([-\d]+\))+`)

// saveAnswers splits an outcome into its labelled lines. An outcome that
// is not a list of lines is one answer without a label.
func saveAnswers(id, outcome string, into map[saveAnswerKey]string) {
	outcome = saveErrorNumber.ReplaceAllString(outcome, "$1")
	m := saveRowsMessage.FindStringSubmatch(outcome)
	if m == nil {
		into[saveAnswerKey{id, ""}] = strings.TrimSpace(outcome)
		return
	}
	for line := range strings.SplitSeq(strings.TrimSpace(m[1]), "\n") {
		label, answer, _ := strings.Cut(line, ": ")
		into[saveAnswerKey{id, label}] = strings.TrimSpace(answer)
	}
}

// saveAnonymousAnswer runs one anonymous file under the limits of the org.
func saveAnonymousAnswer(t *testing.T, f *routeRowsFixture, file string) string {
	t.Helper()
	source := f.anonymousSource(file)
	if errs := f.anonymousDiagnostics(source); len(errs) > 0 {
		return routeRowsDiagnosticText(errs[0])
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api})
	if err != nil {
		return err.Error()
	}
	machine, release := f.rowMachine()
	defer release()
	machine.SetSOAPExecuteAnonymous(true)
	machine.SetLimitMode(vm.LimitModeStrict)
	if _, err := machine.Execute(program); err != nil {
		// An error of Glade itself has no namespace in a test result either.
		return strings.Replace(api68RuntimeErrorText(err), "System.RuntimeError: ", "RuntimeError: ", 1)
	}
	return ""
}

// compareSaveAnswers runs the force-app of a capture at every API of its
// org.tsv, with the classes and triggers saved at that API, and compares each
// answer. gaps.tsv lists every answer of Glade that differs, with the exact
// text of both sides: one more, one fewer or another text fails the test.
// An answer that changes from run to run is listed with "by chance: " and the
// texts seen, and is not compared.
func compareSaveAnswers(t *testing.T, name string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", name)
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api")
	compareSaveRows(t, name, rows, saveReplay{})
}

type saveReplay struct {
	phases    map[string]*savePhase
	normalize func(api, id, outcome string) string
}

// Phase captures can deploy just one of several test classes and install
// another class through Tooling at a version independent of the phase.
type savePhase struct {
	tests      map[string]string
	triggerAPI string
	classes    map[string]saveInstalledClass
}

type saveInstalledClass struct{ source, api string }

func compareSaveRows(t *testing.T, name string, rows [][]string, replay saveReplay) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", name)
	// The package compares every heap reading with a full walk and ends the
	// Apex test where they differ, so the gaps are read without that check.
	// No other test runs beside this one, as it is not parallel itself.
	switch name {
	case "record_cycle_clones", "write_through_missing_parent", "shared_parent_records",
		"heap_inside_trigger", "trigger_heap_calls_writes", "trigger_heap_contexts", "mixed_version_trigger_heap":
		// Keep the package's full-walk verification.
	default:
		t.Cleanup(vm.SetHeapFullWalkVerification(false, false))
	}
	type gapKey struct {
		saveAnswerKey
		api string
	}
	gaps := map[gapKey][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,line,apis,native,glade") {
			row[3], row[4] = deployCellText.Replace(row[3]), deployCellText.Replace(row[4])
			for api := range strings.FieldsSeq(row[2]) {
				gaps[gapKey{saveAnswerKey{row[0], row[1]}, api}] = [2]string{row[3], row[4]}
			}
		}
	}
	native := map[string]map[saveAnswerKey]string{}
	refused := map[string]map[string]bool{}
	for _, row := range rows {
		id, api, outcome := row[0], row[1], deployCellText.Replace(row[5])
		if native[api] == nil {
			native[api], refused[api] = map[saveAnswerKey]string{}, map[string]bool{}
		}
		if row[2] == "deploy" {
			refused[api][id] = true
			if strings.Contains(outcome, "Dependent class is invalid") {
				continue // Its cause has a row of its own.
			}
			outcome = "refused" // org.tsv holds the message of Salesforce.
		}
		// A class that Salesforce saves and Glade refuses is left out of the run.
		class, _, _ := strings.Cut(id, ".")
		if gap := gaps[gapKey{saveAnswerKey{class, ""}, api}]; gap[0] == "class saved" {
			refused[api][class] = true
			id, outcome = class, gap[0]
		}
		saveAnswers(id, outcome, native[api])
	}
	runConformanceAPIVersions(t, slices.Sorted(maps.Keys(native)), func(t *testing.T, api string) {
		phase := replay.phases[api]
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
				if phase != nil && (ext == "cls" || ext == "cls-meta.xml") && phase.tests[base] == "" {
					for _, other := range replay.phases {
						if other.tests[base] != "" {
							return nil // This test was deployed only in another phase.
						}
					}
				}
				body, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				// Phase captures include template sidecars. Keep the API
				// written beside the source below instead of its placeholder.
				if (ext == "cls-meta.xml" || ext == "trigger-meta.xml") && strings.Contains(string(body), "<apiVersion>__API__</apiVersion>") {
					return nil
				}
				rel, err := filepath.Rel(dir, path)
				if err != nil {
					return err
				}
				writeFile(t, filepath.Join(root, rel), string(body))
				version := api
				if m := saveOwnVersion.FindStringSubmatch(base); m != nil {
					version = m[1] + ".0"
				}
				if phase != nil {
					if ext == "trigger" {
						version = phase.triggerAPI
					} else if ext == "cls" && phase.tests[base] != "" {
						version = phase.tests[base]
					}
				}
				if kind := map[string]string{"cls": "ApexClass", "trigger": "ApexTrigger"}[ext]; kind != "" {
					writeFile(t, filepath.Join(root, rel+"-meta.xml"), `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+version+`</apiVersion><status>Active</status></`+kind+`>`)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if phase != nil {
				for class, installed := range phase.classes {
					path := filepath.Join(root, "force-app", "main", "default", "classes", class+".cls")
					writeFile(t, path, installed.source)
					writeFile(t, path+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+installed.api+`</apiVersion><status>Active</status></ApexClass>`)
				}
			}
			// glade.yml assigns the permission set the capture assigned.
			if config, err := os.ReadFile(filepath.Join(dir, "glade.yml")); err == nil {
				writeFile(t, filepath.Join(root, "glade.yml"), string(config))
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			return &routeRowsFixture{t: t, dir: dir, api: api, root: root, index: loadTestIndex(t, root)}
		}
		glade := map[saveAnswerKey]string{}
		for class := range refused[api] {
			if _, ok := native[api][saveAnswerKey{class, ""}]; !ok {
				continue
			}
			answer := "class saved"
			for _, d := range project(func(other string) bool { return other == class || !refused[api][other] }).projectErrors() {
				if filepath.Base(d.File) == class+".cls" {
					answer = "refused"
					break
				}
			}
			saveAnswers(class, answer, glade)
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
				}
				id := c.ClassName + "." + c.MethodName
				if replay.normalize != nil {
					outcome = replay.normalize(api, id, outcome)
				}
				saveAnswers(id, outcome, glade)
			}
		}
		if files, err := os.ReadDir(filepath.Join(dir, "anonymous")); err == nil {
			for _, file := range files {
				outcome := saveAnonymousAnswer(t, saved, file.Name())
				saveAnswers(strings.TrimSuffix(file.Name(), ".apex"), outcome, glade)
			}
		}
		// A test that ends without its rows is one gap, not one for each row.
		for key := range maps.Clone(glade) {
			whole := saveAnswerKey{key.id, ""}
			if _, ok := native[api][whole]; key.label != "" || ok {
				continue
			}
			for asked, answer := range native[api] {
				if asked.id == key.id && asked != whole {
					glade[asked] = answer
					native[api][whole] = "(rows)"
				}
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

// A save works with the records as they were when it began. What a trigger
// writes meanwhile to a record, a list or a static of the caller stays there
// and is not saved.
func TestTriggerWritesToSavedListNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "trigger_writes_to_saved_list") })
}

// A deep clone copies every record it reaches once and keeps who names whom, so
// a ring closes at the copy. A list or map copies each element for itself.
func TestRecordCycleClonesNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "record_cycle_clones") })
}

// The receiver is read before the arguments and checked for null after them.
// An assignment runs the value before the target, a compound one the target
// first and once.
func TestReceiverThenArgumentNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "receiver_then_argument")
}

// A parent that a record does not have reads as null and throws a null pointer
// on a write. A queried record that did not select it throws the exception for
// a field that was not queried, for both.
func TestWriteThroughMissingParentNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "write_through_missing_parent") })
}

// Rows of one query that name the same parent share one record of it, and a
// shallow clone shares the parent of the original.
func TestSharedParentRecordsNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "shared_parent_records") })
}

// Salesforce never loads a parent by itself: on a trigger record and on one that
// was saved it reads null.
func TestParentOfUnqueriedRecordNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "parent_of_unqueried_record")
}

// An insert in user mode, the default from API 67 on, refuses a parent record
// that is no external reference. One in system mode, an update and an upsert
// ignore it.
func TestInsertWithWholeParentNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "insert_with_whole_parent")
}

// A describe result hands out its own lists. A later describe has new ones, but
// for referenceTo, which keeps a change while the class runs.
func TestDescribeListsByNameNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "describe_lists_by_name")
}

// A runAs block keeps the rights on all fields of an object from the first
// describe of one of them.
func TestRunAsFieldDescribesNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "runas_field_describes")
}

// Delete and undelete call a trigger once. The other statements cut the list
// into chunks of 200, and an upsert sends the new records of a chunk first.
func TestTriggerCallsByStatementNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "trigger_calls_by_statement")
}

// Without Test.stopTest a job that another job sent does not run, unless a batch
// sent it. logs.tsv holds what ran; no test compares it.
func TestJobsAfterTheTestMethodNativeConformance(t *testing.T) {
	compareSaveAnswers(t, "jobs_after_the_test_method")
}

// A class name in a method means the class, whatever a subclass declares.
// coverage.tsv holds the covered lines; no test compares it.
func TestClassNameAndSubclassMemberNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "class_name_and_subclass_member") })
}

// A list held as an Object is never cast to a record. Only a query and a child
// list by its name become one, where the source says so.
func TestChildListCastToRecordNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareSaveAnswers(t, "child_list_cast_to_record") })
}
