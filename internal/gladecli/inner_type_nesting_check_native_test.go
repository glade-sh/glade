package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// Native rows for a saved class that declares a class, interface or enum
// inside an inner type (nesting depth 2). Four capture runs deployed
// synthetic @IsTest classes; positions.tsv in each holds every component
// failure of the same per-API deployment:
//
//	NATIVE inner-types-message-keyword-forms inner_type_nesting_positions/org.tsv:2-41 istest 50,58,66,67,68
//	NATIVE inner-types-message-two-siblings inner_type_nesting_positions/org.tsv:42-46 istest 50,58,66,67,68
//	NATIVE inner-types-message-depth-three-silent inner_type_nesting_positions/org.tsv:47-51 istest 50,58,66,67,68
//	NATIVE inner-types-message-own-modifiers inner_type_nesting_positions/org.tsv:52-61 istest 50,58,66,67,68
//	NATIVE inner-types-message-lower-apis inner_type_nesting_shapes/org.tsv:2-19 istest 45,49,68
//	NATIVE inner-types-message-modifiers inner_type_nesting_modifiers/org.tsv:2-13 istest 45,58,68
//	NATIVE inner-types-message-sharing-order inner_type_nesting_sharing_order/org.tsv:2-4 istest 45,58,68
//
// The deployment gate's companion bundle (two class files, one declaring the
// reserved name Outer, one declaring a depth-2 class) fails with exactly two
// component errors at every API from 50.0 to 68.0:
//
//	NATIVE companion-reserved-name g3fix_ledger/fixture_companion_deployments/diagnostics.tsv:2 deploy 50.0-68.0
//	NATIVE companion-inner-types-message g3fix_ledger/fixture_companion_deployments/diagnostics.tsv:5 deploy 50.0-68.0
//
// For saved classes, glade check reports the native text "Inner types are
// not allowed to have inner types" when all of these hold (one test each):
//
//  1. it is the depth-2 nesting diagnostic (TestCheckInnerTypeNestingNativeMessage);
//  2. its file is a saved Apex class (.cls) (sema.TestCheckInnerTypeNestingMessagesConditions);
//  3. the class's requested API is a captured API for its kind: an @IsTest
//     class at 45, 49, 50, 58, 66, 67 or 68, a plain class at 50 to 68
//     (sema.TestCheckInnerTypeNestingMessagesConditions/*-api-*,
//     TestCheckInnerTypeNestingPendingShapesMergeBase/it_api). Glade runs a
//     class below API 50 at 50; the rows at 45.0 and 49.0 show the same result.
//  4. every error in that class file is a depth-2 nesting diagnostic, as in
//     every captured class (TestCheckInnerTypeNestingMergeBasePins/mixed-*);
//  5. the file has the captured declaration shape: one inner type, depth at
//     most 3, no fields, properties, methods or constructors inside inner
//     types, no sharing modifier on the top-level or inner type and only the
//     with/without pair deeper, no extends or implements, at most one access
//     modifier per type (sema.TestCheckInnerTypeNestingMessagesConditions,
//     TestCheckInnerTypeNestingPendingShapesMergeBase).
//
// Anything else keeps merge-base text. Sharing, runAs, trigger or flow
// origin, row counts, null versus omitted and typed versus dynamic values do
// not reach a compile diagnostic.
const checkNestingNative = "Inner types are not allowed to have inner types"

var checkNestingCaptures = []struct {
	dir  string
	rows int
}{
	{"../apextest/testdata/conformance/inner_type_nesting_positions", 60},
	{"../apextest/testdata/conformance/inner_type_nesting_shapes", 18},
	{"../apextest/testdata/conformance/inner_type_nesting_modifiers", 12},
	{"../apextest/testdata/conformance/inner_type_nesting_sharing_order", 3},
}

type checkNestingError struct {
	file, message string
	line, column  int
}

func (e checkNestingError) String() string {
	return fmt.Sprintf("%s %d:%d %s", e.file, e.line, e.column, e.message)
}

type checkNestingRow struct {
	line                int
	dir, id, api, class string
	native              []checkNestingError
}

