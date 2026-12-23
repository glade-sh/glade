package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

// Native rows: three capture runs under testdata/conformance, each from a
// fresh Developer scratch org that deployed synthetic @IsTest classes
// declaring a type inside an inner type:
//
//   - inner_type_nesting_positions at APIs 50.0, 58.0, 66.0, 67.0 and 68.0;
//   - inner_type_nesting_shapes at APIs 45.0, 49.0 and 68.0;
//   - inner_type_nesting_modifiers and inner_type_nesting_sharing_order at
//     APIs 45.0, 58.0 and 68.0.
//
// Each org.tsv holds the test-run outcome; positions.tsv holds every
// component failure of the same per-API deployment (line, column, problem).
//
// Salesforce reports "Inner types are not allowed to have inner types" for a
// saved class when all of these hold:
//
//  1. a class, interface or enum is declared directly inside an inner type
//     (nesting depth 2);
//  2. the error is anchored on that declaration's keyword (class, interface
//     or enum), after its modifiers and annotations, on the keyword's line;
//  3. the column is counted with block comment text removed;
//  4. each depth-2 declaration reports once; a class, interface or enum
//     nested inside it reports nothing more;
//  5. no type at depth 2 or deeper raises an error for its own modifiers:
//     protected, static, final, transient, abstract virtual, or with and
//     without sharing together on a class.
//
// Every row holds at every captured API.
//
//	NATIVE keyword-after-modifier inner_type_nesting_positions/org.tsv:2-6 istest 50,58,66,67,68
//	NATIVE keyword-no-modifier inner_type_nesting_positions/org.tsv:7-11 istest 50,58,66,67,68
//	NATIVE keyword-after-two-modifiers inner_type_nesting_positions/org.tsv:12-16 istest 50,58,66,67,68
//	NATIVE interface-keyword inner_type_nesting_positions/org.tsv:17-21 istest 50,58,66,67,68
//	NATIVE enum-keyword inner_type_nesting_positions/org.tsv:22-26 istest 50,58,66,67,68
//	NATIVE keyword-line-after-split-modifier inner_type_nesting_positions/org.tsv:27-31 istest 50,58,66,67,68
//	NATIVE keyword-after-annotation inner_type_nesting_positions/org.tsv:32-36 istest 50,58,66,67,68
//	NATIVE comment-stripped-column inner_type_nesting_positions/org.tsv:37-41 istest 50,58,66,67,68
//	NATIVE two-siblings-two-errors inner_type_nesting_positions/org.tsv:42-46 istest 50,58,66,67,68
//	NATIVE depth-three-single-error inner_type_nesting_positions/org.tsv:47-51 istest 50,58,66,67,68
//	NATIVE static-modifier-single-error inner_type_nesting_positions/org.tsv:52-56 istest 50,58,66,67,68
//	NATIVE protected-modifier-single-error inner_type_nesting_positions/org.tsv:57-61 istest 50,58,66,67,68
//	NATIVE keyword-column-lower-apis inner_type_nesting_shapes/org.tsv:2-4 istest 45,49,68
//	NATIVE keyword-after-same-line-annotation inner_type_nesting_shapes/org.tsv:5-7 istest 45,49,68
//	NATIVE comment-shapes-column inner_type_nesting_shapes/org.tsv:8-10 istest 45,49,68
//	NATIVE depth-three-interface-enum-no-error inner_type_nesting_shapes/org.tsv:11-13 istest 45,49,68
//	NATIVE depth-three-protected-static-no-error inner_type_nesting_shapes/org.tsv:14-16 istest 45,49,68
//	NATIVE depth-two-transient-abstract-virtual-single-error inner_type_nesting_shapes/org.tsv:17-19 istest 45,49,68
//	NATIVE depth-two-final-static-final-single-error inner_type_nesting_modifiers/org.tsv:2-4 istest 45,58,68
//	NATIVE depth-two-sharing-pair-single-error inner_type_nesting_modifiers/org.tsv:5-7 istest 45,58,68
//	NATIVE depth-three-sharing-pair-no-error inner_type_nesting_modifiers/org.tsv:8-10 istest 45,58,68
//	NATIVE depth-three-final-transient-abstract-virtual-no-error inner_type_nesting_modifiers/org.tsv:11-13 istest 45,58,68
//	NATIVE sharing-pair-reversed-or-comment-split-single-error inner_type_nesting_sharing_order/org.tsv:2-4 istest 45,58,68
var innerNestingCaptures = []struct {
	dir  string
	rows int
}{
	{"testdata/conformance/inner_type_nesting_positions", 60},
	{"testdata/conformance/inner_type_nesting_shapes", 18},
	{"testdata/conformance/inner_type_nesting_modifiers", 12},
	{"testdata/conformance/inner_type_nesting_sharing_order", 3},
}

