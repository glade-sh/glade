package playground

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRunnerAnonymousNativeAdmission(t *testing.T) {
	for _, tc := range []struct {
		name, api, file, diagnostic string
		line, column                int
		declaration                 bool
	}{
		{
			name: "child-depth", api: "50.0",
			file:       "soql_child_depth_levels/neighbor-g2-36/36-branch.apex",
			diagnostic: "SOQL statements cannot query aggregate relationships more than 1 level away from the root entity object.",
		},
		{
			name: "inline-version-cutoff", api: "50.0",
			file:        "api50_51_gates/neighbor-g2-34/34-all.apex",
			diagnostic:  "SELECT FIELDS(ALL) FROM Account\n       ^\nERROR at Row:1:Column:8\nThe SOQL FIELDS function is not supported in this version of the API",
			line:        3,
			column:      30,
			declaration: true,
		},
		{
			name: "decimal-constructor", api: "62.0",
			file:       "g2p_payment_gate/cases/bare_decimal_rev.apex",
			diagnostic: "Constructor not defined: [commercepayments.AuthorizationReversalRequest].<Constructor>(Decimal, String)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("../apextest/testdata/conformance", tc.file))
			if err != nil {
				t.Fatal(err)
			}
			ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
			if err != nil {
				t.Fatal(err)
			}
			project := fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, tc.api)
			if err := os.WriteFile(filepath.Join(ws.ProjectRoot, "sfdx-project.json"), []byte(project), 0o600); err != nil {
				t.Fatal(err)
			}
			source := string(data)
			if tc.declaration {
				source = "class G2QueryBox {\n    public void verify() {\n        " + source + "    }\n}\nnew G2QueryBox().verify();\n"
			}
			result, err := NewRunner(ws, RunnerOptions{}).Run(t.Context(), RunRequest{AnonymousBody: source})
			if err != nil {
				t.Fatal(err)
			}
			if result.Status != RunStatusCompileError || len(result.Logs) != 0 || len(result.Diagnostics) != 1 ||
				result.Diagnostics[0].Message != tc.diagnostic {
				t.Fatalf("status = %q, logs = %q, diagnostics = %+v, want %q",
					result.Status, result.Logs, result.Diagnostics, tc.diagnostic)
			}
			if tc.line != 0 && (result.Diagnostics[0].Line != tc.line || result.Diagnostics[0].Column != tc.column) {
				t.Fatalf("diagnostic = %+v, want %d:%d", result.Diagnostics[0], tc.line, tc.column)
			}
		})
	}
}

func TestRunnerAnonymousPrefixInMethod(t *testing.T) {
	ws, err := OpenWorkspace(WorkspaceOptions{DataRoot: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		"void bump(List<Integer> xs) { ++xs[0]; } List<Integer> vals = new List<Integer>{1}; bump(vals); System.assertEquals(2, vals[0]);",
		"List<Integer> unused, xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);",
	} {
		result, err := NewRunner(ws, RunnerOptions{}).Run(t.Context(), RunRequest{AnonymousBody: source})
		if err != nil || result.Status != RunStatusPass {
			t.Fatalf("run: %v %s %+v", err, result.Status, result.Diagnostics)
		}
	}
}
