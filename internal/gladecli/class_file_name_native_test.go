package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/testutil"
)

type classFileNameProblem struct {
	File    string
	Message string
}

// classFileNameProject writes an sfdx project at api holding the given
// classes (file base name -> source), each with its own meta at api.
func classFileNameProject(t *testing.T, api string, classes map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	for name, source := range classes {
		writeTestFile(t, filepath.Join(dir, name+".cls"), source)
		writeTestFile(t, filepath.Join(dir, name+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	return root
}

func classFileNameCheck(t *testing.T, root string) (int, []classFileNameProblem) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--no-progress", "--json"}, &out, &stderr)
	var report diagnostic.Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode compile report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	var errors []classFileNameProblem
	for _, d := range report.Diagnostics {
		if d.Severity == diagnostic.Error {
			errors = append(errors, classFileNameProblem{File: filepath.Base(d.File), Message: d.Message})
		}
	}
	return code, errors
}

const classFileNameBystander = "@IsTest private class FnmBystanderTest { @IsTest static void probe() { System.assertEquals(2, 'ok'.length()); } }"

// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:2 istest 49.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:4 istest 67.0
// NATIVE file-name-mismatch-global internal/apextest/testdata/conformance/class_file_name/org.tsv:6 istest 49.0
// NATIVE file-name-mismatch-istest internal/apextest/testdata/conformance/class_file_name/org.tsv:12 istest 67.0
// NATIVE file-name-mismatch-interface internal/apextest/testdata/conformance/class_file_name/org.tsv:16 istest 67.0
// NATIVE file-name-mismatch-enum internal/apextest/testdata/conformance/class_file_name/org.tsv:20 istest 67.0
// NATIVE file-name-mismatch-case-only internal/apextest/testdata/conformance/class_file_name/org.tsv:24 istest 67.0
// NATIVE file-name-mismatch-sharing internal/apextest/testdata/conformance/class_file_name/org.tsv:29 istest 68.0
//
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:3 istest 50.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:13 istest 67.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/class_file_name_combined/deploy-phase.tsv:22 istest 68.0
//
// A deploy at 49.0, 50.0, 67.0 and 68.0 rejected every probe file whose one
// top-level declaration (public, global, with sharing, @IsTest, interface or
// enum) is not named exactly like the file, including a case-only difference.
// A class that names the declared type, deployed with the rejected file,
// compiled (deploy-phase.tsv), so check reports the one error only.
// Each row is replayed on the check route and on the test route.
func TestClassFileNameMismatchNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/class_file_name"
	rows := testutil.ReadCaptureTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 29 {
		t.Fatalf("rows=%d want 28 plus header", len(rows))
	}
	for _, row := range rows[1:] {
		id, api, outcome := row[0], row[1], row[5]
		if row[2] != "istest" || row[3] != "false" || row[6] != api {
			t.Fatalf("unexpected native row %v", row)
		}
		message, ok := strings.CutPrefix(outcome, id+": ")
		if !ok || !strings.HasPrefix(message, "File name mismatch with class name: ") {
			t.Fatalf("unexpected native outcome %q", outcome)
		}
		declared := strings.TrimPrefix(message, "File name mismatch with class name: ")
		t.Run(id+"/"+api, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(fixture, "classes", id+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			classes := map[string]string{id: string(source), "FnmBystanderTest": classFileNameBystander}
			if id != "FnmTestFile" {
				// A test that names the declared type, so the test route
				// reaches the rejected file.
				classes["FnmCallerTest"] = "@IsTest private class FnmCallerTest { @IsTest static void probe() { " + declared + " value; System.assertEquals(null, value); } }"
			}
			root := classFileNameProject(t, api, classes)
			code, problems := classFileNameCheck(t, root)
			want := []classFileNameProblem{{File: id + ".cls", Message: message}}
			if code != 1 || fmt.Sprint(problems) != fmt.Sprint(want) {
				t.Fatalf("native %s rejected %+v; Glade exit=%d errors=%+v", api, want, code, problems)
			}
			// The rejected test class reports its own error. A caller compiles
			// against an org the rejected file never reached, so it reports
			// the unknown name (class_file_name_combined/org.tsv:20-22).
			selected, wantProblem := "FnmCallerTest", "Invalid type: "+declared
			if id == "FnmTestFile" {
				selected, wantProblem = declared, "GLADESEMA_FILE_NAME: "+message
			}
			result := runSemaNativeTest(t, root, selected, 1)
			if result.Status != testreport.StatusCompileError || result.Problem == nil || !strings.Contains(result.Problem.ResultMessage(), wantProblem) {
				t.Fatalf("native compile failure %q; Glade status=%s problem=%+v", wantProblem, result.Status, result.Problem)
			}
		})
	}
}

// NATIVE file-name-mismatch internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:6 deploy 50.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:125 deploy 67.0
// NATIVE file-name-match-control internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:134 deploy 68.0
//
// The archived companion shadow.cls declares ActivationTarget. Every API from
// 50.0 through 68.0 rejected it under that file name and accepted the same
// source as ActivationTarget.cls.
func TestClassFileNameReferenceOnlyCompanionNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/reference_only_names"
	source, err := os.ReadFile(filepath.Join(fixture, "shadow.cls"))
	if err != nil {
		t.Fatal(err)
	}
	rejected, accepted := map[string]string{}, map[string]bool{}
	for _, row := range testutil.ReadCaptureTSV(t, filepath.Join(fixture, "deploy-org.tsv"))[1:] {
		switch {
		case row[1] == "companions" && row[2] == "shadow":
			if row[3] != "Failed" || row[4] != "-" || row[5] != "-" {
				t.Fatalf("unexpected companion row %v", row)
			}
			rejected[row[0]] = row[6]
		case row[1] == "filename-control" && row[2] == "ActivationTarget":
			accepted[row[0]] = row[3] == "Succeeded"
		}
	}
	if len(rejected) != 19 || len(accepted) != 19 {
		t.Fatalf("rows rejected=%d accepted=%d, want 19 each", len(rejected), len(accepted))
	}
	for api, message := range rejected {
		t.Run(api, func(t *testing.T) {
			if !accepted[api] {
				t.Fatalf("missing native control at %s", api)
			}
			code, problems := classFileNameCheck(t, classFileNameProject(t, api, map[string]string{"shadow": string(source)}))
			if want := []classFileNameProblem{{File: "shadow.cls", Message: message}}; code != 1 || fmt.Sprint(problems) != fmt.Sprint(want) {
				t.Fatalf("native rejected %+v; Glade exit=%d errors=%+v", want, code, problems)
			}
			if code, problems := classFileNameCheck(t, classFileNameProject(t, api, map[string]string{"ActivationTarget": string(source)})); code != 0 || len(problems) != 0 {
				t.Fatalf("native accepted ActivationTarget.cls; Glade exit=%d errors=%+v", code, problems)
			}
		})
	}
}

