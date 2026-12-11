package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// FormulaEval builder conformance against the captured native rows in
// testdata/conformance/formula_globals and
// testdata/conformance/formula_expression_length. The native capture ran each
// probe class through a check-only @IsTest deploy at saved API 62.0 and 66.0;
// org.tsv holds the istest rows. The anonymous route was not captured natively
// and is replayed here as the istest rows' route twin: both routes reach the
// same FormulaEval builder code.

type formulaBuilderRow struct {
	API, Route, ID, Observation string
}

func formulaBuilderNativeRows(t *testing.T, family string) []formulaBuilderRow {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata/conformance", family, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if lines[0] != "api\troute\tid\tobservation" {
		t.Fatalf("%s org.tsv header %q", family, lines[0])
	}
	var rows []formulaBuilderRow
	for _, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 4 {
			t.Fatalf("%s org.tsv malformed row %q", family, line)
		}
		rows = append(rows, formulaBuilderRow{API: cells[0], Route: cells[1], ID: cells[2], Observation: cells[3]})
	}
	if len(rows) == 0 {
		t.Fatalf("%s org.tsv has no rows", family)
	}
	return rows
}

// formulaBuilderCompare matches a probe observation against its native row.
// Every key the probe reports is compared, including the 3,899/3,900-character
// rows' evaluated length: the native rows record the 1,300-character
// documented cap (formula_eval_result_length), which Glade enforces.
func formulaBuilderCompare(t *testing.T, family, route, id, nativeJSON, observed string) {
	t.Helper()
	var native, observedMap map[string]any
	if err := json.Unmarshal([]byte(nativeJSON), &native); err != nil {
		t.Fatalf("%s %s %s: native row is not JSON: %q", family, route, id, nativeJSON)
	}
	if err := json.Unmarshal([]byte(observed), &observedMap); err != nil {
		t.Fatalf("%s %s %s: observation is not JSON: %q", family, route, id, observed)
	}
	if !reflect.DeepEqual(native, observedMap) {
		t.Errorf("%s %s %s: native <%s> glade <%s>", family, route, id, nativeJSON, observed)
	}
}

// formulaBuilderCaseIDs keeps the case tables and the captured rows in lockstep.
func formulaBuilderCaseIDs(t *testing.T, family string, cases map[string]bool) {
	t.Helper()
	rows := formulaBuilderNativeRows(t, family)
	seen := map[string]bool{}
	for _, row := range rows {
		seen[row.ID] = true
		if !cases[row.ID] {
			t.Fatalf("%s: org.tsv row %s has no replay case", family, row.ID)
		}
	}
	for id := range cases {
		if !seen[id] {
			t.Fatalf("%s: replay case %s has no org.tsv row", family, id)
		}
	}
}

func formulaBuilderMethodName(id string) string {
	return "observed" + strings.ToUpper(id[:1]) + id[1:]
}

// formulaGlobalsCaseSource returns the row body shared by both routes. The
// emit line differs: System.assert(false) carries the row on the captured
// istest route; System.debug carries it on the anonymous twin.
func formulaGlobalsCaseSource(id, expression string, enabled bool, emit string) string {
	globals := "new List<FormulaEval.FormulaGlobal>()"
	if enabled {
		globals = "FormulaEval.FormulaGlobal.values()"
	}
	return "Map<String,Object> row = new Map<String,Object>();\n" +
		"String stage = 'configure';\n" +
		"try {\n" +
		"    FormulaEval.FormulaBuilder builder = Formula.builder()\n" +
		"        .withType(Account.class)\n" +
		"        .withReturnType(FormulaEval.FormulaReturnType.BOOLEAN)\n" +
		"        .withGlobalVariables(" + globals + ")\n" +
		"        .withFormula(" + conformanceApexString(expression) + ");\n" +
		"    stage = 'build';\n" +
		"    FormulaEval.FormulaInstance formula = builder.build();\n" +
		"    stage = 'evaluate';\n" +
		"    row.put('v', formula.evaluate(new Account()));\n" +
		"} catch (Exception e) {\n" +
		"    row.put('e', new List<Object>{stage, e.getTypeName(), e.getMessage()});\n" +
		"}\n" +
		emit
}

