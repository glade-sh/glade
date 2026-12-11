package apextest

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func readNativeRows(t *testing.T, root string, want int) [][]string {
	t.Helper()
	return readNativeRowsForAPIs(t, root, want, []string{"62.0", "67.0"})
}

func readNativeRowsForAPIs(t *testing.T, root string, want int, apis []string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join(root, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != want+1 {
		t.Fatalf("native rows=%d, error=%v; want header and %d observations", len(rows), err, want)
	}
	for _, row := range rows[1:] {
		if len(row) != 3 || !slices.Contains(apis, row[0]) {
			t.Fatalf("invalid native row: %v", row)
		}
	}
	return rows[1:]
}

func nativeAnonymousObservation(t *testing.T, root, marker, apiVersion, expression string) string {
	t.Helper()
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	program, err := vm.CompileAnonymousWithOptions("System.debug('"+marker+"'+"+expression+");", vm.CompileOptions{APIVersion: apiVersion})
	if err != nil {
		t.Fatal(err)
	}
	org := orgFromIndex(index)
	// A replayed capture assignment (test.permissionSets) also held on the
	// native anonymous route, which ran as the same administrator.
	if names := configuredTestPermissionSets(t, root); len(names) > 0 {
		assignCapturedPermissionSets(t, &org, names...)
	}
	runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
	result, err := runner.execute(program)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range result.Debug {
		if strings.HasPrefix(line, marker) {
			return strings.TrimPrefix(line, marker)
		}
	}
	return ""
}

// Copy the retained API 62 class to each newly captured source API.
func addNativeCaptureClassVersions(t *testing.T, root, prefix string, apis []string, suffixes ...string) {
	t.Helper()
	dir := filepath.Join(root, "force-app", "main", "default", "classes")
	template := prefix + "62"
	for _, suffix := range suffixes {
		source := filepath.Join(dir, template+suffix+".cls")
		body, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		meta, err := os.ReadFile(source + "-meta.xml")
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range apis {
			if api == "62.0" || api == "67.0" {
				continue
			}
			versioned := prefix + strings.TrimSuffix(api, ".0")
			target := filepath.Join(dir, versioned+suffix+".cls")
			writeFile(t, target, strings.ReplaceAll(string(body), template, versioned))
			writeFile(t, target+"-meta.xml", strings.ReplaceAll(string(meta), "<apiVersion>62.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>"))
		}
	}
}

// Native rows: testdata/conformance/native_nospace_generic_decl/org.tsv.
func TestNativeNoSpaceGenericDeclarationConformance(t *testing.T) {
	root := t.TempDir()
	copyDiskRuntimeScopeProject(t, filepath.Join("testdata", "conformance", "native_nospace_generic_decl"), root)
	addNativeCaptureClassVersions(t, root, "NativeNoSpace", extendedNativeCaptureAPIs, "")
	seen := map[string]bool{}
	for _, row := range readNativeRowsForAPIs(t, root, len(extendedNativeCaptureAPIs), extendedNativeCaptureAPIs) {
		if row[1] != "anonymous" || seen[row[0]] {
			t.Fatalf("invalid native cell %s/%s", row[0], row[1])
		}
		seen[row[0]] = true
		t.Run(row[0], func(t *testing.T) {
			className := "NativeNoSpace" + strings.TrimSuffix(row[0], ".0")
			got := nativeAnonymousObservation(t, root, "NATIVE_NOSPACE|", row[0], "JSON.serialize("+className+".current())")
			var want, have any
			if err := json.Unmarshal([]byte(row[2]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(got), &have); err != nil {
				t.Fatalf("missing complete observation: %q (%v)", got, err)
			}
			if !reflect.DeepEqual(want, have) {
				t.Fatalf("native=%s\nlocal=%s", row[2], got)
			}
		})
	}
}

// Native rows: testdata/conformance/native_formula_permission_regex/org.tsv.
// The anonymous route runs as the administrator without the custom
// permission; the isTest routes run each user through the Proof class.
func TestNativeFormulaPermissionRegexConformance(t *testing.T) {
	root := t.TempDir()
	copyDiskRuntimeScopeProject(t, filepath.Join("testdata", "conformance", "native_formula_permission_regex"), root)
	// ORG-RUN.txt: the running administrator was assigned Probe_Row_Access for
	// field access on the captured APIs.
	writeCapturedAssignments(t, root, "Probe_Row_Access")
	addNativeCaptureClassVersions(t, root, "NativeFormulaProbe", extendedNativeCaptureAPIs, "", "Proof")
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	routes := []string{"anonymous", "isTest:administrator", "isTest:rowOnly", "isTest:bypass"}
	seen := map[string]bool{}
	for _, row := range readNativeRowsForAPIs(t, root, len(routes)*len(extendedNativeCaptureAPIs), extendedNativeCaptureAPIs) {
		cell := row[0] + "/" + row[1]
		if !slices.Contains(routes, row[1]) || seen[cell] {
			t.Fatalf("invalid native cell %s", cell)
		}
		seen[cell] = true
		t.Run(cell, func(t *testing.T) {
			version := strings.TrimSuffix(row[0], ".0")
			got := ""
			route, user, _ := strings.Cut(row[1], ":")
			if route == "isTest" {
				InvalidateRuntimeCaches()
				run := Run(index, Options{SelectedClasses: []string{"NativeFormulaProbe" + version + "Proof"}, SelectedMethod: user, Parallelism: 1})
				if run.Summary().Total != 1 {
					t.Fatalf("selected observation count: %+v", run.Summary())
				}
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							_, got, _ = strings.Cut(c.Problem.Message, "NATIVE_FORMULA|")
						}
					}
				}
			} else {
				got = nativeAnonymousObservation(t, root, "NATIVE_FORMULA|", row[0], "String.join(NativeFormulaProbe"+version+".current(), ';')")
			}
			wantLines, gotLines := strings.Split(row[2], ";"), strings.Split(strings.TrimSpace(got), ";")
			for i := range wantLines {
				if i >= len(gotLines) || wantLines[i] != gotLines[i] {
					have := "<missing>"
					if i < len(gotLines) {
						have = gotLines[i]
					}
					t.Errorf("native %q\n local %q", wantLines[i], have)
				}
			}
			if len(gotLines) != len(wantLines) {
				t.Errorf("observation count native=%d local=%d", len(wantLines), len(gotLines))
			}
		})
	}
}
