package gladecli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/cpurisk"
	"github.com/glade-sh/glade/internal/vm"
)

func TestWriteCPURiskTextGoesToStderrOnly(t *testing.T) {
	c := cpurisk.NewCollector()
	c.Record("A", "b", vm.WorkCounts{DMLRows: 10}, nil)
	var errOut bytes.Buffer
	if err := writeCPURisk(c.Report(), true, "", &errOut, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errOut.String(), "CPU risk (advisory)") || !strings.Contains(errOut.String(), "A.b") {
		t.Fatalf("report = %q", errOut.String())
	}
	errOut.Reset()
	if err := writeCPURisk(c.Report(), false, "", &errOut, nil); err != nil || errOut.Len() != 0 {
		t.Fatalf("no flag wrote %q, err %v", errOut.String(), err)
	}
}

func TestWriteCPURiskJSONFile(t *testing.T) {
	c := cpurisk.NewCollector()
	c.Record("A", "b", vm.WorkCounts{DMLRows: 10}, nil)
	path := filepath.Join(t.TempDir(), "nested", "risk.json")
	var errOut bytes.Buffer
	if err := writeCPURisk(c.Report(), false, path, &errOut, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `"syncLimitMs": 10000`) || errOut.Len() != 0 {
		t.Fatalf("json = %q err %v stderr %q", data, err, errOut.String())
	}
}

func TestCPURiskRejectsNonOneShotModes(t *testing.T) {
	for _, mode := range []string{"--connect", "--daemon", "--watch", "--watch-once", "--last-failed"} {
		var out, errOut bytes.Buffer
		_, err := runTest(context.Background(), []string{"--project", t.TempDir(), "--cpu-risk", mode}, &out, &errOut)
		if err == nil || !strings.Contains(err.Error(), "--cpu-risk cannot be combined with "+mode) {
			t.Errorf("%s: err = %v", mode, err)
		}
	}
}

func TestRiskWorkSinkNilWithoutCollector(t *testing.T) {
	if riskWorkSink(nil) != nil {
		t.Fatal("sink must be nil when the report is not requested")
	}
}

func TestCPURiskArtifactDestinations(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	path := filepath.Join(root, "reports", "risk.json")
	if err := os.WriteFile(path, []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--cpu-risk-json", path, "--junit", path},
		{"--read-only", "--cpu-risk-json", path},
	} {
		var out, errOut bytes.Buffer
		_, err := runTest(context.Background(), append([]string{"--project", root}, args...), &out, &errOut)
		if err == nil || !strings.Contains(err.Error(), "--cpu-risk-json") {
			t.Errorf("args %v: error = %v", args, err)
		}
		data, e := os.ReadFile(path)
		if e != nil || string(data) != "sentinel" {
			t.Fatalf("output overwritten: %q, %v", data, e)
		}
	}
}

func TestCPURiskReadOnlyExternalReport(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	path := filepath.Join(t.TempDir(), "risk.json")
	var out, errOut bytes.Buffer
	Run(context.Background(), []string{"test", "--project", root, "--read-only", "--no-progress", "--cpu-risk-json", path, "--parallelism", "1", "--no-parallel-methods"}, &out, &errOut)
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `"syncLimitMs"`) {
		t.Fatalf("report = %q, err %v; stderr %q", data, err, errOut.String())
	}
}

func TestCPURiskArtifactCollisionThroughSymlinkParent(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "project")
	external := filepath.Join(root, "external")
	for _, dir := range []string{filepath.Join(project, "subdir"), external} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(external, "link")
	if err := os.Symlink(filepath.Join(project, "subdir"), link); err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(project, "report.json")
	if err := os.WriteFile(report, []byte("sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	// Do not use filepath.Join here: it would erase the parent component.
	riskPath := link + string(filepath.Separator) + ".." + string(filepath.Separator) + "report.json"
	var out, errOut bytes.Buffer
	_, err := runTest(context.Background(), []string{"--project", project, "--cpu-risk-json", riskPath, "--junit", report}, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "same path") {
		t.Fatalf("collision error = %v", err)
	}
	data, err := os.ReadFile(report)
	if err != nil || string(data) != "sentinel" {
		t.Fatalf("report overwritten: %q, %v", data, err)
	}
}

func TestCPURiskReadOnlyRejectsProjectCaseAlias(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "Project")
	source := writeReadOnlyProbeProject(t, root)
	alias := filepath.Join(parent, "project")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		t.Skip("fixture filesystem is case-sensitive")
	} else if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(alias, "force-app/main/default/classes/ReadOnlyProbeTest.cls")
	assertCPURiskReadOnlyRejectsAlias(t, root, source, path)
}