func formulaExpressionLengthCaseSource(id, expression string, emit string) string {
	return "String expression = " + expression + ";\n" +
		"Map<String,Object> row = new Map<String,Object>{'n' => expression.length()};\n" +
		"String stage = 'configure';\n" +
		"try {\n" +
		"    FormulaEval.FormulaBuilder builder = Formula.builder()\n" +
		"        .withType(Account.class)\n" +
		"        .withReturnType(FormulaEval.FormulaReturnType.STRING)\n" +
		"        .withFormula(expression);\n" +
		"    stage = 'build';\n" +
		"    FormulaEval.FormulaInstance formula = builder.build();\n" +
		"    stage = 'evaluate';\n" +
		"    Object value = formula.evaluate(new Account());\n" +
		"    row.put('z', value == null);\n" +
		"    row.put('v', value == null ? null : ((String)value).length());\n" +
		"} catch (Exception e) {\n" +
		"    row.put('e', new List<Object>{stage, e.getTypeName(), e.getMessage()});\n" +
		"}\n" +
		emit
}

// formulaBuilderReplay runs both routes for one family at one API: the @IsTest
// probe class through the test runner (the captured route) and the same row
// bodies as anonymous Apex (the route twin).
func formulaBuilderReplay(t *testing.T, family, class, marker string, api string, rows []formulaBuilderRow, caseSource func(id string, emit string) string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	var methods strings.Builder
	methods.WriteString("@IsTest static void baseline() { System.assertEquals(2, 1 + 1, 'BASELINE|arithmetic'); }\n")
	for _, row := range rows {
		emit := "System.assert(false, " + conformanceApexString(marker+row.ID+"|") + " + JSON.serialize(row));"
		fmt.Fprintf(&methods, "@IsTest static void %s() {\n%s\n}\n", formulaBuilderMethodName(row.ID), caseSource(row.ID, emit))
	}
	classSource := "@IsTest private class " + class + " {\n" + methods.String() + "}\n"
	classPath := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, classPath, classSource)
	writeFile(t, classPath+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}

	// istest route: the captured rows came from a check-only @IsTest deploy.
	run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	observations := map[string]string{}
	baselines := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem == nil {
				baselines++
				continue
			}
			_, rest, marked := strings.Cut(c.Problem.Message, marker)
			if !marked {
				t.Fatalf("%s %s istest %s: no row marker in %q", family, api, c.MethodName, c.Problem.Message)
			}
			id, observation, _ := strings.Cut(rest, "|")
			if observations[id] != "" {
				t.Fatalf("%s %s istest: repeated row %s", family, api, id)
			}
			observations[id] = observation
		}
	}
	if baselines != 1 {
		t.Fatalf("%s %s istest: baseline outcomes = %d", family, api, baselines)
	}
	for _, row := range rows {
		observed, ok := observations[row.ID]
		if !ok {
			t.Fatalf("%s %s istest: row %s did not run", family, api, row.ID)
		}
		formulaBuilderCompare(t, family, "istest", row.ID, row.Observation, observed)
	}

	// anonymous route twin: the same row bodies through anonymous Apex.
	org, err := orgFromIndexWithError(index)
	if err != nil {
		t.Fatal(err)
	}
	org.APIVersion = api
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	for _, row := range rows {
		emit := "System.debug(" + conformanceApexString(marker+row.ID+"|") + " + JSON.serialize(row));"
		program, err := vm.CompileAnonymousWithOptions(caseSource(row.ID, emit), vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := runner.execute(program)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, line := range result.Debug {
			rest, ok := strings.CutPrefix(line, marker)
			if !ok {
				continue
			}
			id, observation, _ := strings.Cut(rest, "|")
			if id != row.ID {
				continue
			}
			found = true
			formulaBuilderCompare(t, family, "anonymous", row.ID, row.Observation, observation)
		}
		if !found {
			t.Fatalf("%s %s anonymous: row %s emitted no observation (debug: %v)", family, api, row.ID, result.Debug)
		}
	}
}

