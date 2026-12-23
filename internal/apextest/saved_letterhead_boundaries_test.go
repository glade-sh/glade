package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// TestSavedLetterheadInsertShapesNative replays the captured probe classes.
// Each probe asserts FIELD_INTEGRITY_EXCEPTION for a Name-only letterhead
// built with newSObject(null, true).
//
// NATIVE letterhead-deepcopy internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:2-4 istest 62.0,67.0,68.0
// NATIVE letterhead-clearedclone-fault internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:5-7 istest 62.0,67.0,68.0
// NATIVE letterhead-olderfactory internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:8-9 istest 67.0,68.0
// NATIVE letterhead-runasorigin internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:10-12 istest 62.0,67.0,68.0
// NATIVE letterhead-mixedcontent internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:13-15 istest 62.0,67.0,68.0
// NATIVE letterhead-onerow internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:16-18 istest 62.0,67.0,68.0
// NATIVE letterhead-nullcontent internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:19-21 istest 62.0,67.0,68.0
// NATIVE letterhead-threerow internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:22-24 istest 62.0,67.0,68.0
// NATIVE letterhead-mixedtype internal/apextest/testdata/conformance/letterhead_insert_boundaries/org.tsv:25-27 istest 62.0,67.0,68.0
func TestSavedLetterheadInsertShapesNative(t *testing.T) {
	const dir = "testdata/conformance/letterhead_insert_boundaries"
	probes := map[string][]string{}
	cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(cases)), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 4 {
			probes[fields[0]] = []string{fields[2]}
		}
	}
	if len(probes) != 9 {
		t.Fatalf("expected 9 probe cases, got %d", len(probes))
	}
	probes["olderfactory"] = append(probes["olderfactory"], "LhSheetFactory")
	fault := regexp.MustCompile(`^Internal Salesforce Error: -?[0-9]+-[0-9]+ \(1133912313\) \(1133912313\)$`)
	rows := tier2NativeRows(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 26 {
		t.Fatalf("expected 26 native rows, got %d", len(rows))
	}
	for _, row := range rows {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			classes := probes[id]
			if len(classes) == 0 || row[2] != "istest" || row[3] != "true" || row[6] != api {
				t.Fatalf("unexpected native row %q", row)
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			for _, class := range classes {
				for _, file := range []string{class + ".cls", class + ".cls-meta.xml"} {
					data, err := os.ReadFile(filepath.Join(dir, "classes", file))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", file), strings.ReplaceAll(string(data), "__API__", api))
				}
			}
			run := Run(loadTestIndex(t, root), Options{
				SelectedClasses: classes[:1], SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1,
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			switch row[4] {
			case "Passed":
				if problem != nil {
					t.Fatalf("native passed; Glade failed: %+v", problem)
				}
			case "Failed":
				native := strings.TrimPrefix(row[5], "probe=Fail ")
				if !fault.MatchString(native) {
					t.Fatalf("unexpected native failure %q", row[5])
				}
				if problem == nil || problem.Type != "" || !fault.MatchString(problem.Message) {
					t.Fatalf("native failed with %q; Glade = %+v", native, problem)
				}
			default:
				t.Fatalf("unexpected native outcome %q", row[4])
			}
		})
	}
}

// TestSavedLetterheadUncapturedInsertRoutes pins routes without native rows
// at merge-base behavior: an explicit system-mode list, the scalar insert
// statement, the throwing Database.insert overload, a partial list
// Database.insert and Database.upsert all accept an empty loaded letterhead.
func TestSavedLetterheadUncapturedInsertRoutes(t *testing.T) {
	const body = `
		insert as system new List<EnhancedLetterhead>{emptyLetterhead('System one'), emptyLetterhead('System two')};
		insert emptyLetterhead('Scalar statement');
		Database.SaveResult one = Database.insert(emptyLetterhead('Throwing overload'));
		System.assert(one.isSuccess());
		Database.SaveResult[] many = Database.insert(new List<EnhancedLetterhead>{emptyLetterhead('Partial list')}, false);
		System.assert(many[0].isSuccess());
		Database.UpsertResult upserted = Database.upsert(emptyLetterhead('Upsert'), false);
		System.assert(upserted.isSuccess());
	`
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", body, `
		static EnhancedLetterhead emptyLetterhead(String name) {
			EnhancedLetterhead row = (EnhancedLetterhead)EnhancedLetterhead.SObjectType.newSObject(null, true);
			row.Name = name;
			return row;
		}
	`)
}

// TestSavedLetterheadClearedPlainCloneBoundary pins clear() on a clone of a
// letterhead built without loaded defaults. No native row covers it, so it
// keeps the merge-base result.
func TestSavedLetterheadClearedPlainCloneBoundary(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
		SObject copy = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject();
		copy.put('LetterheadHeader', 'Sample header');
		copy = copy.clone(false, false, false, false);
		copy.clear();
		copy.put('Name', 'Cleared plain copy');
		System.assert(Database.insert(copy, false).isSuccess());
	`)
}

