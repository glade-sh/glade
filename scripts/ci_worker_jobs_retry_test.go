package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// One broken off read of the job list must not fail Required CI, a lasting
// failure must.
func TestCIWorkerJobsRepeatABrokenRead(t *testing.T) {
	run := func(t *testing.T, failures, broken string) (string, string, error) {
		t.Helper()
		dir := t.TempDir()
		calls := filepath.Join(dir, "calls")
		gh := `#!/usr/bin/env bash
echo call >>"$FIXTURE_CALLS"
if (( $(wc -l <"$FIXTURE_CALLS") <= FIXTURE_FAILURES )); then
  printf '%s' "$FIXTURE_BROKEN"
  [[ -n "$FIXTURE_BROKEN" ]] || { echo "stream error: stream ID 1; CANCEL" >&2; exit 1; }
  exit 0
fi
printf '[{"jobs":[{"name":"vm (0)"}]}]'
`
		if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(gh), 0o700); err != nil {
			t.Fatal(err)
		}
		output := filepath.Join(dir, "jobs.json")
		cmd := exec.Command("python3", "-B", "-c", `import json, sys
sys.path.insert(0, ".")
import ci_worker_jobs
ci_worker_jobs.RETRY_WAITS = (0, 0, 0)
json.dump(list(ci_worker_jobs.fetch_job_pages()), open(sys.argv[1], "w"))`, output)
		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "FIXTURE_CALLS="+calls,
			"FIXTURE_FAILURES="+failures, "FIXTURE_BROKEN="+broken,
			"GITHUB_REPOSITORY=example/fixture", "GITHUB_RUN_ID=7", "GITHUB_RUN_ATTEMPT=1")
		out, err := cmd.CombinedOutput()
		data, _ := os.ReadFile(output)
		count, _ := os.ReadFile(calls)
		if err == nil && string(data) != `[{"jobs": [{"name": "vm (0)"}], "attempt": 1}]` {
			t.Fatalf("job pages = %s", data)
		}
		return string(out), strings.TrimSpace(string(count)), err
	}
	for name, broken := range map[string]string{"error": "", "cut off": `[{"jobs":[{"na`} {
		t.Run(name, func(t *testing.T) {
			if out, calls, err := run(t, "2", broken); err != nil || strings.Count(calls, "call") != 3 {
				t.Fatalf("two broken reads: %v after %d calls\n%s", err, strings.Count(calls, "call"), out)
			}
			if out, calls, err := run(t, "99", broken); err == nil || strings.Count(calls, "call") != 4 {
				t.Fatalf("a lasting failure: %v after %d calls\n%s", err, strings.Count(calls, "call"), out)
			}
		})
	}
}
