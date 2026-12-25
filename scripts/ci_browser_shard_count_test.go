package scripts

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The CI workflow must schedule every browser shard on both paths.
func TestCIBrowserShardCountsAndRoutes(t *testing.T) {
	_, jobs := readCIWorkflow(t)
	matrix, fast := jobs["lwc-vf"], jobs["pr-tests"]
	// The browser tests wait most of the time. The full suite runs them in many
	// processes on few runners, a pull request on workers it has anyway.
	for _, tc := range []struct {
		lane, label, setting string
		count                int
	}{{"lwc-compile", "LWC compile", "CI_LWC_COMPILE_SHARDS", 4}, {"visualforce", "Visualforce", "CI_VISUALFORCE_SHARDS", 2}} {
		if !strings.Contains(matrix, fmt.Sprintf("      %s: \"%d\"\n", tc.setting, tc.count)) || strings.Contains(fast, tc.setting) {
			t.Errorf("%s must be %d in the full suite and unset in the fast lane", tc.setting, tc.count)
		}
		if got := strings.Count(matrix, "          - lane: "+tc.lane+"-"); got != tc.count {
			t.Errorf("%s has %d shards, want %d", tc.lane, got, tc.count)
		}
		for i := 0; i < tc.count; i++ {
			row := fmt.Sprintf("          - lane: %s-%d\n            name: %s (%d)\n            shard: %d\n", tc.lane, i, tc.label, i, i)
			if strings.Count(matrix, row) != 1 {
				t.Errorf("%s shard %d missing or duplicated", tc.lane, i)
			}
		}
	}
	for _, marker := range []string{"lwc-compile:lwc/compile:24:12", "visualforce:visualforce:36:8", "SHARD == 44"} {
		if !strings.Contains(fast, marker) {
			t.Errorf("fast lane missing %q", marker)
		}
	}
}

// A shard outside the chosen layout must not run: its tests would be missing
// from the plan, not from the result.
func TestCIBrowserShardCountLimitsIndices(t *testing.T) {
	for _, tc := range []struct{ route, setting, count, index, want string }{
		{"lwc-compile-shard", "CI_LWC_COMPILE_SHARDS", "4", "4", "shard index must be between 0 and 3"},
		{"lwc-compile-shard", "CI_LWC_COMPILE_SHARDS", "12", "12", "shard index must be between 0 and 11"},
		{"lwc-compile-shard", "CI_LWC_COMPILE_SHARDS", "5", "0", "CI_LWC_COMPILE_SHARDS must be 4 or 12"},
		{"visualforce-shard", "CI_VISUALFORCE_SHARDS", "2", "2", "shard index must be between 0 and 1"},
		{"visualforce-shard", "CI_VISUALFORCE_SHARDS", "3", "0", "CI_VISUALFORCE_SHARDS must be 2 or 8"},
	} {
		t.Run(tc.setting+"="+tc.count+"/"+tc.index, func(t *testing.T) {
			cmd := exec.Command("bash", "ci-go-test.sh", tc.route, tc.index)
			dir := t.TempDir()
			cmd.Env = append(os.Environ(), tc.setting+"="+tc.count, "CI_LWC_COMPILE_ARTIFACT_DIR="+dir, "CI_VISUALFORCE_ARTIFACT_DIR="+dir)
			out, err := cmd.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 2 || !strings.Contains(string(out), tc.want) {
				t.Fatalf("got %v, want exit 2 and %q\n%s", err, tc.want, out)
			}
		})
	}
}
