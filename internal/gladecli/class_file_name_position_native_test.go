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
	"github.com/glade-sh/glade/internal/testutil"
)

// classFileNameCheckRows runs check --json and returns the raw error rows by
// project-relative file, so a test can see which keys a row carries.
func classFileNameCheckRows(t *testing.T, root string) (int, map[string][]map[string]any) {
	t.Helper()
	var out, stderr bytes.Buffer
	code := Run(context.Background(), []string{"check", "--project", root, "--no-progress", "--json"}, &out, &stderr)
	var report struct {
		Diagnostics []map[string]any `json:"diagnostics"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("decode check report: %v\n%s\n%s", err, out.String(), stderr.String())
	}
	rows := make(map[string][]map[string]any)
	for _, row := range report.Diagnostics {
		if row["severity"] == string(diagnostic.Error) {
			file, _ := row["file"].(string)
			rows[file] = append(rows[file], row)
		}
	}
	return code, rows
}

func classFileNameHasPosition(row map[string]any) (line, column bool) {
	_, line = row["line"]
	_, column = row["column"]
	return line, column
}

// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:2 deploy 49.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:9 deploy 50.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:16 deploy 67.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:23 deploy 68.0
// NATIVE file-name-mismatch-no-position-namesake internal/apextest/testdata/conformance/class_file_name_position/org.tsv:31 deploy 50.0
// NATIVE file-name-mismatch-no-position-used internal/apextest/testdata/conformance/class_file_name_position/org.tsv:41 deploy 67.0
// NATIVE other-error-has-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:30 deploy 50.0
// NATIVE other-error-has-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:40 deploy 67.0
// NATIVE other-error-has-position internal/apextest/testdata/conformance/class_file_name_position/org.tsv:47 deploy 68.0
//
// The deploys at 49.0, 50.0, 67.0 and 68.0 reported every file-name mismatch
// as a component failure with no lineNumber and no columnNumber. The body
// and syntax errors in the same deploys carried both. check --json reports
// the mismatch row without line and column, and keeps both on the other
// errors.
func TestClassFileNamePositionNativeConformance(t *testing.T) {
	const conformance = "../apextest/testdata/conformance"
	rows := testutil.ReadCaptureTSV(t, filepath.Join(conformance, "class_file_name_position", "org.tsv"))
	if len(rows) != 50 {
		t.Fatalf("rows=%d want 49 plus header", len(rows))
	}
	type deploy struct {
		code int
		rows map[string][]map[string]any
	}
	checked := make(map[string]deploy)
	mismatches, positioned := 0, 0
	for i, row := range rows[1:] {
		capture, api, phase, component, file, line, column, problem := row[0], row[1], row[2], row[3], row[4], row[5], row[6], row[7]
		if phase != "all-files" {
			// The retry deployed without the rejected files; check has no
			// such project. Its rows only show that other errors have a
			// position.
			if line == "-" || column == "-" || strings.HasPrefix(problem, classFileNameMismatchPrefix) {
				t.Fatalf("unexpected retry row %v", row)
			}
			continue
		}
		mismatch := strings.HasPrefix(problem, classFileNameMismatchPrefix)
		if mismatch != (line == "-") || mismatch != (column == "-") || file != "classes/"+component+".cls" {
			t.Fatalf("unexpected native row %v", row)
		}
		t.Run(fmt.Sprintf("%s/%s/%s", capture, api, component), func(t *testing.T) {
			key := capture + "/" + api
			result, ok := checked[key]
			if !ok {
				dir := filepath.Join(conformance, capture, "classes")
				entries, err := os.ReadDir(dir)
				if err != nil {
					t.Fatal(err)
				}
				classes := make(map[string]string)
				for _, entry := range entries {
					source, err := os.ReadFile(filepath.Join(dir, entry.Name()))
					if err != nil {
						t.Fatal(err)
					}
					classes[strings.TrimSuffix(entry.Name(), ".cls")] = string(source)
				}
				result.code, result.rows = classFileNameCheckRows(t, classFileNameProject(t, api, classes))
				checked[key] = result
			}
			got := result.rows["force-app/main/default/"+file]
			if !mismatch {
				// Body and syntax errors keep both keys. The namesake's
				// duplicate-type failure is a separate known gap in Glade.
				for _, d := range got {
					if hasLine, hasColumn := classFileNameHasPosition(d); !hasLine || !hasColumn {
						t.Fatalf("org.tsv:%d native %s at %s:%s; Glade row has no position: %v", i+2, problem, line, column, d)
					}
					positioned++
				}
				return
			}
			mismatches++
			if result.code != 1 || len(got) != 1 || got[0]["message"] != problem || got[0]["range"] == nil {
				t.Fatalf("org.tsv:%d native rejected %s with %q; Glade exit=%d rows=%v", i+2, file, problem, result.code, got)
			}
			if hasLine, hasColumn := classFileNameHasPosition(got[0]); hasLine || hasColumn {
				t.Fatalf("org.tsv:%d native reports %q with no line or column; Glade line=%v column=%v", i+2, problem, got[0]["line"], got[0]["column"])
			}
		})
	}
	if mismatches != 34 || positioned != 6 {
		t.Fatalf("checked mismatches=%d positioned=%d, want 34 and 6", mismatches, positioned)
	}
}

// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:6 deploy 50.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:90 deploy 62.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:125 deploy 67.0
// NATIVE file-name-mismatch-no-position internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:132 deploy 68.0
// NATIVE file-name-mismatch-dependent-compiles internal/apextest/testdata/conformance/reference_only_names/deploy-org.tsv:126 deploy 67.0
//
// Every API from 50.0 through 68.0 rejected shadow.cls with no position.
// MERGE-BASE PIN. The capture deployed all companions together. These three
// reduced projects isolate the component from the other deployment errors.
func TestClassFileNameReferenceOnlyCompanionHasNoPosition(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/reference_only_names"
	source, err := os.ReadFile(filepath.Join(fixture, "shadow.cls"))
	if err != nil {
		t.Fatal(err)
	}
	shapes := []struct {
		name    string
		classes map[string]string
	}{
		{"alone", nil},
		{"named by a test", map[string]string{"FnmShadowUseTest": "@IsTest private class FnmShadowUseTest { @IsTest static void probe() { ActivationTarget value = new ActivationTarget(); System.assertEquals('owned', value.marker); } }"}},
		{"beside an unrelated test", map[string]string{"FnmBystanderTest": classFileNameBystander}},
	}
	apis := 0
	for i, row := range testutil.ReadCaptureTSV(t, filepath.Join(fixture, "deploy-org.tsv"))[1:] {
		if row[1] != "companions" || row[2] != "shadow" {
			continue
		}
		api, message := row[0], row[6]
		if row[3] != "Failed" || row[4] != "-" || row[5] != "-" {
			t.Fatalf("unexpected companion row %v", row)
		}
		apis++
		for _, shape := range shapes {
			t.Run(api+"/"+shape.name, func(t *testing.T) {
				classes := map[string]string{"shadow": string(source)}
				for name, source := range shape.classes {
					classes[name] = source
				}
				code, rows := classFileNameCheckRows(t, classFileNameProject(t, api, classes))
				got := rows["force-app/main/default/classes/shadow.cls"]
				if code != 1 || len(rows) != 1 || len(got) != 1 || got[0]["message"] != message {
					t.Fatalf("deploy-org.tsv:%d native rejected only shadow.cls with %q; Glade exit=%d rows=%v", i+2, message, code, rows)
				}
				if hasLine, hasColumn := classFileNameHasPosition(got[0]); hasLine || hasColumn {
					t.Fatalf("deploy-org.tsv:%d native line=%s column=%s; Glade line=%v column=%v", i+2, row[4], row[5], got[0]["line"], got[0]["column"])
				}
			})
		}
	}
	if apis != 19 {
		t.Fatalf("companion rows=%d want 19", apis)
	}
}

// MERGE-BASE PIN. Deployments do not expose Glade's editor range or export
// formats. No captured deployment covers a sidecar below API 49.0.
func TestClassFileNamePositionBoundaries(t *testing.T) {
	const declared = "public class FnmPosDeclared { public String marker = 'owned'; }"
	for _, api := range []string{"48.0", "49.0", "50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := classFileNameProject(t, api, map[string]string{
				"FnmPosFile": declared,
				// A matching file with a body error.
				"FnmPosBody": "public class FnmPosBody { public static Integer value() { Integer count = 'text'; return count; } }",
			})
			_, rows := classFileNameCheckRows(t, root)
			// An ordinary error keeps line and column at every API.
			body := rows["force-app/main/default/classes/FnmPosBody.cls"]
			if len(body) == 0 {
				t.Fatal("no body error")
			}
			for _, d := range body {
				if hasLine, hasColumn := classFileNameHasPosition(d); !hasLine || !hasColumn || d["range"] == nil {
					t.Fatalf("body error lost its position: %v", d)
				}
			}
			mismatch := rows["force-app/main/default/classes/FnmPosFile.cls"]
			if api == "48.0" {
				// Below the captured window the file is not rejected.
				if len(mismatch) != 0 {
					t.Fatalf("48.0 rows=%v", mismatch)
				}
				return
			}
			// The editor range stays on the row (Glade's own contract).
			if len(mismatch) != 1 || mismatch[0]["range"] == nil || mismatch[0]["code"] != "GLADESEMA_FILE_NAME" {
				t.Fatalf("mismatch rows=%v", mismatch)
			}
			// The SARIF and GitHub outputs keep the declaration's position.
			for format, want := range map[string]string{
				"sarif":  `"startLine":1`,
				"github": "line=1",
			} {
				var out, stderr bytes.Buffer
				code := Run(context.Background(), []string{"check", "--project", root, "--no-progress", "--format", format}, &out, &stderr)
				if compact := strings.ReplaceAll(out.String(), " ", ""); code != 1 || !strings.Contains(compact, want) {
					t.Fatalf("check %s exit=%d, want %q in\n%s\n%s", format, code, want, out.String(), stderr.String())
				}
			}
		})
	}
}

// MERGE-BASE PIN. Deployments do not expose Glade's internal diagnostic
// fields. diagnosticsJSON leaves out line and column only for a diagnostic that
// carries a measured native message and a native line of 0, which marks a
// component error Salesforce reports without a position.
func TestDiagnosticsJSONPositionKeys(t *testing.T) {
	at := &diagnostic.Range{Start: diagnostic.Position{Line: 3, Column: 7}, End: diagnostic.Position{Line: 3, Column: 9}}
	zero, three, minus := 0, 3, -1
	for _, tc := range []struct {
		name        string
		d           diagnostic.Diagnostic
		position    bool
		editorRange bool
	}{
		{name: "range only", d: diagnostic.Diagnostic{Range: at}, position: true, editorRange: true},
		{name: "native message, no native line", d: diagnostic.Diagnostic{Range: at, NativeMessage: "m"}, position: true, editorRange: true},
		{name: "native line 3", d: diagnostic.Diagnostic{Range: at, NativeMessage: "m", NativeLine: &three}, position: true, editorRange: true},
		{name: "native line -1", d: diagnostic.Diagnostic{Range: at, NativeMessage: "m", NativeLine: &minus}, position: true, editorRange: true},
		{name: "native line 0 without native message", d: diagnostic.Diagnostic{Range: at, NativeLine: &zero}, position: true, editorRange: true},
		{name: "native line 0 with native message", d: diagnostic.Diagnostic{Range: at, NativeMessage: "m", NativeLine: &zero}, editorRange: true},
		{name: "no range", d: diagnostic.Diagnostic{NativeMessage: "m", NativeLine: &three}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.d.Severity, tc.d.Message = diagnostic.Error, "m"
			row := diagnosticsJSON("", []diagnostic.Diagnostic{tc.d})[0]
			hasLine, hasColumn := classFileNameHasPosition(row)
			_, hasRange := row["range"]
			if hasLine != tc.position || hasColumn != tc.position || hasRange != tc.editorRange {
				t.Fatalf("line=%v column=%v range=%v, want position=%v range=%v: %v", hasLine, hasColumn, hasRange, tc.position, tc.editorRange, row)
			}
		})
	}
}