func checkNestingTSV(t *testing.T, dir, name, header string) []string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if lines[0] != header {
		t.Fatalf("%s/%s header %q", dir, name, lines[0])
	}
	return lines[1:]
}

func checkNestingRows(t *testing.T, dir string, want int) []checkNestingRow {
	t.Helper()
	classes := map[string]string{}
	for _, line := range checkNestingTSV(t, dir, "cases.tsv", "id\troute\tfile\tapi") {
		c := strings.Split(line, "\t")
		classes[c[0]] = c[2]
	}
	native := map[string][]checkNestingError{}
	for i, line := range checkNestingTSV(t, dir, "positions.tsv", "id\tapi\tclass\tline\tcolumn\tproblem") {
		c := strings.Split(line, "\t")
		lineNo, errLine := strconv.Atoi(c[3])
		column, errColumn := strconv.Atoi(c[4])
		if len(c) != 6 || errLine != nil || errColumn != nil || c[2] != classes[c[0]] {
			t.Fatalf("%s/positions.tsv:%d %q", dir, i+2, line)
		}
		key := c[0] + "/" + c[1]
		native[key] = append(native[key], checkNestingError{c[2] + ".cls", c[5], lineNo, column})
	}
	var rows []checkNestingRow
	for i, line := range checkNestingTSV(t, dir, "org.tsv", "id\tapi\troute\tcompiled\tsuccess\toutcome\tclass_api\ttrigger_api\tresidue") {
		c := strings.Split(line, "\t")
		if len(c) != 9 || classes[c[0]] == "" || c[3] != "false" || len(native[c[0]+"/"+c[1]]) == 0 {
			t.Fatalf("%s/org.tsv:%d %q", dir, i+2, line)
		}
		rows = append(rows, checkNestingRow{line: i + 2, dir: dir, id: c[0], api: c[1], class: classes[c[0]], native: native[c[0]+"/"+c[1]]})
	}
	if len(rows) != want {
		t.Fatalf("%s/org.tsv has %d rows; want %d", dir, len(rows), want)
	}
	return rows
}

// checkNestingProject writes a project at api and returns the error
// diagnostics glade check --json reports, at the compiler position.
func checkNestingProject(t *testing.T, api string, files map[string]string) []checkNestingError {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	for name, source := range files {
		dir, meta := "classes", "ApexClass"
		if strings.HasSuffix(name, ".trigger") {
			dir, meta = "triggers", "ApexTrigger"
		}
		path := filepath.Join(root, "force-app/main/default", dir, name)
		writeTestFile(t, path, source)
		writeTestFile(t, path+"-meta.xml", fmt.Sprintf(
			`<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%s>`, meta, api, meta))
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache", "--no-progress"}, &stdout, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("check exit=%d stderr=%q stdout=%q: %v", code, &stderr, &stdout, err)
	}
	var errs []checkNestingError
	for _, d := range report.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		if d.Range == nil {
			t.Fatalf("diagnostic without range: %+v", d)
		}
		at := d.Range.Start
		if d.NativePosition != nil {
			at = *d.NativePosition
		}
		errs = append(errs, checkNestingError{filepath.Base(d.File), d.Message, at.Line, at.Column})
	}
	if len(errs) > 0 && code == 0 {
		t.Fatalf("check exit 0 with errors %v", errs)
	}
	sort.SliceStable(errs, func(i, j int) bool {
		if errs[i].file != errs[j].file {
			return errs[i].file < errs[j].file
		}
		if errs[i].line != errs[j].line {
			return errs[i].line < errs[j].line
		}
		return errs[i].column < errs[j].column
	})
	return errs
}

// Every captured class, on the check route, at its captured API: the native
// text, line and column, and nothing else.
func TestCheckInnerTypeNestingNativeMessage(t *testing.T) {
	for _, capture := range checkNestingCaptures {
		for _, row := range checkNestingRows(t, capture.dir, capture.rows) {
			t.Run(row.id+"/"+row.api, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(row.dir, "classes", row.class+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				got := checkNestingProject(t, row.api, map[string]string{row.class + ".cls": string(body)})
				if fmt.Sprint(got) != fmt.Sprint(row.native) {
					t.Fatalf("NATIVE %s/org.tsv:%d check %s: native %v; Glade %v", filepath.Base(row.dir), row.line, row.api, row.native, got)
				}
			})
		}
	}
}