const innerNestingMessage = "Inner types are not allowed to have inner types"

type innerNestingPosition struct {
	line, column int
}

type innerNestingRow struct {
	line                      int
	dir, id, api, class, want string
	native                    []innerNestingPosition
}

func innerNestingLines(t *testing.T, dir, name, header string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if lines[0] != header {
		t.Fatalf("%s header: %q", name, lines[0])
	}
	return lines[1:]
}

func innerNestingRows(t *testing.T, dir string, want int) []innerNestingRow {
	t.Helper()
	classes := map[string]string{}
	for i, line := range innerNestingLines(t, dir, "cases.tsv", "id\troute\tfile\tapi") {
		c := strings.Split(line, "\t")
		if len(c) != 4 || c[1] != "istest" {
			t.Fatalf("cases.tsv:%d: %q", i+2, line)
		}
		classes[c[0]] = c[2]
	}
	positions := map[string][]innerNestingPosition{}
	for i, line := range innerNestingLines(t, dir, "positions.tsv", "id\tapi\tclass\tline\tcolumn\tproblem") {
		c := strings.Split(line, "\t")
		lineNo, errLine := strconv.Atoi(c[3])
		column, errColumn := strconv.Atoi(c[4])
		if len(c) != 6 || errLine != nil || errColumn != nil || c[2] != classes[c[0]] || c[5] != innerNestingMessage {
			t.Fatalf("positions.tsv:%d: %q", i+2, line)
		}
		key := c[0] + "/" + c[1]
		positions[key] = append(positions[key], innerNestingPosition{lineNo, column})
	}
	var rows []innerNestingRow
	for i, line := range innerNestingLines(t, dir, "org.tsv", "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue") {
		c := strings.Split(line, "\t")
		if len(c) != 9 || classes[c[0]] == "" || c[2] != "istest" || c[3] != "false" || len(positions[c[0]+"/"+c[1]]) == 0 {
			t.Fatalf("%s/org.tsv:%d: %q", dir, i+2, line)
		}
		class := classes[c[0]]
		rows = append(rows, innerNestingRow{
			line: i + 2, dir: dir, id: c[0], api: c[1], class: class,
			want: strings.TrimPrefix(c[5], class+": "), native: positions[c[0]+"/"+c[1]],
		})
	}
	if len(rows) != want {
		t.Fatalf("%s/org.tsv has %d rows; want %d", dir, len(rows), want)
	}
	return rows
}

func innerNestingErrors(items []diagnostic.Diagnostic, file string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range items {
		if d.Severity == diagnostic.Error && filepath.Base(d.File) == file {
			out = append(out, d)
		}
	}
	return out
}

// innerNestingAt is the compiler position Glade reports for d: the native
// position when it differs from the editor range, otherwise the range start.
func innerNestingAt(d diagnostic.Diagnostic) innerNestingPosition {
	if d.NativePosition != nil {
		return innerNestingPosition{d.NativePosition.Line, d.NativePosition.Column}
	}
	if d.Range == nil {
		return innerNestingPosition{}
	}
	return innerNestingPosition{d.Range.Start.Line, d.Range.Start.Column}
}

// innerNestingBefore orders positions by line, then column. Each class's
// failures are compared as a set of positions. Glade lists a class's errors
// in type-name order on this branch and on the merge base; the deployment
// lists them in source order. positions.tsv is sorted by position, and no row
// makes the list order a contract.
func innerNestingBefore(a, b innerNestingPosition) bool {
	if a.line != b.line {
		return a.line < b.line
	}
	return a.column < b.column
}

func innerNestingExclusion(run testreport.Run, class string) (testreport.CompileExclusion, bool) {
	for _, entry := range run.ExcludedClasses {
		if entry.ClassName == class {
			return entry, true
		}
	}
	return testreport.CompileExclusion{}, false
}

