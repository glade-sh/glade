package apextest

import (
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// deployConformance deploys each capture of a directory at every API and
// compares every error of every file that open does not name. A name
// "File:line" opens one line.
func deployConformance(t *testing.T, dir string, open map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "conformance", dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	pinned := make(map[string]map[string]map[deployRow]int) // API, file
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 6 {
			t.Fatalf("bad row %q", line)
		}
		var at [3]int
		for i := range at {
			if at[i], err = strconv.Atoi(f[i+2]); err != nil {
				t.Fatal(err)
			}
		}
		if pinned[f[0]] == nil {
			pinned[f[0]] = make(map[string]map[deployRow]int)
		}
		if pinned[f[0]][f[1]] == nil {
			pinned[f[0]][f[1]] = make(map[deployRow]int)
		}
		problem := strings.ReplaceAll(f[5], `\n`, "\n")
		pinned[f[0]][f[1]][deployRow{f[1], at[0], at[1], problem}] = at[2]
	}
	captures := readDeployCaptures(t, dir)
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		if pinned[api] == nil {
			t.Fatalf("no rows at %s", api)
		}
		for set, capture := range captures {
			t.Run(set+"/"+api, func(t *testing.T) {
				want := maps.Clone(capture.rows)
				maps.DeleteFunc(want, func(row deployRow, _ int) bool { return pinned[api][row.Class] != nil })
				for file, rows := range pinned[api] {
					if capture.classes[file] != "" {
						maps.Copy(want, rows)
					}
				}
				if version < 65 { // RUN-FACTS.txt; FoVis1 has it in org.tsv
					maps.DeleteFunc(want, func(row deployRow, _ int) bool {
						return pinned[api][row.Class] == nil && strings.HasPrefix(row.Problem, "override methods require at least one of ")
					})
				}
				got := deployRows(t, absentTypeUsesIndex(t, api, developerOrg, capture.classes))
				matched := compareDeployRows(t, want, got, func(row deployRow) bool {
					return open[row.Class] == "" && open[row.Class+":"+strconv.Itoa(row.Line)] == ""
				})
				t.Logf("matched %d native errors", matched)
			})
		}
	}
}

// TestDeclarationErrorsNativeConformance compares the text, position and
// company of declaration errors.
//
// NATIVE declaration errors testdata/conformance/declaration_errors/org.tsv:2-898 deploy 50.0-68.0
func TestDeclarationErrorsNativeConformance(t *testing.T) {
	const (
		dependent  = "which error of a class the classes that use it name"
		assignment = "column of an illegal assignment"
		reserved   = "the reserved class name In"
		absent     = "other errors beside an absent type"
	)
	deployConformance(t, "declaration_errors", map[string]string{
		"FiCallOnly": dependent, "FiUseBad": dependent, "FiUseInner": dependent, "FiUseOk": dependent, "GoResUse": dependent,
		"FiKeep": absent, "GoStat": absent, "Go__TopErr": absent,
		"FsInner2": assignment, "GoTrg2.trigger": assignment, "HoGen": assignment,
		"GoStat2": reserved, "HoRes__A": reserved, "HoTypes": reserved, "HoTypesBad2": reserved, "HoTypesOk": reserved,
		"FiSameLine":  "an unknown name in a field initializer",
		"FsIface":     "syntax error of a modifier in an interface",
		"Go__TopSyn":  "text of a syntax error",
		"GoDup2":      "two inner types of one name",
		"GoFaceClash": "an interface that redeclares a method with another type",
		"GoImpOv":     "one missing method for each interface that declares it",
		"GoLeafMiss":  "an implemented method that is abstract again",
		"HoHash2":     "a declared clone()",
		"HoVirt":      "a global class in a public class",
	})
}

// TestUnknownMethodsNativeConformance compares the errors of calls and
// constructors that name nothing.
//
// NATIVE unknown methods testdata/conformance/unknown_methods/org.tsv:2-3060 deploy 50.0-68.0
func TestUnknownMethodsNativeConformance(t *testing.T) {
	const (
		platform    = "a missing method of a platform type"
		field       = "position of an unknown field"
		absent      = "another error beside an absent type"
		enum        = "a missing method of an enum"
		initializer = "a call in a field initializer"
		reserved    = "the reserved class name In"
	)
	deployConformance(t, "unknown_methods", map[string]string{
		"FmPlat": platform, "FmCtor:13": platform, "GmImpl": platform, "GmShadow": platform, "GmIface": platform,
		"FvField": field, "FvQuery": field,
		"FmExpr:2": initializer, "FmExpr:3": initializer,
		"FmExpr:19": "a call in a query bind", "FmExpr:22": "column of an unknown receiver in an argument",
		"FmRecv:34": "a comment before the method name",
		"GmAbs":     "an interface method that an abstract class leaves open",
		"GmChain:8": absent, "GmChain:10": absent, "GmChain:14": absent, "GmChain:15": absent, "GmChain:18": absent,
		"GmChain:19": enum, "GmChain:20": enum, "GmChain:21": enum, "GmChain:22": enum,
		"GmChain:12": "text changes at 58.0 (RUN-FACTS.txt)",
		"GmExc":      "super.none() of an exception",
		"GmMulti":    initializer,
		"GmOuter":    "static and instance methods of an outer class",
		"GpField":    initializer,
		"GpRecv:3":   absent, "GpRecv:4": absent, "GpRecv:6": absent, "GpRecv:7": absent, // GqRecv has no absent type.
		"GpTypes:18": "system.string is not a type", "GpTypes:20": "system.string is not a type",
		"GpTypesB:4": "Address is an object too",
		"GqOk":       reserved, "GqRecv:11": reserved,
	})
}

// TestDeleteFilterNativeConformance compares the errors of each use of
// Database.DeleteFilter, which the reference documents and no API has, and of
// Database.DmlAsyncCallback, also with System in front.
//
// NATIVE Database.DeleteFilter testdata/conformance/delete_filter/org.tsv:2-723 deploy 50.0-68.0
func TestDeleteFilterNativeConformance(t *testing.T) {
	deployConformance(t, "delete_filter", nil)
}

// TestFlowCollectionLiteralNativeConformance compares the errors of a flow
// that does not exist, in each type position.
//
// NATIVE missing flow types testdata/conformance/flow_collection_literal/org.tsv:2-894 deploy 50.0-68.0
func TestFlowCollectionLiteralNativeConformance(t *testing.T) {
	const parser = "the parser's errors after a call on a collection literal"
	deployConformance(t, "flow_collection_literal", map[string]string{"FlListCallA": parser, "FlListCallB": parser})
}
