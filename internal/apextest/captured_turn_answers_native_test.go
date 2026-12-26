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
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: f.api})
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

// compareTurnAnswers runs the force-app of a capture at every API of its
// org.tsv, with the classes and triggers saved at that API, and compares each
// answer. gaps.tsv lists every answer of Glade that differs, with the exact
// text of both sides: one more, one fewer or another text fails the test.
// A class that only Glade refuses is one gap, "class saved" and "refused".
// A test that ends the process of Glade is listed as "the process ends" and
// not run.
// An answer that changes from run to run is listed with "by chance: " and the
// texts seen, and is not compared.
func compareTurnAnswers(t *testing.T, name string) {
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
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api") {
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

// Each read of a child list gives a new list with the same rows. A change to
// the list stays there, a change to a row is seen in the record.
func TestChildListChangesNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "child_list_changes")
}

// Salesforce never loads the children of a record that no query asked for.
func TestChildrenNotQueriedNativeConformance(t *testing.T) {
	compareTurnAnswers(t, "children_not_queried")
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

// The interpreter and bound bodies answer alike.
func compareTurnAnswersBothWays(t *testing.T, name string) {
	for _, bound := range []bool{false, true} {
		restore := vm.SetBoundTier(bound)
		t.Run(map[bool]string{false: "interpreted", true: "bound"}[bound], func(t *testing.T) { compareTurnAnswers(t, name) })
		restore()
	}
}
