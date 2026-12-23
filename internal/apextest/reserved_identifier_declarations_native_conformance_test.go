package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// Native rows: testdata/conformance/reserved_identifier_declarations/org.tsv.
// One fresh Developer scratch org compiled synthetic @IsTest classes and
// anonymous blocks that declare the reserved word "outer" at APIs 50.0, 66.0,
// 67.0 and 68.0. Salesforce rejects the source with
// "Identifier name is reserved: <name as written>" when all of these hold:
//
//  1. the name is in the Apex reserved-word table (case-insensitive);
//  2. it is the declared name of an inner class, a field, a local variable
//     or a method parameter (saved class), or a local (anonymous Apex);
//  3. it is not a method name (the method-name row compiles and passes).
//
// A namesake that only contains the word ("Outers") compiles at every API.
// The message keeps the declaration's spelling ("OUTER" stays upper case).
//
//	NATIVE reserved-inner-class reserved_identifier_declarations/org.tsv:2-5 istest 50,66,67,68
//	NATIVE reserved-spelling reserved_identifier_declarations/org.tsv:6-9 istest 50,66,67,68
//	NATIVE reserved-field reserved_identifier_declarations/org.tsv:10-13 istest 50,66,67,68
//	NATIVE reserved-local reserved_identifier_declarations/org.tsv:14-17 istest 50,66,67,68
//	NATIVE reserved-parameter reserved_identifier_declarations/org.tsv:18-21 istest 50,66,67,68
//	NATIVE method-name-exempt reserved_identifier_declarations/org.tsv:22-25 istest 50,66,67,68
//	NATIVE namesake-accepted reserved_identifier_declarations/org.tsv:26-29 istest 50,66,67,68
//	NATIVE reserved-local reserved_identifier_declarations/org.tsv:30-33 anonymous 50,66,67,68
//	NATIVE namesake-accepted reserved_identifier_declarations/org.tsv:34-37 anonymous 50,66,67,68
const reservedDeclDir = "testdata/conformance/reserved_identifier_declarations"

type reservedDeclRow struct {
	line                              int
	id, api, route, compiled, outcome string
	file                              string
}

func reservedDeclRows(t *testing.T) []reservedDeclRow {
	t.Helper()
	files := map[string]string{}
	for i, line := range reservedDeclLines(t, "cases.tsv", "id\troute\tfile\tapi") {
		c := strings.Split(line, "\t")
		if len(c) != 4 {
			t.Fatalf("cases.tsv:%d: %q", i+2, line)
		}
		// The capture names an istest case by its class; the class source is
		// under classes/.
		if c[1] == "istest" {
			c[2] = "classes/" + c[2] + ".cls"
		}
		files[c[0]] = c[2]
	}
	var rows []reservedDeclRow
	for i, line := range reservedDeclLines(t, "org.tsv", "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue") {
		c := strings.Split(line, "\t")
		if len(c) != 9 || files[c[0]] == "" {
			t.Fatalf("org.tsv:%d: %q", i+2, line)
		}
		rows = append(rows, reservedDeclRow{line: i + 2, id: c[0], api: c[1], route: c[2], compiled: strings.ToLower(c[3]), outcome: c[5], file: files[c[0]]})
	}
	if len(rows) != 36 {
		t.Fatalf("org.tsv has %d rows; want 36", len(rows))
	}
	return rows
}

