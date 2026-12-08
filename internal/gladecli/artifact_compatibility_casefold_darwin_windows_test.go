//go:build darwin || windows

package gladecli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPURiskLateJUnitUnicodeCaseFoldPreservesFirstReport(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	writeReadOnlyProbeProject(t, root)
	risk := filepath.Join(dir, "report.json")
	junit := filepath.Join(dir, "junit.xml")
	probe := filepath.Join(dir, "Straße.probe")
	writeTestFile(t, probe, "probe")
	if _, err := os.Stat(filepath.Join(dir, "STRASSE.probe")); os.IsNotExist(err) {
		t.Fatal("expected a Unicode-folding filesystem")
	} else if err != nil {
		t.Fatal(err)
	}
	risk, junit = filepath.Join(dir, "Straße.json"), filepath.Join(dir, "STRASSE.json")
	exit, diagnostic := runArtifactProbe(t, root, "--cpu-risk-json", risk, "--junit", junit)
	if exit == 0 || !strings.Contains(diagnostic, "--cpu-risk-json and --junit must use different paths") {
		t.Fatal(diagnostic)
	}
	assertArtifactContains(t, risk, `"syncLimitMs"`)
}
