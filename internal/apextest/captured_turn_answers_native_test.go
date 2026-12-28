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

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

// turnAnswerKey names one answer of a capture: a test method, anonymous
// file or refused class, and the label of the line in its message.
type turnAnswerKey struct{ id, label string }

var turnRowsMessage = regexp.MustCompile(`(?s)^System\.AssertException: Assertion Failed: ROWS\n(.*)$`)

// turnErrorNumber is the changing number of an internal error; org.tsv leaves
// it out.
var turnErrorNumber = regexp.MustCompile(`(Internal Salesforce Error|Salesforce System Error): [\d-]+(?: \([-\d]+\))+`)

// turnAnswers splits an outcome into its labelled lines. An outcome that
// is not a list of lines is one answer without a label.
func turnAnswers(id, outcome string, into map[turnAnswerKey]string) {
	outcome = turnErrorNumber.ReplaceAllString(outcome, "$1")
	m := turnRowsMessage.FindStringSubmatch(outcome)
	if m == nil {
		into[turnAnswerKey{id, ""}] = strings.TrimSpace(outcome)
		return
	}
	for line := range strings.SplitSeq(strings.TrimSpace(m[1]), "\n") {
		label, answer, _ := strings.Cut(line, ": ")
		into[turnAnswerKey{id, label}] = strings.TrimSpace(answer)
	}
}

// turnAnonymousAnswer runs one anonymous file under the limits of the org.
func turnAnonymousAnswer(t *testing.T, f *routeRowsFixture, file string) string {
	t.Helper()
	source := f.anonymousSource(file)
	if errs := f.anonymousDiagnostics(source); len(errs) > 0 {
		return routeRowsDiagnosticText(errs[0])
	}
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api, ApprovedPrefixStatements: sema.ApprovedAnonymousPrefixStatements(f.index, source, f.api)})
	if err != nil {
		return err.Error()
	}
	machine, release := f.rowMachine()
	defer release()
	machine.SetSOAPExecuteAnonymous(true)
	machine.SetLimitMode(vm.LimitModeStrict)
	if _, err := machine.Execute(program); err != nil {
		return api68RuntimeErrorText(err)
	}
	return ""
}

// withoutTestMethod takes one test method out of a class of a capture.
func withoutTestMethod(source, method string) string {
	start := strings.Index(source, "    @IsTest\n    static void "+method+"() {\n")
	if start < 0 {
		return source
	}
	end := strings.Index(source[start:], "\n    }\n")
	return source[:start] + source[start+end+len("\n    }\n"):]
}

// turnRows accepts the original table or a capture with independent runs.
// Keep one answer per method and API only if every requested run agrees.
func turnRows(t *testing.T, dir string, runs []string) [][]string {
	t.Helper()
	const header = "id,api,route,compiled,success,outcome,class_api,trigger_api"
	path := filepath.Join(dir, "org.tsv")
	if len(runs) == 0 {
		return readReleaseGateTSV(t, path, header)
	}
	answers := make(map[[2]string][]string)
	seen := make(map[[3]string]bool)
	for _, row := range readReleaseGateTSV(t, path, header+",residue,run") {
		key, run := [2]string{row[0], row[1]}, [3]string{row[0], row[1], row[9]}
		if seen[run] || !slices.Contains(runs, row[9]) {
			t.Fatalf("%s: duplicate or unexpected run %v", path, run)
		}
		seen[run] = true
		if prev := answers[key]; prev != nil && !slices.Equal(prev[:9], row[:9]) {
			t.Fatalf("%s: runs disagree: %v and %v", path, prev, row)
		}
		answers[key] = row
	}
	if len(seen) != len(answers)*len(runs) {
		t.Fatalf("%s: incomplete runs: got %d rows for %d answers and runs %v", path, len(seen), len(answers), runs)
	}
	return slices.Collect(maps.Values(answers))
}

