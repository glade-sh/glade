package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
)

const (
	classFileNameCombinedFixture = "../apextest/testdata/conformance/class_file_name_combined"
	classFileNameMismatchPrefix  = "File name mismatch with class name: "
)

// classFileNameCombinedProject writes every probe class of the combined
// capture into one project at api, as the capture deployed them together.
func classFileNameCombinedProject(t *testing.T, api string) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(classFileNameCombinedFixture, "classes"))
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, entry := range entries {
		source, err := os.ReadFile(filepath.Join(classFileNameCombinedFixture, "classes", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		classes[strings.TrimSuffix(entry.Name(), ".cls")] = string(source)
	}
	if len(classes) != 7 {
		t.Fatalf("probe classes=%d want 7", len(classes))
	}
	return classFileNameProject(t, api, classes)
}

// classFileNameErrorsByFile runs check and returns each file's error
// messages, preferring the native compiler text where Glade keeps one.
func classFileNameErrorsByFile(t *testing.T, root string) map[string][]string {
	t.Helper()
	var out, stderr bytes.Buffer
	Run(context.Background(), []string{"check", "--project", root, "--no-progress", "--json"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode compile report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	got := map[string][]string{}
	for _, d := range report.Diagnostics {
		if d.Severity != diagnostic.Error {
			continue
		}
		message := d.NativeMessage
		if message == "" {
			message = d.Message
		}
		file := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		got[file] = append(got[file], message)
	}
	for _, messages := range got {
		sort.Strings(messages)
	}
	return got
}

// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:2 istest 50.0
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:3 istest 67.0
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:4 istest 68.0
// NATIVE file-name-mismatch-syntax-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:5 istest 50.0
// NATIVE file-name-mismatch-syntax-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:6 istest 67.0
// NATIVE file-name-mismatch-syntax-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:7 istest 68.0
// NATIVE file-name-mismatch-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:8 istest 50.0
// NATIVE file-name-mismatch-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:9 istest 67.0
// NATIVE file-name-mismatch-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:10 istest 68.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:14 istest 50.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:15 istest 67.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:16 istest 68.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:3 istest 50.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:13 istest 67.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:22 istest 68.0
//
// The capture deployed all seven probe classes together at each API
// (deploy-phase.tsv, deploy "all-files"). A file with a body or syntax error
// reports only that error. A mismatched file whose declared name is also a
// real file's name reports the mismatch. FnmCallerUse and FnmCallerUseTest,
// which call the rejected file's declared type, compiled. The org.tsv rows
// for those two callers (17-22) come from the retry deploy without the
// failed files ("without-failed"), and FnmAnonUse (23-25) ran against an
// org those files never reached. Both show the declared type absent, not
// rejected beside its caller.
//
// Known gap, kept at merge base: Salesforce also rejects FnmDupTarget.cls
// with "Type name already in use: FnmDupTarget" (org.tsv:11-13). Glade only
// warns there, before and after this branch.
func TestClassFileNameCombinedNativeConformance(t *testing.T) {
	phases := testutil.ReadCaptureTSV(t, filepath.Join(classFileNameCombinedFixture, "deploy-phase.tsv"))
	if len(phases) != 28 {
		t.Fatalf("deploy-phase rows=%d want 27 plus header", len(phases))
	}
	want := map[string]map[string][]string{}
	for _, row := range phases[1:] {
		api, deploy, status, component, problem := row[0], row[1], row[2], row[3], row[4]
		if deploy != "all-files" {
			continue
		}
		if want[api] == nil {
			want[api] = map[string][]string{}
		}
		if status == "failed" {
			want[api][component] = []string{problem}
		}
	}
	if len(want) != 3 {
		t.Fatalf("all-files APIs=%d want 3", len(want))
	}
	for api, failed := range want {
		t.Run(api, func(t *testing.T) {
			// Known gap above: merge base reports no error on FnmDupTarget.
			if failed["FnmDupTarget"][0] != "Type name already in use: FnmDupTarget" {
				t.Fatalf("unexpected native FnmDupTarget row %v", failed["FnmDupTarget"])
			}
			delete(failed, "FnmDupTarget")
			got := classFileNameErrorsByFile(t, classFileNameCombinedProject(t, api))
			if len(got) != len(failed) {
				t.Fatalf("native failed %v; Glade errors %v", failed, got)
			}
			for file, messages := range failed {
				// The body and syntax error texts belong to other rules; this
				// rule decides only that such a file reports one error and no
				// mismatch.
				exact := strings.HasPrefix(messages[0], classFileNameMismatchPrefix)
				if exact && strings.Join(got[file], "|") != strings.Join(messages, "|") ||
					!exact && (len(got[file]) != 1 || strings.HasPrefix(got[file][0], classFileNameMismatchPrefix)) {
					t.Fatalf("%s: native %q; Glade %q (all %v)", file, messages, got[file], got)
				}
			}
		})
	}
}

// NATIVE file-name-mismatch-anonymous-use internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:23 anonymous 50.0
// NATIVE file-name-mismatch-anonymous-use internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:24 anonymous 67.0
// NATIVE file-name-mismatch-anonymous-use internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:25 anonymous 68.0
// NATIVE file-name-mismatch-anonymous-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:26 anonymous 50.0
// NATIVE file-name-mismatch-anonymous-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:27 anonymous 67.0
// NATIVE file-name-mismatch-anonymous-namesake internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:28 anonymous 68.0
//
// Anonymous Apex that calls a type declared only by a rejected file, or the
// namesake of one, fails to compile and prints nothing. The org reports the
// missing type, because the rejected file never reached it; Glade's
// dependency gate names the rejected file's own error instead, as it does
// for every invalid class. Only that message differs.
//
// No native row: a test that calls the rejected type. The deploy fails as a
// whole, so Salesforce runs no test; Glade keeps its merge-base dependency
// gate result.
func TestClassFileNameCombinedRoutes(t *testing.T) {
	rows := testutil.ReadCaptureTSV(t, filepath.Join(classFileNameCombinedFixture, "org.tsv"))
	if len(rows) != 28 {
		t.Fatalf("rows=%d want 27 plus header", len(rows))
	}
	for _, row := range rows[22:] {
		id, api := row[0], row[1]
		if row[2] != "anonymous" || !strings.EqualFold(row[3], "false") {
			t.Fatalf("unexpected native anonymous row %v", row)
		}
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(classFileNameCombinedFixture, "anonymous", id+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := classFileNameCombinedProject(t, api)
			var out bytes.Buffer
			err = runExec(context.Background(), []string{"--project", root, "--json", string(source)}, &out)
			if err == nil || strings.Contains(out.String(), "OBS ") {
				t.Fatalf("native did not compile %q; Glade err=%v out=%s", row[5], err, out.String())
			}
		})
	}
	for _, api := range []string{"50.0", "67.0", "68.0"} {
		t.Run("FnmCallerUseTest/"+api, func(t *testing.T) {
			result := runSemaNativeTest(t, classFileNameCombinedProject(t, api), "FnmCallerUseTest", 1)
			// The project also holds a parse error, so the gate lists every
			// project error; the rejected callee's mismatch is among them.
			wantProblem := "FnmUsedFile.cls:1:1: GLADESEMA_FILE_NAME: File name mismatch with class name: FnmUsedDeclared"
			if result.Status != testreport.StatusCompileError || result.Problem == nil || !strings.Contains(result.Problem.ResultMessage(), wantProblem) {
				t.Fatalf("gate problem %q; Glade status=%s problem=%+v", wantProblem, result.Status, result.Problem)
			}
		})
	}
}

// A test class that uses the name a mismatched file declares is not rejected
// beside that file, only for the name the rejected file never declared.
//
// NATIVE file-name-mismatch-caller internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:20 istest 50.0
// NATIVE file-name-mismatch-caller internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:21 istest 67.0
// NATIVE file-name-mismatch-caller internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:22 istest 68.0
func TestClassFileNameCallerTestReportsMissingName(t *testing.T) {
	classes := map[string]string{}
	for _, name := range []string{"FnmUsedFile", "FnmCallerUseTest"} {
		source, err := os.ReadFile(filepath.Join(classFileNameCombinedFixture, "classes", name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(source)
	}
	for _, api := range []string{"50.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			result := runSemaNativeTest(t, classFileNameProject(t, api, classes), "FnmCallerUseTest", 1)
			if result.Status != testreport.StatusCompileError || result.Problem == nil {
				t.Fatalf("status=%s problem=%+v", result.Status, result.Problem)
			}
			if message := result.Problem.ResultMessage(); !strings.Contains(message, "Variable does not exist: FnmUsedDeclared") || strings.Contains(message, "Dependent class is invalid") {
				t.Fatalf("problem %q", message)
			}
		})
	}
}
