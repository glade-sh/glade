package sema

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// One case per rule condition; native rows are cited where they exist and
// the rest pin merge-base behavior.
func TestClassFileNameRuleConditions(t *testing.T) {
	for _, tc := range []struct {
		name string
		api  string // meta apiVersion; "" writes no meta
		file string
		body string
		want string // "" means no GLADESEMA_FILE_NAME diagnostic
	}{
		// NATIVE file-name-match-control internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:127 deploy 67.0
		{name: "exact name", api: "67.0", file: "FnmExact.cls", body: "public class FnmExact {}"},
		// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:4 istest 67.0
		{name: "different name", api: "67.0", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}", want: "FnmPublicDeclared"},
		// NATIVE file-name-mismatch-case-only internal/apextest/testdata/conformance/class_file_name/org.tsv:24 istest 67.0
		{name: "case-only difference", api: "67.0", file: "fnmcasecontrol.cls", body: "public class FnmCaseControl {}", want: "FnmCaseControl"},
		// NATIVE file-name-mismatch-interface internal/apextest/testdata/conformance/class_file_name/org.tsv:16 istest 67.0
		{name: "interface", api: "67.0", file: "FnmIfaceFile.cls", body: "public interface FnmIfaceDeclared {}", want: "FnmIfaceDeclared"},
		// NATIVE file-name-mismatch-enum internal/apextest/testdata/conformance/class_file_name/org.tsv:20 istest 67.0
		{name: "enum", api: "67.0", file: "FnmEnumFile.cls", body: "public enum FnmEnumDeclared { A }", want: "FnmEnumDeclared"},
		// NATIVE file-name-mismatch-istest internal/apextest/testdata/conformance/class_file_name/org.tsv:12 istest 67.0
		{name: "test class", api: "67.0", file: "FnmTestFile.cls", body: "@IsTest public class FnmTestDeclared { @IsTest static void probe() {} }", want: "FnmTestDeclared"},
		// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:2 istest 49.0
		{name: "window floor 49.0", api: "49.0", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}", want: "FnmPublicDeclared"},
		// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name/org.tsv:5 istest 68.0
		{name: "window top 68.0", api: "68.0", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}", want: "FnmPublicDeclared"},
		// Merge base: every native probe had a sidecar; no row shows a bare file.
		{name: "no sidecar", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}"},
		// Merge base: no row shows a sidecar without apiVersion.
		{name: "sidecar without version", api: "-", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}"},
		// Merge base: no row below 49.0.
		{name: "below captured window", api: "48.0", file: "FnmPublicFile.cls", body: "public class FnmPublicDeclared {}"},
		// Merge base: several top-level types in one file is no captured shape.
		{name: "two top-level types", api: "67.0", file: "FnmPairFile.cls", body: "public class FnmFirst {} public class FnmSecond {}"},
		// An inner type's name is never compared with the file.
		{name: "inner type", api: "67.0", file: "FnmOuter.cls", body: "public class FnmOuter { public class FnmInner {} }"},
		// A name in a comment is not the declaration.
		{name: "comment", api: "67.0", file: "FnmCommented.cls", body: "/* public class FnmOther {} */ public class FnmCommented {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, tc.file)
			writeSemaFile(t, path, tc.body)
			switch tc.api {
			case "":
			case "-":
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><status>Active</status></ApexClass>")
			default:
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+tc.api+"</apiVersion></ApexClass>")
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{})
			got := classFileNameFindings(Analyze(index).Diagnostics)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("merge-base shape reported %+v", got)
				}
				return
			}
			message := "File name mismatch with class name: " + tc.want
			if len(got) != 1 || got[0].NativeMessage != message || got[0].Severity != diagnostic.Error ||
				filepath.Base(got[0].File) != tc.file || got[0].NativeLine == nil || *got[0].NativeLine != 0 {
				t.Fatalf("want one %q with no native line; got %+v", message, got)
			}
		})
	}
}

// A trigger whose file name differs from its name is outside this rule.
func TestClassFileNameRuleIgnoresTriggers(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "FnmTriggerFile.trigger")
	writeSemaFile(t, path, "trigger FnmTriggerDeclared on Account (before insert) {}")
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{Objects: []schema.Object{{Name: "Account"}}})
	if got := classFileNameFindings(Analyze(index).Diagnostics); len(got) != 0 {
		t.Fatalf("trigger reported %+v", got)
	}
}

func classFileNameFindings(diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range diagnostics {
		if d.Code == "GLADESEMA_FILE_NAME" {
			out = append(out, d)
		}
	}
	return out
}

// One case per condition of classFileNameBesideOtherErrors: an error in the
// same file drops the mismatch; an error in another file does not.
//
// NATIVE file-name-mismatch-body-error internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:3 istest 67.0
// NATIVE file-name-mismatch internal/apextest/testdata/conformance/class_file_name_combined/org.tsv:15 istest 67.0
func TestClassFileNameRuleYieldsToOtherErrors(t *testing.T) {
	const bodyError = "public class FnmBodyErrDeclared { public static Integer value() { Integer x = 'a'; return x; } }"
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []string // files that keep the mismatch error
	}{
		{name: "body error in the same file", files: map[string]string{"FnmBodyErrFile.cls": bodyError}},
		{name: "body error in another file", files: map[string]string{
			"FnmBodyErrDeclared.cls": bodyError,
			"FnmUsedFile.cls":        "public class FnmUsedDeclared { public static Integer value() { return 3; } }",
		}, want: []string{"FnmUsedFile.cls"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			var paths []string
			for name, body := range tc.files {
				path := filepath.Join(root, name)
				writeSemaFile(t, path, body)
				writeSemaFile(t, path+"-meta.xml", "<ApexClass><apiVersion>67.0</apiVersion></ApexClass>")
				paths = append(paths, path)
			}
			index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: paths}, schema.Schema{})
			result := Analyze(index)
			var bodyErrors int
			for _, d := range result.Diagnostics {
				if base := filepath.Base(d.File); d.Severity == diagnostic.Error && d.Code != "GLADESEMA_FILE_NAME" && (base == "FnmBodyErrFile.cls" || base == "FnmBodyErrDeclared.cls") {
					bodyErrors++
				}
			}
			if bodyErrors == 0 {
				t.Fatalf("body error missing: %+v", result.Diagnostics)
			}
			var got []string
			for _, d := range classFileNameFindings(result.Diagnostics) {
				got = append(got, filepath.Base(d.File))
			}
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("mismatch errors on %v, want %v", got, tc.want)
			}
		})
	}
}