var formulaGlobalsCases = map[string]struct {
	expression string
	enabled    bool
}{
	"on":   {"$User.Id = $User.Id", true},
	"off":  {"$User.Id = $User.Id", false},
	"ton":  {"TRUE", true},
	"toff": {"TRUE", false},
}

// TestFormulaGlobalsNativeConformance replays the formula_globals capture:
// with enabled globals $User.Id = $User.Id builds and evaluates true (the
// empty-globals rejection at the configure stage is the control), at API
// 62.0 and 66.0 on the captured istest route and the anonymous route twin.
func TestFormulaGlobalsNativeConformance(t *testing.T) {
	formulaBuilderCaseIDs(t, "formula_globals", func() map[string]bool {
		cases := map[string]bool{}
		for id := range formulaGlobalsCases {
			cases[id] = true
		}
		return cases
	}())
	rows := formulaBuilderNativeRows(t, "formula_globals")
	runConformanceAPIVersions(t, []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0", "68.0"}, func(t *testing.T, api string) {
		apiRows := []formulaBuilderRow{}
		for _, row := range rows {
			if row.API == api && row.Route == "istest" {
				apiRows = append(apiRows, row)
			}
		}
		if len(apiRows) != len(formulaGlobalsCases) {
			t.Fatalf("formula_globals %s: org.tsv rows = %d", api, len(apiRows))
		}
		formulaBuilderReplay(t, "formula_globals", "FormulaGlobalsProbe", "FG|", api, apiRows, func(id string, emit string) string {
			c := formulaGlobalsCases[id]
			return formulaGlobalsCaseSource(id, c.expression, c.enabled, emit)
		})
	})
}

var formulaExpressionLengthCases = map[string]string{
	"s":     `'"a"'`,
	"m":     `'"a'`,
	"n3899": `'"' + 'a'.repeat(3897) + '"'`,
	"n3900": `'"' + 'a'.repeat(3898) + '"'`,
	"n3901": `'"' + 'a'.repeat(3899) + '"'`,
}

// TestFormulaExpressionLengthNativeConformance replays the
// formula_expression_length capture: expressions up to 3,900 characters build
// and evaluate, 3,901 fails the build with the captured length diagnostic,
// and the short valid and malformed controls keep their own outcomes, at API
// 62.0 and 66.0 on the captured istest route and the anonymous route twin.
func TestFormulaExpressionLengthNativeConformance(t *testing.T) {
	formulaBuilderCaseIDs(t, "formula_expression_length", func() map[string]bool {
		cases := map[string]bool{}
		for id := range formulaExpressionLengthCases {
			cases[id] = true
		}
		return cases
	}())
	rows := formulaBuilderNativeRows(t, "formula_expression_length")
	runConformanceAPIVersions(t, []string{"62.0", "66.0"}, func(t *testing.T, api string) {
		apiRows := []formulaBuilderRow{}
		for _, row := range rows {
			if row.API == api && row.Route == "istest" {
				apiRows = append(apiRows, row)
			}
		}
		if len(apiRows) != len(formulaExpressionLengthCases) {
			t.Fatalf("formula_expression_length %s: org.tsv rows = %d", api, len(apiRows))
		}
		formulaBuilderReplay(t, "formula_expression_length", "FormulaLengthProbe", "FL|", api, apiRows, func(id string, emit string) string {
			return formulaExpressionLengthCaseSource(id, formulaExpressionLengthCases[id], emit)
		})
	})
}