func TestInnerTypeNestingPositionsNativeConformance(t *testing.T) {
	var rows []innerNestingRow
	for _, capture := range innerNestingCaptures {
		rows = append(rows, innerNestingRows(t, capture.dir, capture.rows)...)
	}
	for _, row := range rows {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			body, err := os.ReadFile(filepath.Join(row.dir, "classes", row.class+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			source := string(body)
			index := nativeBoundaryIndex(t, row.api, map[string]string{row.class: source}, nil)

			// Analysis route (glade check, server): one diagnostic per native
			// failure, its range on the declaration keyword, its compiler
			// position equal to the native line and column.
			errs := innerNestingErrors(sema.Analyze(index).Diagnostics, row.class+".cls")
			sort.SliceStable(errs, func(i, j int) bool { return innerNestingBefore(innerNestingAt(errs[i]), innerNestingAt(errs[j])) })
			if len(errs) != len(row.native) {
				t.Fatalf("%s/org.tsv:%d native %d failures %v; Glade diagnostics %v", filepath.Base(row.dir), row.line, len(row.native), row.native, errs)
			}
			for i, d := range errs {
				if got := innerNestingAt(d); got != row.native[i] {
					t.Fatalf("%s/org.tsv:%d failure %d: native %v; Glade %v (%v)", filepath.Base(row.dir), row.line, i, row.native[i], got, d)
				}
				keyword := source[d.Range.Start.Offset:d.Range.End.Offset]
				if keyword != "class" && keyword != "interface" && keyword != "enum" {
					t.Fatalf("%s/org.tsv:%d failure %d: range covers %q, want the declaration keyword", filepath.Base(row.dir), row.line, i, keyword)
				}
			}

			// Test-runner route: the class is excluded with every native
			// failure, in order, and its test reports the native message.
			run := Run(index, Options{SelectedClasses: []string{row.class}, NoDiskCache: true, Parallelism: 1})
			entry, ok := innerNestingExclusion(run, row.class)
			if !ok {
				t.Fatalf("%s/org.tsv:%d class not excluded: %#v (problem %q)", filepath.Base(row.dir), row.line, run.ExcludedClasses, firstRunProblem(run))
			}
			got := []innerNestingPosition{{entry.Line, entry.Column}}
			if len(entry.Problems) > 0 {
				got = got[:0]
				for _, problem := range entry.Problems {
					if problem.Message != row.want {
						t.Fatalf("%s/org.tsv:%d problem %q; native %q", filepath.Base(row.dir), row.line, problem.Message, row.want)
					}
					got = append(got, innerNestingPosition{problem.Line, problem.Column})
				}
			}
			sort.SliceStable(got, func(i, j int) bool { return innerNestingBefore(got[i], got[j]) })
			if entry.Message != row.want || fmt.Sprint(got) != fmt.Sprint(row.native) {
				t.Fatalf("%s/org.tsv:%d native %q at %v; Glade exclusion %q at %v", filepath.Base(row.dir), row.line, row.want, row.native, entry.Message, got)
			}
			if status := runCaseStatuses(run)["probe"]; status != testreport.StatusCompileError || !strings.Contains(firstRunProblem(run), row.want) {
				t.Fatalf("%s/org.tsv:%d native %q; Glade status %q, problem %q", filepath.Base(row.dir), row.line, row.want, status, firstRunProblem(run))
			}
		})
	}
}

// The deployment gate's shape: a top-level class whose inner class declares
// a private class, all on line 1. Native deployments of that shape report
// one failure at 1:61 (the class keyword) at every API from 50.0 to 68.0;
// Glade reported 1:53 (the private modifier). The holder name here has the
// same length as the gate's component, so the column is the gate's column.
// The same rule is captured above at 50.0, 58.0, 66.0, 67.0 and 68.0
// (org.tsv:2-6); this test runs every API in between.
func TestInnerTypeNestingKeywordColumnEveryAPI(t *testing.T) {
	const holder = "ItpNestKey12"
	const source = "public class " + holder + " { public class PubInner { private class Deeper {} } }"
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			index := nativeBoundaryIndex(t, version, map[string]string{holder: source}, nil)
			errs := innerNestingErrors(sema.Analyze(index).Diagnostics, holder+".cls")
			if len(errs) != 1 || errs[0].Range == nil || errs[0].Range.Start.Line != 1 || errs[0].Range.Start.Column != 61 ||
				innerNestingAt(errs[0]) != (innerNestingPosition{1, 61}) {
				t.Fatalf("want one error at 1:61; Glade %v", errs)
			}
		})
	}
}

