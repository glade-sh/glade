package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// The every-version window sweep. Each row of a sweep table names one census
// gate, the version range [from, until] of the expected local behavior and a
// representative snippet. The sweep runs the snippet at EVERY version of the
// campaign window, picks the row whose range contains the version and asserts
// that row's expectation, so no intermediate version can fall through. A
// Changes in expectations may mark an evidence-backed gate or the edge of
// the observed rows, with other versions preserving main. Evidence comes from
// native rows cited in the per-gate table: apex_release_gates (rows at 62.0
// through 68.0), api67_access_defaults (50.0 through 68.0),
// soql_child_depth_levels (60.0-62.0), pagination_cursor_versions
// (61.0-67.0) and api68_native/queryoptions (67.0/68.0), or from the
// compile-conformance rows for the declaration gates. OrgLimits counts are
// captured at each API 50–68 in orglimits-versioned-keys/org.tsv:2–20.
// The sibling private override rejects at both 60.0 and 61.0. Selected rows
// also check main behavior for versions and routes without native evidence.
type windowSweepRow struct {
	gate     string
	from     int
	until    int
	kind     string
	snippet  string
	helper   string
	expected string
}

func loadWindowSweepTable(t *testing.T, area string) (first, last int, rows []windowSweepRow) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "window_sweep", area+".tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for lineNumber, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		cells := strings.Split(line, "\t")
		where := fmt.Sprintf("%s.tsv line %d", area, lineNumber+1)
		if lineNumber == 0 {
			if cells[0] != "window" || len(cells) != 3 {
				t.Fatalf("%s: expected the window row", where)
			}
			var err error
			if first, err = strconv.Atoi(cells[1]); err != nil {
				t.Fatalf("%s: %v", where, err)
			}
			if last, err = strconv.Atoi(cells[2]); err != nil {
				t.Fatalf("%s: %v", where, err)
			}
			if first < 50 || last > 68 {
				t.Fatalf("%s: window %d..%d outside the supported API window", where, first, last)
			}
			continue
		}
		if len(cells) != 7 {
			t.Fatalf("%s: expected 7 columns, got %d", where, len(cells))
		}
		row := windowSweepRow{gate: cells[0], kind: cells[3], snippet: cells[4], helper: cells[5], expected: cells[6]}
		if row.from, err = strconv.Atoi(cells[1]); err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if row.until, err = strconv.Atoi(cells[2]); err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if row.from < first || row.until < row.from || row.until > last {
			t.Fatalf("%s: range %d..%d outside the window %d..%d", where, row.from, row.until, first, last)
		}
		if row.kind != "run" && row.kind != "compile" {
			t.Fatalf("%s: unknown kind %q", where, row.kind)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		t.Fatalf("%s: no gate rows", area)
	}
	return first, last, rows
}

// TestApexGateWindowSweep runs one representative probe per Apex-area gate at
// every version of the campaign window from
// testdata/window_sweep/apex.tsv. Run-kind probes at one version share one
// project (the per-class apiVersion carries the version, as
// api67_access_defaults replays it); compile-kind rows check the declaration
// diagnostics per version.
// The private-superclass row keeps the base rejection across the sweep;
// private_superclass_neighbors/org.tsv also captures rejection at 52, 59,
// 62 and 67, alongside the existing 60 and 61 rows.
func TestApexGateWindowSweep(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	first, last, rows := loadWindowSweepTable(t, "apex")
	runWindowSweep(t, first, last, rows)
}

// TestSoqlGateWindowSweep is the SOQL-area twin: one representative query per
// gate at every version of the window from
// testdata/window_sweep/soql.tsv.
func TestSoqlGateWindowSweep(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	first, last, rows := loadWindowSweepTable(t, "soql")
	runWindowSweep(t, first, last, rows)
}

