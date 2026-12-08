package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestAuraOverloadDiagnosticsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/aura-overload-diagnostics"
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 39 || lines[0] != "id\tapi\troute\tobservation" {
		t.Fatal("unexpected native rows")
	}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 4 || row[1] != fmt.Sprintf("%d.0", 50+i%19) {
			t.Fatalf("invalid row %q", line)
		}
		name := "AuraOverloads"
		if i >= 19 {
			name = "SwpAuraOverloads"
		}
		t.Run(name+"/"+row[1], func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row[1]))
			source, err := os.ReadFile(filepath.Join(dir, name+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), string(source))
			observation := []byte(strings.ReplaceAll(row[3], `\"`, `"`))
			if row[2] == "istest" {
				var want []struct {
					Exception string `json:"exception_type"`
					Message   string `json:"message"`
					Method    string `json:"method"`
					Status    string `json:"status"`
				}
				if err := json.Unmarshal(observation, &want); err != nil || len(want) != 1 {
					t.Fatalf("invalid native observation: %v", err)
				}
				index, err := loadIndex(root)
				if err != nil || index.HasErrors() {
					t.Fatalf("index %v %v", err, index.Diagnostics)
				}
				run := apextest.Run(index, apextest.Options{SelectedClasses: []string{name}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected run %+v", run)
				}
				c := run.Suites[0].Cases[0]
				if c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != want[0].Exception || c.Problem.Message != want[0].Message || c.MethodName != want[0].Method || want[0].Status != "fail" {
					t.Fatalf("native=%+v got=%+v", want[0], c)
				}
				return
			}
			if row[2] != "metadata-deploy" && row[2] != "test-deploy" {
				t.Fatalf("unexpected route %s", row[2])
			}
			var want struct {
				Success     bool `json:"success"`
				Diagnostics []struct {
					Message string `json:"message"`
					Line    int    `json:"line"`
					Column  int    `json:"column"`
				} `json:"diagnostics"`
				Errors []struct {
					Message string `json:"message"`
				} `json:"errors"`
			}
			if err := json.Unmarshal(observation, &want); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode: %v stderr=%s out=%s", err, stderr.String(), out.String())
			}
			var actual []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					actual = append(actual, d)
				}
			}
			if (code == 0) != want.Success {
				t.Fatalf("native success=%t code=%d errors=%+v", want.Success, code, actual)
			}
			if row[2] == "metadata-deploy" {
				var got, expected []string
				for _, d := range actual {
					got = append(got, d.Message)
				}
				for _, d := range want.Errors {
					expected = append(expected, d.Message)
				}
				if !reflect.DeepEqual(got, expected) {
					t.Fatalf("native=%v got=%v", expected, got)
				}
				return
			}
			if len(actual) != len(want.Diagnostics) {
				t.Fatalf("native=%+v got=%+v", want.Diagnostics, actual)
			}
			for j, d := range actual {
				w := want.Diagnostics[j]
				if d.Range == nil || d.Message != w.Message || d.Range.Start.Line != w.Line || d.Range.Start.Column != w.Column {
					t.Errorf("native=%+v got=%+v", w, d)
				}
			}
		})
	}
}

// These unobserved shapes retain origin/main's result and diagnostic.
func TestAuraOverloadDiagnosticsOutsideCapture(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"different parameters", `public class Probe { @AuraEnabled public static String ping() { return ''; } @AuraEnabled public static String ping(String s) { return s; } }`, "AuraEnabled methods cannot be overloaded: ping"},
		{"three aura methods", `public class Probe { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } @AuraEnabled public static String ping(Boolean b) { return ''; } }`, "AuraEnabled methods cannot be overloaded: ping"},
		{"uncaptured unannotated overload", `public class Probe { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } public static String ping(Decimal d) { return ''; } }`, "AuraEnabled methods cannot be overloaded: ping"},
		{"extra unannotated overload", `public class Probe { @AuraEnabled public static String ping(String s) { return s; } @AuraEnabled public static String ping(Integer i) { return ''; } public static String ping(Boolean b) { return ''; } public static String ping(Decimal d) { return ''; } }`, "AuraEnabled methods cannot be overloaded: ping"},
		{"one aura method", `public class Probe { @AuraEnabled public static String ping(String s) { return s; } public static String ping(Integer i) { return ''; } }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"55.0"}`)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), tc.source)
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode %v stderr=%s", err, stderr.String())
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