func TestCPURiskReadOnlyRejectsExternalHardLink(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "project")
	source := writeReadOnlyProbeProject(t, root)
	path := filepath.Join(parent, "risk.json")
	if err := os.Link(source, path); err != nil {
		t.Fatal(err)
	}
	assertCPURiskReadOnlyRejectsAlias(t, root, source, path)
}

func assertCPURiskReadOnlyRejectsAlias(t *testing.T, root, source, path string) {
	t.Helper()
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	exit := Run(context.Background(), []string{"test", "--project", root, "--read-only", "--no-progress", "--cpu-risk-json", path, "--parallelism", "1", "--no-parallel-methods"}, &out, &errOut)
	if exit == 0 || !strings.Contains(errOut.String(), "--cpu-risk-json output") || !strings.Contains(errOut.String(), "--read-only") {
		t.Errorf("exit=%d stderr=%q stdout=%q; want read-only destination rejection", exit, errOut.String(), out.String())
	}
	if after, err := os.ReadFile(source); err != nil || !bytes.Equal(after, before) {
		t.Errorf("project file changed to %q, read error %v", after, err)
	}
}

func TestCPURiskNewArtifactCaseCollision(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	// Probe the fixture volume independently of the two absent destinations.
	if err := os.WriteFile(filepath.Join(root, "CaseProbe"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	_, probeErr := os.Stat(filepath.Join(root, "caseprobe"))
	if probeErr != nil && !os.IsNotExist(probeErr) {
		t.Fatal(probeErr)
	}
	risk := filepath.Join(root, "Risk.json")
	junit := filepath.Join(root, "risk.json")
	var out, errOut bytes.Buffer
	exit := Run(context.Background(), []string{"test", "--project", root, "--no-progress", "--cpu-risk-json", risk, "--junit", junit, "--parallelism", "1", "--no-parallel-methods"}, &out, &errOut)
	if probeErr == nil {
		if exit == 0 || !strings.Contains(errOut.String(), "--cpu-risk-json and --junit must use different paths") {
			t.Errorf("exit=%d stderr=%q stdout=%q; want case collision rejection", exit, errOut.String(), out.String())
		}
		assertArtifactContains(t, risk, `"syncLimitMs"`)
		return
	}
	for path, marker := range map[string]string{risk: `"syncLimitMs"`, junit: "<testsuites"} {
		if data, err := os.ReadFile(path); err != nil || !bytes.Contains(data, []byte(marker)) {
			t.Errorf("distinct output %s: %q, %v; stderr=%q", filepath.Base(path), data, err, errOut.String())
		}
	}
}

func TestCPURiskRejectsAutomaticFailedHistoryDestination(t *testing.T) {
	for _, historyExists := range []bool{false, true} {
		name := "missing history"
		if historyExists {
			name = "existing history"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeReadOnlyProbeProject(t, root)
			path := filepath.Join(root, ".glade/test/last-failed.json")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !historyExists {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			}
			var out, errOut bytes.Buffer
			exit := Run(context.Background(), []string{"test", "--project", root, "--no-progress", "--cpu-risk-json", path, "--parallelism", "1", "--no-parallel-methods"}, &out, &errOut)
			if exit == 0 || !strings.Contains(errOut.String(), "--cpu-risk-json and automatic failed-test history must use different paths") {
				t.Errorf("exit=%d stderr=%q stdout=%q; want history collision rejection", exit, errOut.String(), out.String())
			}
			after, err := os.ReadFile(path)
			if historyExists {
				if err != nil || !bytes.Equal(after, before) {
					t.Errorf("history changed to %q, read error %v", after, err)
				}
			} else if !os.IsNotExist(err) {
				t.Errorf("history was created: %q, %v", after, err)
			}
		})
	}
}

func TestCPURiskNewArtifactUnicodeCollision(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	// Check the filesystem independently while leaving both destinations absent.
	writeTestFile(t, filepath.Join(root, "caf\u00e9.probe"), "probe")
	_, probeErr := os.Stat(filepath.Join(root, "cafe\u0301.probe"))
	if probeErr != nil && !os.IsNotExist(probeErr) {
		t.Fatal(probeErr)
	}

	risk := filepath.Join(root, "caf\u00e9.json")
	junit := filepath.Join(root, "cafe\u0301.json")
	var out, errOut bytes.Buffer
	exit := Run(context.Background(), []string{"test", "--project", root, "--no-progress", "--cpu-risk-json", risk, "--junit", junit, "--parallelism", "1", "--no-parallel-methods"}, &out, &errOut)
	if probeErr == nil {
		if exit == 0 || !strings.Contains(errOut.String(), "--cpu-risk-json and --junit must use different paths") {
			t.Errorf("exit=%d stderr=%q stdout=%q; want Unicode collision rejection", exit, errOut.String(), out.String())
		}
		assertArtifactContains(t, risk, `"syncLimitMs"`)
		return
	}
	for path, marker := range map[string]string{risk: `"syncLimitMs"`, junit: "<testsuites"} {
		if data, err := os.ReadFile(path); err != nil || !bytes.Contains(data, []byte(marker)) {
			t.Errorf("distinct output %s: %q, %v; stderr=%q", filepath.Base(path), data, err, errOut.String())
		}
	}
}

func TestCPURiskArtifactFileDirectoryCollision(t *testing.T) {
	for _, tt := range []struct {
		name, ancestor, risk, other string
	}{
		{"failed history parent", ".glade/test/last-failed.json", ".glade/test/last-failed.json/risk.json", ""},
		{"JUnit parent", "shared", "shared/risk.json", "shared"},
		{"CPU risk parent", "shared", "shared", "shared/run.xml"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeReadOnlyProbeProject(t, root)
			history := filepath.Join(root, ".glade/test/last-failed.json")
			if err := os.Remove(history); err != nil {
				t.Fatal(err)
			}
			args := []string{"test", "--project", root, "--no-progress", "--cpu-risk-json", filepath.Join(root, tt.risk), "--parallelism", "1", "--no-parallel-methods"}
			otherName := "automatic failed-test history"
			if tt.other != "" {
				args = append(args, "--junit", filepath.Join(root, tt.other))
				otherName = "--junit"
			}
			var out, errOut bytes.Buffer
			if exit := Run(context.Background(), args, &out, &errOut); exit == 0 || !strings.Contains(errOut.String(), "--cpu-risk-json and "+otherName+" must use different paths") {
				t.Errorf("exit=%d stderr=%q stdout=%q; want file/directory collision rejection", exit, errOut.String(), out.String())
			}
			for _, path := range []string{tt.ancestor, ".glade/test/last-failed.json"} {
				if info, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
					t.Errorf("path %s was created: %v, %v", path, info, err)
				}
			}
		})
	}
}