// The companion bundle as two separate class files, at every API 50.0-68.0.
// The native rows hold at all 19 versions.
func TestCheckInnerTypeNestingCompanionDeployment(t *testing.T) {
	files := map[string]string{
		"V035FnRej_r1.cls": "public class Outer { public class PubInner {} }\n",
		"V035FnRej_r2.cls": "public class V035FnRej_r2 { public class PubInner { private class Deeper {} } }\n",
	}
	want := []checkNestingError{
		{"V035FnRej_r1.cls", "Identifier name is reserved: Outer", 1, 14},
		{"V035FnRej_r2.cls", checkNestingNative, 1, 61},
	}
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			if got := checkNestingProject(t, version, files); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("NATIVE fixture_companion_deployments/diagnostics.tsv:2,5 check %s: native %v; Glade %v", version, want, got)
			}
		})
	}
}

// Shapes no row covers keep merge-base output on the check route. Each want
// list is the merge-base check output.
func TestCheckInnerTypeNestingMergeBasePins(t *testing.T) {
	const holder = "ItcPinHolder"
	wrap := func(body string) map[string]string {
		return map[string]string{holder + ".cls": "public class " + holder + " {\n    " + body + "\n}\n"}
	}
	cases := []struct {
		name, api string
		files     map[string]string
		want      []string
	}{
		// Below the lowest captured API (45.0).
		{"api-44", "44.0", wrap("public class Mid { private class Deeper {} }"),
			[]string{`type "ItcPinHolder.Mid.Deeper" nests deeper than one inner level`}},
		{"api-40-bare", "40.0", wrap("class Mid { class Deeper {} }"),
			[]string{`type "ItcPinHolder.Mid.Deeper" nests deeper than one inner level`}},
		// A class file with another error besides the nesting error.
		{"mixed-type-parameters", "68.0", wrap("public class Mid { class Deeper<T> {} }"),
			[]string{"nests deeper than one inner level", "cannot declare type parameters"}},
		{"mixed-interface-sharing-pair", "68.0", wrap("public class Mid { with sharing without sharing interface Deeper {} }"),
			[]string{"nests deeper than one inner level", "mutually exclusive sharing modifiers"}},
		{"mixed-static-field-member", "68.0", wrap("public class Mid { private class Deeper { static Integer count; } }"),
			// The member has no error of its own (FsNest and GoStat,
			// testdata/conformance/declaration_errors).
			[]string{"nests deeper than one inner level"}},
		{"mixed-reserved-name-same-file", "68.0",
			map[string]string{"ItcPinReserved.cls": "public class Outer { public class Mid { private class Deeper {} } }\n"},
			[]string{"Identifier name is reserved: Outer", "nests deeper than one inner level"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := checkNestingProject(t, tc.api, tc.files)
			if len(got) != len(tc.want) {
				t.Fatalf("merge base %q; Glade %v", tc.want, got)
			}
			for _, w := range tc.want {
				found := false
				for _, e := range got {
					found = found || strings.Contains(e.message, w)
				}
				if !found {
					t.Fatalf("merge base %q; Glade %v", tc.want, got)
				}
			}
			for _, e := range got {
				if e.message == checkNestingNative {
					t.Fatalf("uncaptured shape reports the native text: %v", got)
				}
			}
		})
	}
}

// NATIVE trigger-methods/compile.tsv:182-185,634-637 TmcInnerClass, TmcClassNested
func TestCheckInnerTypeNestingTrigger(t *testing.T) {
	const file = "ItcPinTrigger.trigger"
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := map[string]string{file: "trigger ItcPinTrigger on Account (before insert) {\n    class Mid {}\n}\n"}
			if got := checkNestingProject(t, api, files); len(got) != 0 {
				t.Fatalf("legal trigger class: %v", got)
			}
			files[file] = "trigger ItcPinTrigger on Account (before insert) {\n    class Mid { class Deeper {} }\n}\n"
			want := checkNestingError{file: file, message: checkNestingNative, line: 2, column: 17}
			if got := checkNestingProject(t, api, files); len(got) != 1 || got[0] != want {
				t.Fatalf("nested trigger class: got %v, want %v", got, want)
			}
		})
	}
}