func reservedDeclLines(t *testing.T, name, header string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(reservedDeclDir, name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if lines[0] != header {
		t.Fatalf("%s header: %q", name, lines[0])
	}
	return lines[1:]
}

func reservedDeclErrors(items []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range items {
		if d.Severity == diagnostic.Error {
			out = append(out, d)
		}
	}
	return out
}

func reservedDeclText(d diagnostic.Diagnostic) string {
	if d.NativeMessage != "" {
		return d.NativeMessage
	}
	return d.Message
}

func TestReservedIdentifierDeclarationsNativeConformance(t *testing.T) {
	for _, row := range reservedDeclRows(t) {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(reservedDeclDir, row.file))
			if err != nil {
				t.Fatal(err)
			}
			source := string(body)
			switch row.route {
			case "istest":
				class := strings.TrimSuffix(filepath.Base(row.file), ".cls")
				index := nativeBoundaryIndex(t, row.api, map[string]string{class: source}, nil)
				errs := reservedDeclErrors(sema.Analyze(index).Diagnostics)
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				statuses := runCaseStatuses(run)
				if row.compiled == "true" {
					if len(errs) != 0 || statuses["probe"] != testreport.StatusPass {
						t.Fatalf("org.tsv:%d native compiled and passed; Glade errors %v, status %q, problem %q", row.line, errs, statuses["probe"], firstRunProblem(run))
					}
					return
				}
				want := strings.TrimPrefix(row.outcome, class+": ")
				if len(errs) != 1 || errs[0].Code != "APEXPARSE002" || reservedDeclText(errs[0]) != want {
					t.Fatalf("org.tsv:%d native %q; Glade diagnostics %v", row.line, want, errs)
				}
				if statuses["probe"] != testreport.StatusCompileError || !strings.Contains(firstRunProblem(run), want) {
					t.Fatalf("org.tsv:%d native %q; Glade run status %q, problem %q", row.line, want, statuses["probe"], firstRunProblem(run))
				}
			case "anonymous":
				index := nativeBoundaryIndex(t, row.api, nil, nil)
				errs := reservedDeclErrors(sema.AnalyzeAnonymous(index, source, row.api).Diagnostics)
				_, compileErr := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: row.api})
				if row.compiled == "true" {
					if len(errs) != 0 || compileErr != nil {
						t.Fatalf("org.tsv:%d native compiled; Glade diagnostics %v, compile error %v", row.line, errs, compileErr)
					}
					return
				}
				if len(errs) != 1 || reservedDeclText(errs[0]) != row.outcome || compileErr == nil {
					t.Fatalf("org.tsv:%d native %q; Glade diagnostics %v, compile error %v", row.line, row.outcome, errs, compileErr)
				}
			default:
				t.Fatalf("org.tsv:%d: route %q", row.line, row.route)
			}
		})
	}
}

// A top-level class declared with the reserved name "Outer" in a file of
// another name. The native rows compile the class alone at 62.0 and 67.0:
//
//	NATIVE reserved-top-level-class namespace_forname_independent/org.tsv:2242 named 62.0
//	NATIVE reserved-top-level-class namespace_forname_independent/org.tsv:2244 named 67.0
//
// The position 1:14 is the name token, as in the companion deployment ledger
// (g3fix_ledger/fixture_companion_deployments/diagnostics.tsv:2). APIs 50.0,
// 66.0 and 68.0 pin the merge-base result, which equals the 62.0/67.0 rows.
//
// The test-runner route pins merge-base behavior: the dependency-scoped
// compile gate excludes the invalid class and still runs an unrelated test.
// A Metadata API deployment that contains the class fails as a whole; Glade
// does not model deployment atomicity in the test runner, and this branch
// does not change that.
func TestReservedTopLevelClassNameNativeConformance(t *testing.T) {
	const holder = "public class Outer { public class PubInner {} }"
	const unrelated = "@IsTest\nprivate class RsvUnrelatedTest {\n    @IsTest static void probe() { System.assertEquals(1, 1); }\n}\n"
	for _, api := range []string{"50.0", "62.0", "66.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndex(t, api, map[string]string{"RsvHolder": holder, "RsvUnrelatedTest": unrelated}, nil)
			errs := reservedDeclErrors(sema.Analyze(index).Diagnostics)
			if len(errs) != 1 || errs[0].Code != "APEXPARSE002" || reservedDeclText(errs[0]) != "Identifier name is reserved: Outer" ||
				filepath.Base(errs[0].File) != "RsvHolder.cls" || errs[0].Range == nil || errs[0].Range.Start.Line != 1 || errs[0].Range.Start.Column != 14 {
				t.Fatalf("Glade diagnostics %v", errs)
			}
			run := Run(index, Options{SelectedClasses: []string{"RsvUnrelatedTest"}, NoDiskCache: true, Parallelism: 1})
			if status := runCaseStatuses(run)["probe"]; status != testreport.StatusPass {
				t.Fatalf("unrelated test status %q, problem %q", status, firstRunProblem(run))
			}
			if len(run.ExcludedClasses) != 1 || !strings.Contains(run.ExcludedClasses[0].Message, "Identifier name is reserved: Outer") {
				t.Fatalf("excluded classes %#v", run.ExcludedClasses)
			}
		})
	}
}
