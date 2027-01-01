package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Exercise the actual workflow shell, including its failure handling, without
// starting any of the product test suites.
func TestCIRaceWorkerCoverage(t *testing.T) {
	for _, workflow := range []string{"race-pr.yml", "race.yml"} {
		var config struct {
			Jobs map[string]struct {
				Env      map[string]string `yaml:"env"`
				Strategy struct {
					Matrix yaml.Node `yaml:"matrix"`
				} `yaml:"strategy"`
				Steps []prLaneStep `yaml:"steps"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal([]byte(readWorkflowFile(t, workflow)), &config); err != nil {
			t.Fatal(err)
		}
		for name, job := range config.Jobs {
			var want []string
			var matrix struct {
				Group []string `yaml:"group"`
			}
			if job.Strategy.Matrix.Kind == yaml.MappingNode {
				if err := job.Strategy.Matrix.Decode(&matrix); err != nil {
					t.Fatal(err)
				}
			}
			groups := matrix.Group
			switch name {
			case "race":
				groups = []string{"pr"}
				want = []string{"one", "two"}
			case "concurrent-packages":
				want = []string{"storage", "sema", "gladehome", "playground", "testdaemon"}
			case "concurrent-tests":
				want = []string{"apextest", "vm", "gladecli", "server", "lwc/compile", "visualforce", "repoguard"}
			default:
				continue
			}
			if name != "race" && (len(groups) < 2 || job.Env["GROUP"] != "${{ matrix.group }}") {
				t.Errorf("%s must distribute the packages by matrix group", name)
			}
			dir := t.TempDir()
			stub := `#!/bin/bash
[[ "$1 $2" == "test -race" ]] || exit 2
if [[ "$3" == -list ]]; then
  [[ "$5" != empty || -z "$FAIL_LIST" ]] || exit 1
  [[ "$5" == empty ]] || echo TestConcurrent
  exit 0
fi
if [[ "$GROUP" == pr && "$3" != -p=1 ]]; then
  echo "packages sharing the toolchain directory must run serially" >&2
  exit 2
fi
for arg in "$@"; do
  case "$arg" in ./internal/*|one|two|empty) echo "${arg#./internal/}" >> "$LOG" ;; esac
done
[[ "$*" != *one* || -z "$FAIL_ONE" ]]
`
			if err := os.WriteFile(filepath.Join(dir, "go"), []byte(stub), 0700); err != nil {
				t.Fatal(err)
			}
			for _, step := range job.Steps {
				if !strings.Contains(step.Run, "go test -race") {
					continue
				}
				for _, group := range groups {
					run := func(extra string) error {
						cmd := exec.Command("bash", "-e", "-c", step.Run)
						cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "LOG="+filepath.Join(dir, "log"), "GROUP="+group, "TEST_MINUTES=9", `PACKAGES=["empty","one","two"]`, extra)
						out, err := cmd.CombinedOutput()
						if err != nil {
							t.Logf("%s %s: %s", name, group, out)
						}
						return err
					}
					if err := run("FAIL_ONE="); err != nil {
						t.Error(err)
					}
					if name == "race" {
						if run("FAIL_ONE=1") == nil {
							t.Error("race worker hid a failing test")
						}
						if run("FAIL_LIST=1") == nil {
							t.Error("race worker hid a discovery failure")
						}
						want = append(want, "one", "two", "one", "two")
					}
				}
			}
			log, err := os.ReadFile(filepath.Join(dir, "log"))
			got := strings.Fields(string(log))
			slices.Sort(got)
			slices.Sort(want)
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("%s: got %v, want %v (%v)", name, got, want, err)
			}
		}
	}
}