func windowSweepCopyShared(t *testing.T, root string) {
	t.Helper()
	shared := filepath.Join("testdata", "window_sweep", "shared")
	if err := filepath.WalkDir(shared, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(shared, path)
		if err != nil {
			return err
		}
		writeFile(t, filepath.Join(root, "force-app", "main", "default", rel), string(body))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func runWindowSweep(t *testing.T, first, last int, rows []windowSweepRow) {
	t.Helper()
	for version := first; version <= last; version++ {
		t.Run(fmt.Sprintf("V%d", version), func(t *testing.T) {
			classes := map[string]string{}
			helpers := map[string]string{}
			gates := map[string]string{}
			for index, row := range rows {
				if row.kind != "run" || version < row.from || version > row.until {
					continue
				}
				snippet, err := os.ReadFile(filepath.Join("testdata", "window_sweep", row.snippet))
				if err != nil {
					t.Fatal(err)
				}
				class := fmt.Sprintf("Swp%dV%d", index, version)
				helperName := ""
				if row.helper != "" {
					helperName = fmt.Sprintf("SwpH%dV%d", index, version)
					helperPath := filepath.Join("testdata", "window_sweep", row.helper)
					if info, err := os.Stat(helperPath); err == nil && info.IsDir() {
						// A helper directory holds full Apex class sources whose
						// file names and class headers carry the __SWEEP_HELPER__
						// token; every occurrence is replaced with the per-row,
						// per-version name, so one row can stage a class matrix
						// (a caller with an explicit sharing declaration plus the
						// undeclared class it calls).
						entries, err := os.ReadDir(helperPath)
						if err != nil {
							t.Fatal(err)
						}
						for _, entry := range entries {
							if !strings.HasSuffix(entry.Name(), ".cls") {
								continue
							}
							body, err := os.ReadFile(filepath.Join(helperPath, entry.Name()))
							if err != nil {
								t.Fatal(err)
							}
							name := strings.ReplaceAll(strings.TrimSuffix(entry.Name(), ".cls"), "__SWEEP_HELPER__", helperName)
							helpers[name] = strings.ReplaceAll(string(body), "__SWEEP_HELPER__", helperName)
						}
					} else {
						helperBody, err := os.ReadFile(helperPath)
						if err != nil {
							t.Fatal(err)
						}
						helpers[helperName] = fmt.Sprintf("public class %s {\n%s\n}\n", helperName, indentWindowSweepSnippet(string(helperBody)))
					}
				}
				classes[class] = strings.ReplaceAll(fmt.Sprintf("@IsTest\nprivate class %s {\n"+
					"  public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} }\n"+
					"  @IsTest static void probe() {\n"+
					"    String observed = 'UNSET';\n"+
					"    try {\n%s\n"+
					"    } catch (Exception e) {\n"+
					"      observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage());\n"+
					"    }\n"+
					"    System.assertEquals(%s, observed, %s);\n"+
					"  }\n"+
					"}\n", class, indentWindowSweepSnippet(string(snippet)), conformanceApexString(row.expected), conformanceApexString(row.gate)), "__SWEEP_HELPER__", helperName)
				gates[strings.ToLower(class)] = row.gate
			}
			windowSweepRunStaged(t, version, classes, helpers, gates)
			for _, row := range rows {
				if row.kind == "compile" && version >= row.from && version <= row.until {
					runWindowSweepCompileRow(t, row, version)
				}
			}
		})
	}
}

func windowSweepRunStaged(t *testing.T, version int, classes, helpers, gates map[string]string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%d.0"}`, version))
	windowSweepCopyShared(t, root)
	// The currency-literal capture used an org with an active USD currency.
	for _, gate := range gates {
		if gate == "G-61-62-02" {
			writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: [MultiCurrency]\n")
			break
		}
	}
	selected := make([]string, 0, len(classes))
	for class, source := range classes {
		rel := filepath.Join("force-app", "main", "default", "classes", class+".cls")
		writeFile(t, filepath.Join(root, rel), source)
		writeFile(t, filepath.Join(root, rel+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", version))
		selected = append(selected, class)
	}
	for class, source := range helpers {
		rel := filepath.Join("force-app", "main", "default", "classes", class+".cls")
		writeFile(t, filepath.Join(root, rel), source)
		writeFile(t, filepath.Join(root, rel+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", version))
	}
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatalf("API %d.0 index errors: %v", version, index.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
	for _, suite := range run.Suites {
		gate := gates[strings.ToLower(suite.Name)]
		for _, testCase := range suite.Cases {
			if testCase.Problem != nil {
				t.Errorf("API %d.0 gate %s (%s): %s", version, gate, suite.Name, testCase.Problem.Message)
			}
		}
	}
	if !run.Summary().OK() || run.Summary().Total != len(selected) {
		t.Fatalf("API %d.0 sweep suites: %+v (staged %d)", version, run.Summary(), len(selected))
	}
}

func runWindowSweepCompileRow(t *testing.T, row windowSweepRow, version int) {
	t.Helper()
	dir := filepath.Join("testdata", "window_sweep", row.snippet)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%d.0"}`, version))
	windowSweepCopyShared(t, root)
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".cls") {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		rel := filepath.Join("force-app", "main", "default", "classes", entry.Name())
		writeFile(t, filepath.Join(root, rel), string(body))
		writeFile(t, filepath.Join(root, rel+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", version))
	}
	index := loadTestIndex(t, root)
	analysis := sema.Analyze(index)
	want := row.expected
	if want == "ok" {
		for _, d := range append(append([]diagnostic.Diagnostic(nil), index.Diagnostics...), analysis.Diagnostics...) {
			if d.Severity == diagnostic.Error {
				t.Fatalf("%s at API %d.0 expected a clean compile: %s", row.gate, version, d.Message)
			}
		}
		return
	}
	for _, d := range append(append([]diagnostic.Diagnostic(nil), index.Diagnostics...), analysis.Diagnostics...) {
		if d.Severity == diagnostic.Error && strings.Contains(d.Message, want) {
			return
		}
	}
	messages := make([]string, 0, 2)
	for _, d := range append(append([]diagnostic.Diagnostic(nil), index.Diagnostics...), analysis.Diagnostics...) {
		if d.Severity == diagnostic.Error {
			messages = append(messages, d.Message)
		}
	}
	t.Fatalf("%s at API %d.0 expected the diagnostic %q; got %q", row.gate, version, want, messages)
}

func indentWindowSweepSnippet(body string) string {
	lines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "      " + line
		}
	}
	return strings.Join(lines, "\n")
}

// TestOverrideVisibilityWindowSweep checks the captured override separately so
// an unrelated runtime failure cannot hide its compile results. The 50-68
// native rows show no boundary for this shape: override_visibility_window/
// org.tsv:2-20; the protected-base 64/65 rows are in
// apex_access_modifier_boundary/org.tsv:2-3.
func TestOverrideVisibilityWindowSweep(t *testing.T) {
	first, last, rows := loadWindowSweepTable(t, "apex")
	for _, row := range rows {
		if row.gate != "G-64-65-01-no-boundary" || row.kind != "compile" {
			continue
		}
		for version := first; version <= last; version++ {
			if version >= row.from && version <= row.until {
				t.Run(fmt.Sprintf("V%d", version), func(t *testing.T) {
					runWindowSweepCompileRow(t, row, version)
				})
			}
		}
		return
	}
	t.Fatal("missing override visibility sweep row")
}