// compareTurnAnswers runs the force-app of a capture at every API of its
// org.tsv, with the classes and triggers saved at that API, and compares each
// answer. gaps.tsv lists every answer of Glade that differs, with the exact
// text of both sides: one more, one fewer or another text fails the test.
// A class that only Glade refuses is one gap, "class saved" and "refused".
// A test that ends the process of Glade is listed as "the process ends" and
// not run.
// An answer that changes from run to run is listed with "by chance: " and the
// texts seen, and is not compared.
func compareTurnAnswers(t *testing.T, name string, runs ...string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", name)
	// The package compares every heap reading with a full walk and ends the
	// Apex test where they differ, so the gaps are read without that check.
	// No other test runs beside this one, as it is not parallel itself.
	t.Cleanup(vm.SetHeapFullWalkVerification(false, false))
	type gapKey struct {
		turnAnswerKey
		api string
	}
	gaps := map[gapKey][2]string{}
	if _, err := os.Stat(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "gaps.tsv"), "id,line,apis,native,glade") {
			row[3], row[4] = deployCellText.Replace(row[3]), deployCellText.Replace(row[4])
			for api := range strings.FieldsSeq(row[2]) {
				gaps[gapKey{turnAnswerKey{row[0], row[1]}, api}] = [2]string{row[3], row[4]}
			}
		}
	}
	native := map[string]map[turnAnswerKey]string{}
	refused := map[string]map[string]bool{}
	for _, row := range turnRows(t, dir, runs) {
		id, api, outcome := row[0], row[1], deployCellText.Replace(row[5])
		if native[api] == nil {
			native[api], refused[api] = map[turnAnswerKey]string{}, map[string]bool{}
		}
		if row[2] == "deploy" {
			refused[api][id] = true
			if strings.Contains(outcome, "Dependent class is invalid") {
				continue // Its cause has a row of its own.
			}
			outcome = "refused" // org.tsv holds the message of Salesforce.
		}
		turnAnswers(id, outcome, native[api])
	}
	for key := range gaps {
		if native[key.api] == nil {
			t.Errorf("%s: gap for unknown API %s: %s %s", name, key.api, key.id, key.label)
		}
	}
	runConformanceAPIVersions(t, slices.Sorted(maps.Keys(native)), func(t *testing.T, api string) {
		// What ends the whole process of Glade is listed and not run.
		ends := map[string]bool{}
		for key, gap := range gaps {
			if key.api == api && gap[1] == "the process ends" {
				ends[key.id] = true
			}
		}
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
				for id := range ends {
					if class, method, ok := strings.Cut(id, "."); ok && class == base && ext == "cls" {
						body = []byte(withoutTestMethod(string(body), method))
					}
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
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			return &routeRowsFixture{t: t, dir: dir, api: api, root: root, index: loadTestIndex(t, root)}
		}
		glade := map[turnAnswerKey]string{}
		for class := range refused[api] {
			if _, ok := native[api][turnAnswerKey{class, ""}]; !ok {
				continue
			}
			answer := "class saved"
			for _, d := range project(func(other string) bool { return other == class || !refused[api][other] }).projectErrors() {
				if filepath.Base(d.File) == class+".cls" {
					answer = "refused"
					break
				}
			}
			turnAnswers(class, answer, glade)
		}
		saved := project(func(class string) bool { return !refused[api][class] })
		gladeRefuses := map[string]bool{}
		for _, d := range saved.projectErrors() {
			class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
			if _, listed := gaps[gapKey{turnAnswerKey{class, ""}, api}]; !listed {
				t.Errorf("%s %s: Glade refuses what Salesforce saved: %s %s %s", name, api, filepath.Base(d.File), routeRowsDiagnosticPosition(d), routeRowsDiagnosticText(d))
			}
			gladeRefuses[class] = true
		}
		if len(gladeRefuses) > 0 {
			// A listed class runs in neither; the others run without it.
			for class := range gladeRefuses {
				maps.DeleteFunc(native[api], func(key turnAnswerKey, _ string) bool { return strings.HasPrefix(key.id, class+".") })
				native[api][turnAnswerKey{class, ""}] = "class saved"
				glade[turnAnswerKey{class, ""}] = "refused"
			}
			saved = project(func(class string) bool { return !refused[api][class] && !gladeRefuses[class] })
		}
		for _, suite := range Run(saved.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
			for _, c := range suite.Cases {
				outcome := ""
				if c.Problem != nil {
					outcome = strings.TrimPrefix(c.Problem.Type+": "+c.Problem.ResultMessage(), ": ")
				}
				if text := []rune(outcome); len(text) > 4000 {
					outcome = string(text[:4000]) // So does the test result of an org.
				}
				turnAnswers(c.ClassName+"."+c.MethodName, outcome, glade)
			}
		}
		if files, err := os.ReadDir(filepath.Join(dir, "anonymous")); err == nil {
			for _, file := range files {
				if id := strings.TrimSuffix(file.Name(), ".apex"); !ends[id] {
					turnAnswers(id, turnAnonymousAnswer(t, saved, file.Name()), glade)
				}
			}
		}
		for id := range ends {
			glade[turnAnswerKey{id, ""}] = "the process ends"
		}
		// A test that ends without its rows is one gap, not one for each row.
		for key := range maps.Clone(glade) {
			whole := turnAnswerKey{key.id, ""}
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
		// A whole-method gap must disappear when labelled answers return.
		for key := range gaps {
			if key.api == api {
				keys[key.turnAnswerKey] = ""
			}
		}
		for key := range keys {
			want, asked := native[api][key]
			got, answered := glade[key]
			if !asked {
				want = "(no answer)"
			}
			if !answered {
				got = "(no answer)"
			}
			if name == "parents_and_totals_rows" && strings.HasPrefix(key.id, "TprDelT.") &&
				!slices.Equal(deleteOutcomes(want), deleteOutcomes(got)) {
				t.Errorf("%s %s: delete results or stored rows differ from the capture", key.id, api)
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

// Check the outcomes independently of trigger timing. The complete
// message, including every trigger line, still has to match above.
func deleteOutcomes(message string) []string {
	return slices.DeleteFunc(strings.Split(message, "\n"), func(line string) bool {
		return strings.HasPrefix(line, "parent before ") || strings.HasPrefix(line, "parent after ") ||
			strings.HasPrefix(line, "child before ") || strings.HasPrefix(line, "child after ")
	})
}

// Each read of a child list gives a new list with the same rows. A change to
// the list stays there, a change to a row is seen in the record.
func TestChildListChangesNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareTurnAnswers(t, "child_list_changes") })
}

// Salesforce never loads the children of a record that no query asked for.
func TestChildrenNotQueriedNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareTurnAnswers(t, "children_not_queried") })
}

