package compile

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

// The LWC every-version window sweep. Each row of
// testdata/window_sweep/lwc.tsv names one census LWC gate, the version range
// [from, until] its observation applies to and a probe bundle directory. The
// sweep stages the bundle with its .js-meta.xml apiVersion rewritten to
// EVERY version of the campaign window (50..68) and asserts the row's
// expectation, so no intermediate version can fall through. The axis is the
// bundle's declared apiVersion; the project sourceApiVersion stays at 68.0
// (the bundle's own version drives admission, per the compile config
// matrix).
//
// Kinds: `config` rows check buildCompileConfig only (admission; no LWC
// toolchain needed); `compile` rows run the vendored compiler. Expectation
// `ok` means the probe admitted and compiled with no diagnostics; any other
// value is a substring of the probe's error or diagnostics.
//
// Evidence per gate (native rows cited in the per-gate table):
// bundle_compile_boundaries (ih58/ih59 both reject with LWC1078;
// css58/css59, sp59/sp60, gcb61/gcb62, hs61/hs62 all deploy at both sides of
// their boundary — the render-time boundaries are the browser replay's),
// bundle_release_availability (qa51/qa52, flow55/flow56, cond56/cond57 and
// the legacy56/legacy57 if:true controls all deploy at both sides of their
// pre-floor boundaries — release availability with no saved-bundle cutoff),
// bundle_floor_neighbors (every API 50..68 for grouped details, and
// API 50..57 for static and dynamic module imports), and the
// complex-template compile boundary at 65->66. The bundle_floor deploy rows
// cover the admitted 50.0, 53.0 and 54.0 quick-action bundles.

type lwcSweepRow struct {
	gate     string
	from     int
	until    int
	kind     string
	snippet  string
	expected string
}

func loadLWCWindowSweepTable(t *testing.T) (first, last int, rows []lwcSweepRow) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "window_sweep", "lwc.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for lineNumber, line := range strings.Split(strings.TrimSpace(string(body)), "\n") {
		cells := strings.Split(line, "\t")
		where := fmt.Sprintf("lwc.tsv line %d", lineNumber+1)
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
		if len(cells) != 6 {
			t.Fatalf("%s: expected 6 columns, got %d", where, len(cells))
		}
		row := lwcSweepRow{gate: cells[0], kind: cells[3], snippet: cells[4], expected: cells[5]}
		if row.from, err = strconv.Atoi(cells[1]); err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if row.until, err = strconv.Atoi(cells[2]); err != nil {
			t.Fatalf("%s: %v", where, err)
		}
		if row.from < first || row.until < row.from || row.until > last {
			t.Fatalf("%s: range %d..%d outside the window %d..%d", where, row.from, row.until, first, last)
		}
		if row.kind != "config" && row.kind != "compile" {
			t.Fatalf("%s: unknown kind %q", where, row.kind)
		}
		if row.snippet == "" || row.expected == "" {
			t.Fatalf("%s: snippet and expectation are required", where)
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		t.Fatalf("lwc.tsv: no gate rows")
	}
	return first, last, rows
}

// TestLWCGateWindowSweepConfig is the admission half of the sweep: the
// compile-config surface at every version of the window, without the LWC
// toolchain.
func TestLWCGateWindowSweepConfig(t *testing.T) {
	first, last, rows := loadLWCWindowSweepTable(t)
	for version := first; version <= last; version++ {
		t.Run(fmt.Sprintf("V%d", version), func(t *testing.T) {
			for _, row := range rows {
				if row.kind != "config" || version < row.from || version > row.until {
					continue
				}
				t.Run(row.gate, func(t *testing.T) {
					name, p := stageLWCSweepBundle(t, row.snippet, version)
					cfg, err := buildCompileConfig(p, p.Root, filepath.Join(p.Root, "dist"), "c")
					assertLWCSweepExpectation(t, row, version, err == nil && cfg.LWCAPIVersions["force-app/main/default/lwc/"+name] == max(version, 58), err == nil, errText(err, nil))
				})
			}
		})
	}
}