// The server, LSP and run/test formatters read sema diagnostics directly.
// The check presenter is the only place that changes text: the semantic
// result keeps its merge-base Message (Glade text) and NativeMessage (the
// native text, already set there on the merge base).
func TestCheckInnerTypeNestingSemanticResultUnchanged(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/ItcPinSema.cls"),
		"public class ItcPinSema { public class Mid { private class Deeper {} } }\n")
	_, index, err := loadProjectIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	var errs []diagnostic.Diagnostic
	for _, d := range sema.Analyze(index).Diagnostics {
		if d.Severity == diagnostic.Error {
			errs = append(errs, d)
		}
	}
	if len(errs) != 1 || errs[0].Message != `type "ItcPinSema.Mid.Deeper" nests deeper than one inner level` || errs[0].NativeMessage != checkNestingNative {
		t.Fatalf("semantic result changed: %+v", errs)
	}
}

// Capture requests whose deployments returned no trustworthy row (capture
// incomplete). Each shape keeps merge-base check text: every depth-2
// declaration reports the Glade nesting text, and none the native text.
// The sources are the request probes, at every requested API.
func TestCheckInnerTypeNestingPendingShapesMergeBase(t *testing.T) {
	const probe = "    @IsTest static void probe() {\n        System.assertEquals('Inner types are not allowed to have inner types', 'Compiled');\n    }\n}\n"
	all := func() []int {
		var apis []int
		for api := 45; api <= 68; api++ {
			apis = append(apis, api)
		}
		return apis
	}
	cases := []struct {
		id, class, body string
		apis            []int
		nesting         int
	}{
		{"it_api", "NestVersionsTest", "@IsTest\nprivate class NestVersionsTest {\n    public class Mid { private class Leaf {} }\n",
			[]int{46, 47, 48, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65}, 1},
		{"it_members", "NestMembersTest", "@IsTest\nprivate class NestMembersTest {\n    public class Mid {\n        private class Leaf {\n            Integer count;\n            String title { get; set; }\n            void increment() { count++; }\n        }\n        public interface Contract { void apply(); }\n    }\n", all(), 2},
		{"it_paths", "NestBranchesTest", "@IsTest\nprivate class NestBranchesTest {\n    public class East { private class Leaf { class Deep { class Tip {} } } }\n    public class West { private class Leaf {} public enum Shade { A } public interface Marker {} }\n", all(), 4},
		{"it_sharing", "NestSharingTest", "@IsTest\nprivate with sharing class NestSharingTest {\n    public with sharing class East { public without sharing class Leaf {} }\n    public without sharing class West { public with sharing class Leaf {} }\n    public inherited sharing class North { public inherited sharing class Leaf {} }\n", all(), 3},
		{"it_hierarchy", "NestHierarchyTest", "@IsTest\nprivate class NestHierarchyTest {\n    public virtual class Mid {\n        private class Leaf extends Mid {}\n        private class Worker implements AbsentContract {}\n        private class Other extends AbsentBase {}\n    }\n", all(), 3},
		{"it_mods", "NestModifierTest", "@IsTest\nprivate class NestModifierTest {\n    public class Mid {\n        public private class Leaf {}\n        private public class Alt {}\n    }\n", all(), 2},
	}
	for _, tc := range cases {
		for _, api := range tc.apis {
			version := fmt.Sprintf("%d.0", api)
			t.Run(tc.id+"/"+version, func(t *testing.T) {
				got := checkNestingProject(t, version, map[string]string{tc.class + ".cls": tc.body + probe})
				nesting := 0
				for _, e := range got {
					if e.message == checkNestingNative {
						t.Fatalf("PENDING %s check %s: uncaptured shape reports the native text: %v", tc.id, version, got)
					}
					if strings.Contains(e.message, "nests deeper than one inner level") {
						nesting++
					}
				}
				if nesting != tc.nesting {
					t.Fatalf("PENDING %s check %s: merge base has %d nesting errors; Glade %v", tc.id, version, tc.nesting, got)
				}
			})
		}
	}
}
