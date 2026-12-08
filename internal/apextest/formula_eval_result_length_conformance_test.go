package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Native rows for the FormulaEval STRING evaluation-result length
// (formula_eval_result_length, anonymous route, captured at 62.0 and 67.0):
// a formula expression whose evaluated text result exceeds 1,300 characters
// evaluates to exactly its first 1,300 characters, at both captured API
// versions. A 1,299- or 1,300-character literal evaluates to its full
// length; a 1,301-character literal, the 3,897/3,898-character literals from
// the formula_expression_length family, a literal whose last character is
// distinct and a concatenation of two 1,899-character literals all evaluate
// to 1,300 characters — so the cap is on the evaluated result (not per
// literal) and keeps the result's prefix. This is the documented "maximum
// displayed characters after an evaluation of a formula expression: 1,300"
// (Salesforce Help) and closes the round-2 L-01 lead: the archived C13
// v:1300 rows used this fixture's exact probe source, so the native row was
// platform behavior, not capture drift.
func TestFormulaEvalResultLengthNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "formula_eval_result_length")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) != 16 {
		t.Fatalf("incomplete native matrix: %d rows", len(rows))
	}
	perAPI := map[string][][]string{}
	for _, row := range rows {
		if row[2] != "anonymous" || row[3] != "True" || row[4] != "True" || row[8] != "0" {
			t.Fatalf("unexpected native row %q", row)
		}
		perAPI[row[1]] = append(perAPI[row[1]], row)
	}
	if len(perAPI["62.0"]) != 8 || len(perAPI["67.0"]) != 8 {
		t.Fatalf("incomplete native matrix: 62.0 has %d rows, 67.0 has %d", len(perAPI["62.0"]), len(perAPI["67.0"]))
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "force-app", "main", "default"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	runConformanceAPIVersions(t, []string{"62.0", "67.0"}, func(t *testing.T, api string) {
		org, err := orgFromIndexWithError(index)
		if err != nil {
			t.Fatal(err)
		}
		org.APIVersion = api
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		for _, row := range perAPI[api] {
			id, outcome := row[0], row[5]
			t.Run(id+"@"+api, func(t *testing.T) {
				source, err := os.ReadFile(filepath.Join(dir, id+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(string(source), vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				result, err := runner.execute(program)
				if err != nil {
					t.Fatalf("native ran %s@%s; Glade: %v", id, api, err)
				}
				observation := ""
				for _, line := range result.Debug {
					if rest, ok := strings.CutPrefix(line, "CAPTURE|evalLength|"); ok {
						observation = rest
						break
					}
				}
				if observation == "" {
					t.Fatalf("%s@%s emitted no observation (debug: %v)", id, api, result.Debug)
				}
				nativeJSON, ok := strings.CutPrefix(outcome, "CAPTURE|evalLength|")
				if !ok {
					t.Fatalf("%s@%s: native row %q is not a capture marker", id, api, outcome)
				}
				formulaEvalResultLengthCompare(t, id, api, nativeJSON, observation)
			})
		}
	})
}

// formulaEvalResultLengthCompare matches the probe observation against the
// native row's JSON: the evaluated length, prefix and suffix characters and
// the expression length must all agree.
func formulaEvalResultLengthCompare(t *testing.T, id, api, nativeJSON, observed string) {
	t.Helper()
	var native, observedMap map[string]any
	if err := json.Unmarshal([]byte(nativeJSON), &native); err != nil {
		t.Fatalf("%s@%s: native row is not JSON: %q", id, api, nativeJSON)
	}
	if err := json.Unmarshal([]byte(observed), &observedMap); err != nil {
		t.Fatalf("%s@%s: observation is not JSON: %q", id, api, observed)
	}
	delete(native, "e")
	delete(observedMap, "e")
	if !reflect.DeepEqual(native, observedMap) {
		t.Errorf("%s@%s: native <%s> glade <%s>", id, api, nativeJSON, observed)
	}
}