// TestLWCGateWindowSweepCompile is the vendored-compiler half of the sweep:
// every compile-kind row's bundle compiled at every version of the window.
func TestLWCGateWindowSweepCompile(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GLADE_HOME", repo)
	requireLWCCompilerToolchain(t)
	first, last, rows := loadLWCWindowSweepTable(t)
	for version := first; version <= last; version++ {
		t.Run(fmt.Sprintf("V%d", version), func(t *testing.T) {
			probes := map[string][]lwcSweepRow{}
			for _, row := range rows {
				if row.kind != "compile" || version < row.from || version > row.until {
					continue
				}
				probes[row.snippet] = append(probes[row.snippet], row)
			}
			results := map[string]BundleResult{}
			for snippet, probeRows := range probes {
				name, p := stageLWCSweepBundle(t, snippet, version)
				bundles, batchErr := CompileBatch(p, Options{OutDir: filepath.Join(p.Root, "dist"), Namespace: "c", RepoRoot: repo})
				key := "force-app/main/default/lwc/" + name
				if batchErr != nil {
					results[key] = BundleResult{Err: batchErr, Diagnostics: []Diagnostic{}}
					continue
				}
				result, ok := bundles[key]
				if !ok {
					t.Fatalf("bundle %s produced no batch result (probes %v)", key, probeRows)
				}
				results[key] = result
			}
			for snippet, probeRows := range probes {
				name := lwcSweepBundleName(snippet)
				result := results["force-app/main/default/lwc/"+name]
				text := errText(result.Err, result.Diagnostics) + "\n" + strings.Join(result.ReportedDiagnostics, "\n")
				for _, row := range probeRows {
					assertLWCSweepExpectation(t, row, version, result.Err == nil, result.Err == nil && len(result.Diagnostics) == 0, text)

				}
				if snippet == "bundle_compile_boundaries/bundles/gcb61/" && result.Err == nil {
					entry := result.Manifest.Modules["c:"+name]
					js, err := os.ReadFile(entry.File)
					if err != nil {
						t.Fatal(err)
					}
					want := fmt.Sprintf("apiVersion: %d", max(version, 58))
					if !strings.Contains(string(js), want) {
						t.Errorf("API %d.0 component registration must contain %q:\n%s", version, want, js)
					}
				}
			}
		})
	}
}

func lwcSweepBundleName(snippet string) string {
	return strings.TrimSuffix(filepath.Base(strings.TrimSuffix(snippet, "/")), "/")
}

// stageLWCSweepBundle copies a sweep bundle directory into a fresh project
// with the bundle's .js-meta.xml apiVersion rewritten to the sweep version,
// and loads the project the way real callers do.
func stageLWCSweepBundle(t *testing.T, snippet string, version int) (string, project.Project) {
	t.Helper()
	name := lwcSweepBundleName(snippet)
	source := filepath.Join("testdata", snippet)
	root := t.TempDir()
	writeCompileFixtureFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	target := filepath.Join(root, "force-app", "main", "default", "lwc", name)
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, relErr := filepath.Rel(source, path)
		if relErr != nil {
			return relErr
		}
		if strings.HasSuffix(rel, ".js-meta.xml") {
			writeCompileFixtureFile(t, filepath.Join(target, rel), rewriteLWCSweepMetaVersion(string(body), version))
		} else {
			writeCompileFixtureFile(t, filepath.Join(target, rel), string(body))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return name, p
}

func assertLWCSweepExpectation(t *testing.T, row lwcSweepRow, version int, admitted bool, clean bool, text string) {
	t.Helper()
	if row.expected == "ok" {
		if !admitted || !clean {
			t.Errorf("API %d.0 gate %s (%s): expected a clean compile; got %q", version, row.gate, row.snippet, text)
		}
		return
	}
	if !strings.Contains(text, row.expected) {
		t.Errorf("API %d.0 gate %s (%s): expected the diagnostic %q; got %q", version, row.gate, row.snippet, row.expected, text)
	}
}

func errText(err error, diagnostics []Diagnostic) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	for _, diagnostic := range diagnostics {
		text += "\n" + diagnostic.Message
	}
	return text
}

var lwcSweepMetaVersion = regexp.MustCompile(`<apiVersion>[^<]*</apiVersion>`)

func rewriteLWCSweepMetaVersion(body string, version int) string {
	replaced := lwcSweepMetaVersion.ReplaceAllString(body, fmt.Sprintf("<apiVersion>%d.0</apiVersion>", version))
	if replaced == body && !strings.Contains(body, "<apiVersion>") {
		return strings.Replace(body, "</LightningComponentBundle>", fmt.Sprintf("<apiVersion>%d.0</apiVersion></LightningComponentBundle>", version), 1)
	}
	return replaced
}
