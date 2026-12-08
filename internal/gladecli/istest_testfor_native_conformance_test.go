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

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestIsTestTestForNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/istest-testfor-diagnostic"
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 20 || lines[0] != "id\tapi\troute\tobservation" {
		t.Fatal("unexpected native rows")
	}
	for i, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 4 || row[0] != "sweep-3dc609b07b497944" || row[1] != fmt.Sprintf("%d.0", 50+i) || row[2] != "metadata-deploy" {
			t.Fatalf("unexpected row %q", line)
		}
		var want struct {
			Success bool `json:"success"`
			Errors  []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &want); err != nil {
			t.Fatal(err)
		}
		t.Run(row[1], func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row[1]))
			for _, name := range []string{"SwpTestFor.cls", "SwpHelper.cls"} {
				source, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", name), string(source))
			}
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode: %v stderr=%s output=%s", err, stderr.String(), out.String())
			}
			var got []string
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					got = append(got, d.Message)
				}
			}
			if (code == 0) != want.Success || len(got) != len(want.Errors) {
				t.Fatalf("native=%+v code=%d errors=%v stderr=%s", want, code, got, stderr.String())
			}
			for i := range got {
				if got[i] != want.Errors[i].Message {
					t.Errorf("native=%q got=%q", want.Errors[i].Message, got[i])
				}
			}
		})
	}
}

// The below-floor request is clamped to API 50. The API 65 critical diagnostic
// comes from the separate ItCrit65 deploy row in apex_release_gates/compile.tsv.
func TestIsTestTestForOutsideCapture(t *testing.T) {
	for _, tc := range []struct{ name, api, annotation, want string }{
		{"below floor", "49.0", "testFor='ApexClass:SwpHelper'", "Annotation property, testFor on IsTest, must be in version 66 or higher"},
		{"empty value", "65.0", "testFor=''", "IsTest is only valid on top-level classes with supported properties"},
		{"comma-only value", "65.0", "testFor=',,'", "IsTest is only valid on top-level classes with supported properties"},
		{"missing name", "65.0", "testFor='ApexClass:'", "IsTest is only valid on top-level classes with supported properties"},
		{"invalid prefix", "65.0", "testFor='Wrong:SwpHelper'", "IsTest is only valid on top-level classes with supported properties"},
		{"other property", "65.0", "critical=true", "Annotation property, critical on IsTest, must be in version 66 or higher"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, tc.api))
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), "@IsTest("+tc.annotation+") private class Probe {}")
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode: %v stderr=%s stdout=%s", err, stderr.String(), out.String())
			}
			var errors []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if code != 1 || len(errors) != 1 || errors[0].Message != tc.want {
				t.Fatalf("expected %q, code=%d diagnostics=%+v", tc.want, code, report.Diagnostics)
			}
		})
	}
}