// TestLetterheadAnonymousInsertBoundary pins anonymous Apex at merge-base
// behavior: no native row covers it. That includes List.deepClone of a
// cleared letterhead in a non-test class called from anonymous Apex.
func TestLetterheadAnonymousInsertBoundary(t *testing.T) {
	program, err := vm.CompileAnonymousWithOptions(`
		Schema.SObjectType token = EnhancedLetterhead.SObjectType;
		EnhancedLetterhead row = (EnhancedLetterhead)token.newSObject(null, true);
		row.Name = 'Anonymous';
		Database.SaveResult saved = Database.insert(row, false);
		System.assert(saved.isSuccess(), String.valueOf(saved.getErrors()));
		SObject original = token.newSObject(null, true);
		original.put('LetterheadHeader', 'Sample header');
		SObject copy = original.clone(false, false, false, false);
		copy.clear();
		copy.put('Name', 'Anonymous cleared copy');
		System.assert(Database.insert(copy, false).isSuccess());
		copy.clear();
		copy.put('Name', 'Anonymous cleared again');
		System.assert(Database.insert(copy.clone(false, false, false, false), false).isSuccess());
		original.clear();
		original.put('Name', 'Anonymous cleared original');
		System.assert(Database.insert(original, false).isSuccess());
		System.assert(Database.insert(new List<SObject>{ original }.deepClone(false, false, false)[0], false).isSuccess());
		System.assert(Database.insert(LetterheadSupport.deepCopies(new List<SObject>{ original })[0], false).isSuccess());
	`, vm.CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/LetterheadSupport.cls"), "public class LetterheadSupport { public static List<SObject> deepCopies(List<SObject> items) { return items.deepClone(false, false, false); } }")
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/LetterheadSupport.cls-meta.xml"), "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	index := loadTestIndex(t, root)
	org := orgFromIndex(index)
	org.APIVersion = "68.0"
	machine := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org}).newMachine()
	machine.SetToolingExecuteAnonymous(true)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// TestSavedLetterheadClearedCloneShapesNative replays the cleared-clone
// probes. Each method asserts the sentinel INTERNAL_ERROR, so the native
// outcome is either an uncatchable platform fault or the assertion that
// names the returned status code.
//
// NATIVE letterhead-clearedclone-routes internal/apextest/testdata/conformance/letterhead_cleared_clone_shapes/org.tsv:2-4 istest 62.0,67.0,68.0
// NATIVE letterhead-clearedclone-forms internal/apextest/testdata/conformance/letterhead_cleared_clone_shapes/org.tsv:5-7 istest 62.0,67.0,68.0
// NATIVE letterhead-clearedclone-origin internal/apextest/testdata/conformance/letterhead_cleared_clone_shapes/org.tsv:8-9 istest 67.0,68.0
// NATIVE letterhead-clearedclone-apis internal/apextest/testdata/conformance/letterhead_cleared_clone_shapes/org.tsv:10-18 istest 50.0,55.0,58.0,60.0,61.0,63.0,64.0,65.0,66.0
func TestSavedLetterheadClearedCloneShapesNative(t *testing.T) {
	const dir = "testdata/conformance/letterhead_cleared_clone_shapes"
	probes := map[string][]string{}
	cases, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(cases)), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 4 {
			probes[fields[0]] = []string{fields[2]}
		}
	}
	if len(probes) != 4 {
		t.Fatalf("expected 4 probe cases, got %d", len(probes))
	}
	probes["ccorigin"] = append(probes["ccorigin"], "LhCcFactory")
	fault := regexp.MustCompile(`^Internal Salesforce Error: -?[0-9]+-[0-9]+ (\([0-9]+\) \([0-9]+\))$`)
	rows := tier2NativeRows(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != 17 {
		t.Fatalf("expected 17 native rows, got %d", len(rows))
	}
	methods := 0
	for _, row := range rows {
		id, api := row[0], row[1]
		t.Run(id+"/"+api, func(t *testing.T) {
			classes := probes[id]
			if len(classes) == 0 || row[2] != "istest" || row[3] != "true" || row[4] != "Failed" || row[6] != api {
				t.Fatalf("unexpected native row %q", row)
			}
			native := map[string]string{}
			for _, entry := range strings.Split(row[5], "; ") {
				method, outcome, ok := strings.Cut(entry, "=Fail ")
				if !ok {
					t.Fatalf("unexpected native outcome %q", entry)
				}
				native[method] = outcome
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
			for _, class := range classes {
				for _, file := range []string{class + ".cls", class + ".cls-meta.xml"} {
					data, err := os.ReadFile(filepath.Join(dir, "classes", file))
					if err != nil {
						t.Fatal(err)
					}
					writeFile(t, filepath.Join(root, "force-app/main/default/classes", file), strings.ReplaceAll(string(data), "__API__", api))
				}
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: classes[:1], NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != len(native) {
				t.Fatalf("expected %d results: %+v", len(native), run.Summary())
			}
			for _, result := range run.Suites[0].Cases {
				want, ok := native[result.MethodName]
				if !ok {
					t.Fatalf("no native outcome for %s", result.MethodName)
				}
				methods++
				problem := result.Problem
				if problem == nil {
					t.Errorf("%s: native failed with %q; Glade passed", result.MethodName, want)
					continue
				}
				if code := fault.FindStringSubmatch(want); code != nil {
					got := fault.FindStringSubmatch(problem.Message)
					if problem.Type != "" || got == nil || got[1] != code[1] {
						t.Errorf("%s: native %q; Glade = %+v", result.MethodName, want, problem)
					}
					continue
				}
				if got := problem.Type + ": " + problem.Message; got != want {
					t.Errorf("%s: native %q; Glade %q", result.MethodName, want, got)
				}
			}
		})
	}
	if !t.Failed() && methods != 43 {
		t.Fatalf("expected 43 replayed methods, got %d", methods)
	}
}
