package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestAuraScopeDiagnosticColumnNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/aura-scope-diagnostic-column"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 20 || lines[0] != "id\tapi\troute\tobservation" {
		t.Fatal("unexpected native rows")
	}
	source, err := os.ReadFile(filepath.Join(dir, "AuraScope.cls"))
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 4 || row[0] != "floor50-more-aura-scope" || row[1] != fmt.Sprintf("%d.0", 50+i) {
			t.Fatalf("invalid row %q", line)
		}
		t.Run(row[1], func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row[1]))
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/AuraScope.cls"), string(source))
			observation := []byte(strings.ReplaceAll(row[3], `\"`, `"`))
			if row[2] == "istest" {
				var want []struct {
					Exception string `json:"exception_type"`
					Message   string `json:"message"`
					Method    string `json:"method"`
					Status    string `json:"status"`
				}
				if err := json.Unmarshal(observation, &want); err != nil || len(want) != 1 {
					t.Fatalf("native observation %v", err)
				}
				index, err := loadIndex(root)
				if err != nil || index.HasErrors() {
					t.Fatalf("index %v %v", err, index.Diagnostics)
				}
				run := apextest.Run(index, apextest.Options{SelectedClasses: []string{"AuraScope"}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected run %+v", run)
				}
				c := run.Suites[0].Cases[0]
				if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != want[0].Exception || c.Problem.Message != want[0].Message || c.MethodName != want[0].Method || want[0].Status != "fail" {
					t.Fatalf("native=%+v got=%+v", want[0], c)
				}
				return
			}
			if row[2] != "test-deploy" {
				t.Fatalf("unexpected route %s", row[2])
			}
			var want struct {
				Success bool   `json:"success"`
				Message string `json:"message"`
				Line    int    `json:"line"`
				Column  int    `json:"column"`
			}
			if err := json.Unmarshal(observation, &want); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode %v stderr=%s out=%s", err, stderr.String(), out.String())
			}
			var errors []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if code != 1 || want.Success || len(errors) != 1 || errors[0].Range == nil {
				t.Fatalf("native=%+v code=%d errors=%+v", want, code, errors)
			}
			d := errors[0]
			if d.Message != want.Message || d.Range.Start.Line != want.Line || d.Range.Start.Column != want.Column {
				t.Errorf("native=%+v got=%+v range=%+v", want, d, d.Range)
			}
		})
	}
}

// The invalid-value shape has the same diagnostic as origin/main at both
// sides of the measured boundary, and a cacheable-only method stays valid.
func TestAuraScopeOutsideCapture(t *testing.T) {
	for _, api := range []string{"54.0", "55.0"} {
		for _, tc := range []struct{ name, args, want string }{
			{"invalid scope", "scope='invalid'", "AuraEnabled is only valid on methods, fields, and properties with supported property values"},
			{"cacheable only", "cacheable=true", ""},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				root := t.TempDir()
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
				writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), "public class Probe { @AuraEnabled("+tc.args+") public static String probe() { return 'ok'; } }")
				var out, stderr bytes.Buffer
				code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
				var report diagnostic.Report
				if err := json.Unmarshal(out.Bytes(), &report); err != nil {
					t.Fatalf("decode %v: %s", err, stderr.String())
				}
				var errors []diagnostic.Diagnostic
				for _, d := range report.Diagnostics {
					if d.Severity == diagnostic.Error {
						errors = append(errors, d)
					}
				}
				if tc.want == "" {
					if code != 0 || len(errors) != 0 {
						t.Fatalf("code=%d errors=%+v", code, errors)
					}
					return
				}
				if code != 1 || len(errors) != 1 || errors[0].Message != tc.want {
					t.Fatalf("want %q code=%d errors=%+v", tc.want, code, errors)
				}
			})
		}
	}
}

// annotation-neighbors/org.tsv captures the String method at API 56.
// g2p_annotations/org.tsv captures the parameterless void method at API 62.
func TestAuraScopeSavedMethodSignatures(t *testing.T) {
	const combination = "Invalid combination of values for properties cacheable and scope on AuraEnabled"
	for _, tc := range []struct{ api, method, message string }{
		{"56.0", "public static String probe() { return 'ok'; }", "Invalid combination of values for properties cacheable and scope on AuraEnabled"},
		{"62.0", "public static void probe(Integer value) {}", ""},
		{"62.0", "public static void probe() {}", combination},
	} {
		t.Run(tc.api+tc.method, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, tc.api))
			source := "public class Probe { @AuraEnabled(scope='global') " + tc.method + " }"
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), source)
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode %v: %s", err, stderr.String())
			}
			if tc.message == "" {
				if code != 0 || len(report.Diagnostics) != 0 {
					t.Fatalf("code=%d diagnostics=%+v", code, report.Diagnostics)
				}
				return
			}
			if code != 1 || len(report.Diagnostics) != 1 {
				t.Fatalf("code=%d diagnostics=%+v", code, report.Diagnostics)
			}
			d := report.Diagnostics[0]
			if d.Severity != diagnostic.Error || d.Message != tc.message || d.Range == nil || d.Range.Start.Line != 1 || d.Range.Start.Column != strings.Index(source, "scope=")+1 {
				t.Fatalf("want %q at the scope property; got %+v", tc.message, d)
			}
		})
	}
}