// Shapes no row covers keep merge-base behavior. Each case gives the same
// messages on the merge base and on this branch; only the nesting error's
// position differs, and the rows above fix that.
//   - an inner class (depth 1) with protected or static keeps its modifier
//     error; every suppression row is at depth 2 or deeper;
//   - a depth-2 class with type parameters keeps the type-parameter error;
//   - a depth-2 interface with both sharing keywords keeps the sharing
//     error; the sharing rows are classes only;
//   - a depth-2 class whose member is a static field has only the nesting
//     error (FsNest and GoStat, testdata/conformance/declaration_errors).
func TestInnerTypeNestingUncapturedShapesKeepMergeBase(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		{"depth1-protected", "protected class Leaf {}", []string{"protected is not allowed on classes"}},
		{"depth1-static", "public static class Leaf {}", []string{"cannot be declared static"}},
		{"depth2-type-parameters", "public class Mid { class Deeper<T> {} }", []string{"nests deeper than one inner level", "cannot declare type parameters"}},
		{"depth2-interface-sharing-pair", "public class Mid { with sharing without sharing interface Deeper {} }", []string{"nests deeper than one inner level", "mutually exclusive sharing modifiers"}},
		{"depth2-static-field-member", "public class Mid { private class Deeper { static Integer count; } }", []string{"nests deeper than one inner level"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := "public class ItpBoundaryHolder {\n    " + tc.body + "\n}\n"
			index := nativeBoundaryIndex(t, "68.0", map[string]string{"ItpBoundaryHolder": source}, nil)
			errs := innerNestingErrors(sema.Analyze(index).Diagnostics, "ItpBoundaryHolder.cls")
			if len(errs) != len(tc.want) {
				t.Fatalf("want %q; Glade %v", tc.want, errs)
			}
			for i, d := range errs {
				if !strings.Contains(d.Message, tc.want[i]) {
					t.Fatalf("diagnostic %d: want %q; Glade %v", i, tc.want[i], errs)
				}
			}
		})
	}
}

// Anonymous Apex that declares a type inside a local type is not changed
// here and has no native row. Glade rejects these sources while parsing, so
// the nesting check never runs. Pin the merge-base parse error: no nesting
// diagnostic, same text, same position.
func TestInnerTypeNestingAnonymousRouteUnchanged(t *testing.T) {
	cases := []struct {
		name, source, want string
		line, column       int
	}{
		{"modifier", "public class Mid { private class Deeper {} }\nSystem.debug(1);\n", "Identifier name is reserved: class", 1, 8},
		{"bare", "class Mid { class Deeper {} }\nSystem.debug(1);\n", "expected ; at byte 10, got \"{\"", 1, 1},
		{"interface", "class Mid { interface Deeper {} }\nSystem.debug(1);\n", "expected ; at byte 10, got \"{\"", 1, 1},
	}
	for _, api := range []string{"50.0", "67.0", "68.0"} {
		for _, tc := range cases {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				index := nativeBoundaryIndex(t, api, nil, nil)
				var errs []diagnostic.Diagnostic
				for _, d := range sema.AnalyzeAnonymous(index, tc.source, api).Diagnostics {
					if d.Severity == diagnostic.Error {
						errs = append(errs, d)
					}
				}
				if len(errs) != 1 || reservedDeclText(errs[0]) != tc.want || errs[0].Range == nil ||
					errs[0].Range.Start.Line != tc.line || errs[0].Range.Start.Column != tc.column {
					t.Fatalf("want one merge-base error %q at %d:%d; Glade %v", tc.want, tc.line, tc.column, errs)
				}
			})
		}
	}
}

// Anonymous Apex that names a saved class with an illegal nested type
// reports that class's compile error at the class's own position. The
// position follows the saved-class rule above (org.tsv:2-6); Salesforce
// cannot run this route, because the class never deploys.
func TestInnerTypeNestingAnonymousDependentPosition(t *testing.T) {
	const source = "public class ItpRouteHolder {\n    public class Mid { private class Deeper {} }\n}\n"
	index := nativeBoundaryIndex(t, "68.0", map[string]string{"ItpRouteHolder": source}, nil)
	err := CheckAnonymousProjectReferences(index, "ItpRouteHolder.Mid probe;", nil)
	if err == nil || !strings.Contains(err.Error(), "2:32") {
		t.Fatalf("want the saved class error at 2:32; Glade %v", err)
	}
}
