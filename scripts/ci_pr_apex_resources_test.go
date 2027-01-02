package scripts

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// Run the actual route loop with a stand-in for the validated shard runner.
// Pool packages that follow the route must keep their usual Go test settings.
func TestCIPRParallelShardRoutes(t *testing.T) {
	jobs := readPRLaneJobs(t)
	var run string
	for _, step := range jobs["pr-tests"].Steps {
		if step.Name == "Build and run selected packages" {
			run = step.Run
		}
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, script := range []string{"ci-go-test.sh", "ci-pr-packages.sh"} {
		if err := os.WriteFile(filepath.Join(dir, "scripts", script), []byte("#!/bin/bash\necho \"$1 ${CI_TEST_PROCESSES:-serial}\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		shard           int
		pkg, route, job string
	}{
		{12, "vm", "vm", "vm"}, {16, "gladecli", "gladecli", "gladecli"}, {20, "sema", "sema", "sema"},
		{24, "lwc/compile", "lwc-compile", "lwc-vf"}, {36, "visualforce", "visualforce", "lwc-vf"},
	} {
		selected := `["github.com/glade-sh/glade/internal/` + tc.pkg + `"]`
		for name, data := range map[string]string{"selected.json": selected, "pool.json": `["example/small"]`} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("bash", "-e", "-c", run)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "SHARD="+strconv.Itoa(tc.shard), "CI_TEST_PROCESSES=", "RUNNER_TEMP="+dir, "GITHUB_RUN_ATTEMPT=1", "BROWSER_EVIDENCE=false")
		want := tc.route + "-shard " + jobs[tc.job].Env["CI_TEST_PROCESSES"] + "\n"
		if tc.shard < 24 {
			want += "ci-artifacts/pr-authority/pool serial\n"
		}
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
			t.Errorf("%s: %v, got %q, want %q", tc.route, err, out, want)
		}
	}
	// Worker 44 uses the same number and size of processes as the full
	// server job, but must still include the browser and host tests.
	selected := `["github.com/glade-sh/glade/internal/server","github.com/glade-sh/glade/internal/playground","example/small"]`
	if err := os.WriteFile(filepath.Join(dir, "selected.json"), []byte(selected), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "ci-pr-packages.sh"), []byte(`echo "$CI_TEST_PROCESSES $CI_TESTS_PER_PROCESS $*"`), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-e", "-c", run)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "SHARD=44", "RUNNER_TEMP="+dir, "GITHUB_RUN_ATTEMPT=1", "BROWSER_EVIDENCE=false")
	env := jobs["server-and-playground"].Env
	want := env["CI_TEST_PROCESSES"] + " " + env["CI_TESTS_PER_PROCESS"] + " ci-artifacts/pr-authority/service ./internal/server ./internal/playground\n"
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
		t.Errorf("service: %v, got %q, want %q", err, out, want)
	}
}

// The fast lane splits the Apex package into fewer shards than the full suite,
// so each of its Apex shards needs at least the full job's CPU, memory and time.
// Worker 44 runs the whole server and playground packages. Only its timeout
// differs from the other non-Apex workers.
func TestCIPRLaneApexShardsGetFullSuiteResources(t *testing.T) {
	jobs := readPRLaneJobs(t)
	pr, full := jobs["pr-tests"], jobs["apextest"]
	const buildStep = "Build and run selected packages"
	spec := regexp.MustCompile(`\bapex:apextest:(\d+):(\d+)\b`)
	var route []string
	for _, step := range pr.Steps {
		if step.Name == buildStep {
			route = spec.FindStringSubmatch(step.Run)
		}
	}
	if route == nil {
		t.Fatal("apex route spec missing from the pr-tests build step")
	}
	number := func(value string) int {
		t.Helper()
		n, err := strconv.Atoi(strings.TrimSuffix(value, "GiB"))
		if err != nil {
			t.Fatalf("workflow value %q is not a number", value)
		}
		return n
	}
	base, end := number(route[1]), number(route[1])+number(route[2])
	if base != 0 {
		t.Fatalf("apex shards start at %d; the workflow conditions assume 0", base)
	}
	apexOnly := "matrix.shard < " + strconv.Itoa(end)

	timeout := regexp.MustCompile(`^\$\{\{ ` + apexOnly + ` && (\d+) \|\| matrix\.shard == 44 && (\d+) \|\| (\d+) \}\}$`).FindStringSubmatch(pr.TimeoutMinutes)
	if timeout == nil {
		t.Fatalf("pr-tests timeout-minutes = %q, want separate limits for %s, worker 44 and the rest", pr.TimeoutMinutes, apexOnly)
	}
	if got, want := number(timeout[1]), max(120, number(full.TimeoutMinutes)); got < want {
		t.Errorf("apex shard timeout = %d, want at least %d", got, want)
	}
	if got := number(timeout[2]); got != 60 {
		t.Errorf("server and playground timeout = %d, want 60", got)
	}
	if got := number(timeout[3]); got != 45 {
		t.Errorf("other shard timeout = %d, want 45", got)
	}

	// The environment the packages run in: the job env, then whatever earlier
	// steps write to GITHUB_ENV for this shard.
	environment := func(shard int) map[string]string {
		t.Helper()
		env := maps.Clone(pr.Env)
		for _, step := range pr.Steps {
			if step.Name == buildStep {
				break
			}
			if !strings.Contains(step.Run, "GOMAXPROCS") && !strings.Contains(step.Run, "GOMEMLIMIT") {
				continue
			}
			if step.If != "${{ "+apexOnly+" }}" {
				t.Fatalf("step %q sets Go limits with if = %q, want %s", step.Name, step.If, apexOnly)
			}
			if shard >= end {
				continue
			}
			output := filepath.Join(t.TempDir(), "env")
			cmd := exec.Command("bash", "-e", "-c", step.Run)
			cmd.Env = append(os.Environ(), "GITHUB_ENV="+output)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("step %q: %v\n%s", step.Name, err, out)
			}
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				key, value, _ := strings.Cut(line, "=")
				env[key] = value
			}
		}
		return env
	}
	for _, shard := range []int{base, end - 1} {
		env := environment(shard)
		for _, key := range []string{"GOMAXPROCS", "GOMEMLIMIT"} {
			if env[key] == "" || number(env[key]) < number(full.Env[key]) {
				t.Errorf("apex shard %d %s = %q, want at least %q", shard, key, env[key], full.Env[key])
			}
		}
		// The limits are those of one of several short test processes.
		for _, key := range []string{"CI_TEST_PROCESSES", "CI_TESTS_PER_PROCESS", "GOGC"} {
			if env[key] == "" || env[key] != full.Env[key] {
				t.Errorf("apex shard %d %s = %q, want %q as in the full job", shard, key, env[key], full.Env[key])
			}
		}
	}
	for _, shard := range []int{end, 44} {
		env := environment(shard)
		if env["GOMAXPROCS"] != "2" || env["GOMEMLIMIT"] != "" || env["CI_TEST_PROCESSES"] != "" {
			t.Errorf("shard %d GOMAXPROCS = %q GOMEMLIMIT = %q, want 2 and unset", shard, env["GOMAXPROCS"], env["GOMEMLIMIT"])
		}
	}
}
