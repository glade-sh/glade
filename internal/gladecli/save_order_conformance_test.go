package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestSaveOrderFixtureDoesNotEnterImplicitProject(t *testing.T) {
	p, err := project.Load(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range p.FlowFiles {
		if strings.Contains(filepath.ToSlash(file), "/testdata/save_order/") {
			t.Fatalf("save-order fixture discovered as implicit project Flow: %s", file)
		}
	}
}

// Each native row records the observation returned by an intentional exception
// or assertion. Compare its full payload, including the route and saved state.
func TestSaveOrderNativeConformance(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	t.Setenv("GLADE_ROOT", "")
	replaySaveOrder(t, "depth", "depth", "org.tsv", "depth.apex", "DepthTest", "boundary", "DepthResultException")
	replaySaveOrder(t, "combined", "combined", "org.tsv", "anonymous.apex", "SaveOrderTest", "combined", "ProbeResultException")
	replaySaveOrder(t, "rollup", "rollup", "org.tsv", "anonymous.apex", "RollupTest", "combined", "RollupResultException")
	replaySaveOrder(t, "rollup", "control", "siblings.tsv", "siblings.apex", "RollupControlTest", "combined", "RollupResultException")
	replaySaveOrder(t, "rollup_events", "single", "single.tsv", "single.apex", "RollupSideSingle", "probe", "RollupResultException")
	replaySaveOrder(t, "rollup_events", "mixed", "mixed.tsv", "mixed.apex", "RollupSideMixed", "probe", "RollupResultException")
	replaySaveOrder(t, "retry_validation", "single", "single.tsv", "single.apex", "RetrySingle", "probe", "RollupResultException")
	replaySaveOrder(t, "retry_validation", "partial", "partial.tsv", "partial.apex", "RetryPartial", "probe", "RollupResultException")
	replaySaveOrder(t, "retry_validation", "atomic", "atomic.tsv", "atomic.apex", "RetryAtomic", "probe", "RollupResultException")
}

func replaySaveOrder(t *testing.T, fixture, rowID, table, script, classPrefix, method, exception string) {
	t.Helper()
	dir := filepath.Join("testdata", "save_order", fixture)
	raw, err := os.ReadFile(filepath.Join(dir, table))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	header := "id\tapi\troute\tcompiled\ttransport\tobservation"
	if fixture == "depth" {
		header += " (newlines escaped)"
	}
	apis := []string{"62.0", "67.0"}
	fullSweep := table == "org.tsv" && (fixture == "combined" || fixture == "rollup")
	if fullSweep {
		apis = nil
		for version := 50; version <= 68; version++ {
			apis = append(apis, fmt.Sprintf("%d.0", version))
		}
	}
	if lines[0] != header {
		t.Fatalf("%s: unexpected capture header", fixture)
	}
	routes := []string{"anonymous", "istest"}
	expected := make(map[[2]string]int, len(apis)*len(routes))
	for _, api := range apis {
		captures := 1
		// The repeated sweeps cover the versions outside the original 62, 67 and 68 captures.
		if fullSweep && api != "62.0" && api != "67.0" && api != "68.0" {
			captures++
		}
		for _, route := range routes {
			expected[[2]string{api, route}] = captures
		}
	}
	rows := make([][]string, 0, len(lines)-1)
	for _, line := range lines[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 6 {
			t.Fatalf("unexpected capture row %q", row)
		}
		rows = append(rows, row)
	}
	nativeRows := requireNativeCaptureRows(t, rows, expected, func(row []string) [2]string {
		return [2]string{row[1], row[2]}
	})
	source, err := os.ReadFile(filepath.Join(dir, script))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range apis {
		root := t.TempDir()
		projectFiles := filepath.Join(root, "force-app")
		if err := os.CopyFS(projectFiles, os.DirFS(filepath.Join(dir, "force-app"))); err != nil {
			t.Fatal(err)
		}
		// Keep Flow inputs inactive during implicit discovery of this package.
		// Restore their deployed filenames only in the isolated replay project.
		if err := filepath.WalkDir(projectFiles, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && strings.HasSuffix(path, ".fixture") {
				return os.Rename(path, strings.TrimSuffix(path, ".fixture"))
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if api != "62.0" && api != "67.0" {
			// Native named probes reuse the identical test body at each source API.
			classDir := filepath.Join(projectFiles, "main", "default", "classes")
			original := classPrefix + "62"
			name := classPrefix + strings.TrimSuffix(api, ".0")
			for _, suffix := range []string{".cls", ".cls-meta.xml"} {
				body, err := os.ReadFile(filepath.Join(classDir, original+suffix))
				if err != nil {
					t.Fatal(err)
				}
				source := strings.ReplaceAll(string(body), original, name)
				if suffix == ".cls-meta.xml" {
					source = strings.Replace(source, ">62.0<", ">"+api+"<", 1)
				}
				writeTestFile(t, filepath.Join(classDir, name+suffix), source)
			}
		}
		project := fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api)
		writeTestFile(t, filepath.Join(root, "sfdx-project.json"), project)
		if fixture == "rollup" || fixture == "rollup_events" || fixture == "retry_validation" {
			// The scratch org assigned this deployed permission set before running Apex.
			writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [Probe_Access]\n")
		}
		class := classPrefix + strings.TrimSuffix(api, ".0")
		for _, route := range routes {
			for _, row := range nativeRows[[2]string{api, route}] {
				t.Run(fixture+"/"+rowID+"/"+api+"/"+route, func(t *testing.T) {
					if len(row) != 6 || row[0] != rowID || row[1] != api || row[2] != route || row[3] != "true" {
						t.Fatalf("unexpected capture row %q", row)
					}
					var stdout, stderr bytes.Buffer
					if route == "anonymous" {
						checkAnonymousSave(t, root, source, exception, row[5])
						return
					}
					args := []string{"test", "--project", root, "--no-serve", "--class", class, "--method", method, "--json"}
					code := Run(context.Background(), args, &stdout, &stderr)
					run, err := decodeTestRunJSON(stdout.Bytes())
					if err != nil || code != 100 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one assertion, exit %d: %v %s %s", code, err, stderr.String(), stdout.String())
					}
					c := run.Suites[0].Cases[0]
					want := "Assertion Failed: Expected: EXPECTED, Actual: " + row[5]
					if c.ClassName != class || c.MethodName != method || c.Problem == nil || c.Problem.Type != "System.AssertException" || saveOrderObservation(t, exception, c.Problem.Message) != saveOrderObservation(t, exception, want) {
						t.Fatalf("Glade %s.%s: %+v\nnative: %s", c.ClassName, c.MethodName, c.Problem, want)
					}
				})
			}
		}
		if rowID == "rollup" && (api == "62.0" || api == "67.0") {
			controlAPI := 0
			if api == "67.0" {
				controlAPI = 1
			}
			controls, err := os.ReadFile(filepath.Join(dir, "controls.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			rows := strings.Split(strings.TrimSpace(string(controls)), "\n")
			if len(rows) != 5 || rows[0] != "case\tapi\tanonymous_observation" {
				t.Fatal("expected both single-parent controls at both APIs")
			}
			for n, name := range []string{"single-ok", "single-reject"} {
				t.Run(fixture+"/"+api+"/"+name, func(t *testing.T) {
					row := strings.Split(rows[1+2*n+controlAPI], "\t")
					if len(row) != 3 || row[0] != name || row[1] != api {
						t.Fatalf("unexpected control row %q", row)
					}
					source, err := os.ReadFile(filepath.Join(dir, name+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					checkAnonymousSave(t, root, source, exception, row[2])
				})
			}
		}
	}
}

func checkAnonymousSave(t *testing.T, root string, source []byte, exception, observation string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := []string{"exec", "--project", root, "--json", string(source)}
	code := Run(context.Background(), args, &stdout, &stderr)
	want := "glade: " + exception + ": " + observation
	if got := strings.TrimSpace(stderr.String()); code == 0 || saveOrderObservation(t, exception, got) != saveOrderObservation(t, exception, want) {
		t.Fatalf("exit %d\nGlade: %s\nnative: %s", code, got, want)
	}
}

// Compare the trigger-depth error code, entry count, full trace and stored
// row count. The native nested diagnostic is preserved in the captured row.
func saveOrderObservation(t *testing.T, exception, value string) string {
	t.Helper()
	if exception != "DepthResultException" {
		return value
	}
	const code = "|17:false:CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY:"
	before, messageAndState, ok := strings.Cut(value, code)
	if !ok {
		t.Fatalf("missing depth error in %q", value)
	}
	message, state, ok := strings.Cut(messageAndState, ":entries=")
	if !ok || message == "" {
		t.Fatalf("missing depth diagnostic or entry count in %q", value)
	}
	return before + code + ":entries=" + state
}