// The report directory names are similar to file names accepted by main.
func TestCPURiskAllowsDistinctArtifactPaths(t *testing.T) {
	root := t.TempDir()
	writeReadOnlyProbeProject(t, root)
	history := filepath.Join(root, ".glade/test/last-failed.json")
	risk := filepath.Join(history+"-reports", "risk.json")
	junit := history + "-reports.xml"
	var out, errOut bytes.Buffer
	args := []string{"test", "--project", root, "--no-progress", "--cpu-risk-json", risk, "--junit", junit, "--parallelism", "1", "--no-parallel-methods"}
	Run(context.Background(), args, &out, &errOut)
	for path, marker := range map[string]string{risk: `"syncLimitMs"`, junit: "<testsuites", history: "ReadOnlyProbeTest.fails"} {
		if data, err := os.ReadFile(path); err != nil || !bytes.Contains(data, []byte(marker)) {
			t.Errorf("distinct output %s: %q, %v; stderr=%q", filepath.Base(path), data, err, errOut.String())
		}
	}
}

func TestReadOnlyAcceptsExternalHardLinkedReports(t *testing.T) {
	for _, tt := range []struct{ flag, marker string }{
		{"--junit", "<testsuites"},
		{"--cpu-risk-json", `"syncLimitMs"`},
	} {
		t.Run(tt.flag, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "project")
			writeReadOnlyProbeProject(t, root)
			before := snapshotReadOnlyProject(t, root)
			path, alias := filepath.Join(parent, "report"), filepath.Join(parent, "alias")
			writeTestFile(t, path, "original")
			if err := os.Link(path, alias); err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			args := []string{"test", "--project", root, "--read-only", "--no-progress", "--parallelism", "1", "--no-parallel-methods", "--filter", "ReadOnlyProbeTest.passes", tt.flag, path}
			if exit := Run(context.Background(), args, &out, &errOut); exit != 0 {
				t.Errorf("exit=%d stderr=%q stdout=%q", exit, errOut.String(), out.String())
			}
			for _, name := range []string{path, alias} {
				if data, err := os.ReadFile(name); err != nil || !bytes.Contains(data, []byte(tt.marker)) {
					t.Errorf("external output %s: %q, %v", filepath.Base(name), data, err)
				}
			}
			if after := snapshotReadOnlyProject(t, root); !reflect.DeepEqual(after, before) {
				t.Error("read-only run modified the project")
			}
		})
	}
}