// No native row covers these routes; each keeps the dependency-scoped gate's
// merge-base handling of an invalid class, with the new error as the cause.
func TestClassFileNameMismatchGateRoutes(t *testing.T) {
	for _, api := range []string{"50.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := classFileNameProject(t, api, map[string]string{
				"FnmRouteFile":     "public class FnmRouteDeclared { public static Integer value() { return 1; } }",
				"FnmBystanderTest": classFileNameBystander,
			})
			// An unrelated test still runs and passes.
			if result := runSemaNativeTest(t, root, "FnmBystanderTest", 1); result.Status != testreport.StatusPass {
				t.Fatalf("unrelated test status=%s problem=%+v", result.Status, result.Problem)
			}
			exec := func(source string) error {
				return runExec(context.Background(), []string{"--project", root, "--json", source}, io.Discard)
			}
			// Anonymous Apex that does not name the class runs.
			if err := exec("System.assertEquals(2, 'ok'.length());"); err != nil {
				t.Fatalf("exec with unrelated mismatched class: %v", err)
			}
			// Anonymous Apex that names the class is rejected.
			if err := exec("System.assertEquals(1, FnmRouteDeclared.value());"); err == nil {
				t.Fatal("exec naming the mismatched class succeeded")
			}
		})
	}
}