// A collection refuses what its own type does not hold, also when it is seen
// through a wider one, and a cast to a map of another object is refused.
func TestCollectionsSeenThroughAnotherTypeNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "collections_seen_through_another_type")
}

// The declared type of the place an object is read from chooses the overload,
// also after the object was written through a variable of its base class.
func TestDeclaredTypeAfterAWriteNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "declared_type_after_a_write")
}

// An inherited method counts the static of its class, also where a subclass has
// an instance field of the same name.
func TestStaticWithTheNameOfASubclassFieldNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "static_with_the_name_of_a_subclass_field")
}

// What leads to a receiver runs before the arguments, and a null on that way
// throws before they run. What leads to the target of an assignment runs after
// the value, and in a compound assignment before it.
func TestNullOnTheWayNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "null_on_the_way")
}

// A getter in a query, in a search or before addError runs once, and its
// exception arrives as it is.
func TestGetterInAQueryNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "getter_in_a_query")
}

// A list of up to six elements is sorted as it was at the start. A longer one
// is sorted in place, and the test ends when the comparator makes it shorter.
func TestSortThatChangesTheListNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "sort_that_changes_the_list")
}

// ++, -- and a compound assignment read the names that end the target again for
// the write. What a call, an index, parentheses or a cast gave is kept.
func TestGetterBeforeAChangedFieldNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareTurnAnswers(t, "getter_before_a_changed_field") })
}

// ++ and -- change the element of any list, and what leads to it runs once.
func TestIncrementOfAListElementNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareTurnAnswers(t, "increment_of_a_list_element") })
}

// An element has the type that its list was declared with where it is read.
func TestElementThroughAWiderNameNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "element_through_a_wider_name")
}

// A save never follows the records that a record names, and a ring of them can
// not be written as JSON.
func TestSaveOfARecordRingNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "save_of_a_record_ring")
}

// The records of the caller get their Ids when the whole statement is done.
func TestIDsDuringALargeSaveNativeConformance(t *testing.T) {
	inBothTiers(t, func(t *testing.T) { compareTurnAnswers(t, "ids_during_a_large_save") })
}

// A field of a null record throws, except where the record is read through an
// object: there every field but its Id is null.
func TestNullRecordBehindAGetterNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "null_record_behind_a_getter")
}

// A list keeps its declared type after a save through a wider parameter.
func TestStaticListSavedThroughAWiderParameterNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "static_list_saved_through_a_wider_parameter")
}

// A path that comes back to the same object writes that object.
func TestWriteThroughAnObjectThatNamesItselfNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "write_through_an_object_that_names_itself")
}

// The interpreter and bound bodies answer alike.
func compareTurnAnswersBothWays(t *testing.T, name string, runs ...string) {
	for _, bound := range []bool{false, true} {
		restore := vm.SetBoundTier(bound)
		t.Run(map[bool]string{false: "interpreted", true: "bound"}[bound], func(t *testing.T) { compareTurnAnswers(t, name, runs...) })
		restore()
	}
}

// A parent that no query loaded is null for every read, a queried one throws for
// what the query left out, and each run of a mixed insert looks up its external
// Ids when it starts. The groups about totals stand in gaps.tsv.
func TestParentsAndTotalsRowsNativeConformance(t *testing.T) {
	compareTurnAnswersBothWays(t, "parents_and_totals_rows")
}
