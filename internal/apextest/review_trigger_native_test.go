package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Native scratch org test contexts expose one fewer limit than Glade's
// default org from API 52 onward, as in the existing helper replay.
func runReviewTriggerNative(t *testing.T, dir, caseName, mode string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "glade")
	if out, err := exec.Command("go", "build", "-o", binary, "../../cmd/glade").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || row[0] != caseName {
			continue
		}
		count++
		t.Run(row[1]+"/"+row[2], func(t *testing.T) {
			ver := strings.TrimSuffix(row[1], ".0")
			root := t.TempDir()
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			for _, file := range []string{"ProbeState.cls", "ProbeTest50.cls", "ProbeTrigger50.trigger"} {
				src, err := os.ReadFile(filepath.Join(dir, file))
				if err != nil {
					t.Fatal(err)
				}
				src = []byte(strings.ReplaceAll(string(src), "ProbeTest50", "ProbeTest"+ver))
				src = []byte(strings.ReplaceAll(string(src), "ProbeTrigger50", "ProbeTrigger"+ver))
				src = []byte(strings.ReplaceAll(string(src), "target == 50", "target == "+ver))
				src = []byte(strings.ReplaceAll(string(src), "target=50", "target="+ver))
				src = []byte(strings.ReplaceAll(string(src), "RESULT|50|", "RESULT|"+ver+"|"))
				file = strings.ReplaceAll(file, "50", ver)
				typ, folder := "ApexClass", "classes"
				if strings.HasSuffix(file, ".trigger") {
					typ, folder = "ApexTrigger", "triggers"
				}
				path := filepath.Join(base, folder, file)
				writeFile(t, path, string(src))
				writeFile(t, path+"-meta.xml", "<"+typ+"><apiVersion>"+row[1]+"</apiVersion><status>Active</status></"+typ+">")
			}
			want := row[3]
			if row[2] == "istest" {
				if mode == "count" {
					v, _ := strconv.Atoi(ver)
					if v >= 52 {
						p := strings.Split(want, "|")
						n, _ := strconv.Atoi(p[len(p)-1])
						p[len(p)-1] = strconv.Itoa(n + 1)
						want = strings.Join(p, "|")
					}
				}
				report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"ProbeTest" + ver}, SelectedMethod: mode})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("report: %+v", report)
				}
				got := report.Suites[0].Cases[0]
				if got.Problem == nil || !strings.Contains(got.Problem.ResultMessage(), want) {
					t.Fatalf("native=%q; got=%+v", want, got.Problem)
				}
				return
			}
			src := fmt.Sprintf(`ProbeState.target=%s; ProbeState.mode='%s'; ProbeState.value=null; String result; try { insert new Account(Name='Probe'); result=ProbeState.value; } catch(Exception e) { result='exception='+e.getTypeName()+'|'+e.getMessage(); } System.debug('ORACLE|%s|%s|'+result);`, ver, mode, ver, mode)
			cmd := exec.Command(binary, "exec", "--project", root, "--json", src)
			cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "home"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("exec: %v: %s", err, out)
			}
			var result struct {
				Data struct {
					Debug []string `json:"debug"`
				} `json:"data"`
			}
			if err := json.Unmarshal(out, &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Data.Debug) != 1 || result.Data.Debug[0] != want {
				t.Fatalf("native=%q; got=%q", want, result.Data.Debug)
			}
		})
	}
	if count != 24 {
		t.Fatalf("expected 24 rows, got %d", count)
	}
}

func TestOrgLimitsTriggerNativeConformance(t *testing.T) {
	runReviewTriggerNative(t, "testdata/conformance/orglimits-versioned-keys", "trigger-count", "count")
}
