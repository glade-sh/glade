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

// replayReviewHelper runs the exact deployed helper and saved test method.
func replayReviewHelper(t *testing.T, dir, api, method, want string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	version := strings.TrimSuffix(api, ".0")
	for _, name := range []string{"RouteHelper" + version, "RouteTest" + version} {
		template := strings.ReplaceAll(name, version, "51")
		src, err := os.ReadFile(filepath.Join(dir, template+".cls"))
		if os.IsNotExist(err) {
			src, err = os.ReadFile(filepath.Join(dir, name+".cls"))
		}
		src = []byte(strings.ReplaceAll(strings.ReplaceAll(string(src), "RouteHelper51", "RouteHelper"+version), "RouteTest51", "RouteTest"+version))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, string(src))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
	}
	report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"RouteTest" + version}, SelectedMethod: method})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("unexpected run: %+v", report)
	}
	got := report.Suites[0].Cases[0]
	if got.Problem == nil || got.Problem.ResultMessage() != want {
		t.Fatalf("native=%q; Glade=%+v problem=%+v", want, got, got.Problem)
	}
}

func TestSetMutationHelperNativeConformance(t *testing.T) {
	dir := "testdata/conformance/set-mutation-iteration"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) == 4 && row[0] == "helper-mutation" && row[2] == "istest" {
			t.Run(row[1], func(t *testing.T) { replayReviewHelper(t, dir, row[1], "mutationhelper", row[3]) })
		}
	}
}

// conformanceCLI lets the Go build cache reuse the linked command across test
// processes. The exec wrapper copies it before go run releases its work dir.
// Every observation still starts a new CLI process with its own project and home.
func conformanceCLI(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "glade")
	build := exec.Command("go", "build", "-o", binary, "../../cmd/glade")
	if _, err := exec.LookPath("cp"); err == nil {
		build = exec.Command("go", "run", "-exec", "cp", "../../cmd/glade", binary)
	}
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build glade: %v: %s", err, out)
	}
	return binary
}

func TestSetMutationAnonymousHelperNativeConformance(t *testing.T) {
	dir := "testdata/conformance/set-mutation-iteration"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "RouteHelper51.cls"))
	if err != nil {
		t.Fatal(err)
	}
	binary := conformanceCLI(t)
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || row[0] != "helper-mutation" || row[2] != "anonymous" {
			continue
		}
		runConformanceSubtestParallel(t, row[1], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			name := "RouteHelper" + strings.TrimSuffix(row[1], ".0")
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, strings.ReplaceAll(string(source), "RouteHelper51", name))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			cmd := exec.Command(binary, "exec", "--project", root, "--json", "System.debug('PROBE|MUTATION=' + "+name+".mutation());")
			cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "glade-home"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("glade exec: %v: %s", err, out)
			}
			var result struct {
				Data struct {
					Debug []string `json:"debug"`
				} `json:"data"`
			}
			if err := json.Unmarshal(out, &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Data.Debug) != 1 || result.Data.Debug[0] != row[3] {
				t.Fatalf("native=%q; Glade=%q", row[3], result.Data.Debug)
			}
		})
	}
}

func TestOrgLimitsHelperNativeConformance(t *testing.T) {
	dir := "testdata/conformance/orglimits-versioned-keys"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || !strings.HasPrefix(row[0], "helper-") || row[2] != "istest" {
			continue
		}
		method := "counthelper"
		if strings.Contains(row[0], "listhelper") {
			method = "listhelper"
		}
		want := row[3]
		v, _ := strconv.Atoi(strings.TrimSuffix(row[1], ".0"))
		if v >= 52 {
			parts := strings.Split(want, "|")
			n, err := strconv.Atoi(parts[1])
			if err != nil {
				t.Fatal(err)
			}
			want = parts[0] + "|" + strconv.Itoa(n+1)
		}
		t.Run(method+"/"+row[1], func(t *testing.T) { replayReviewHelper(t, dir, row[1], method, want) })
	}
}

func TestInvalidIDHelperNativeConformance(t *testing.T) {
	dir := "testdata/conformance/invalid-id-literal"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || !strings.HasPrefix(row[0], "review-") || row[2] != "istest" {
			continue
		}
		method := strings.TrimPrefix(row[0], "review-")
		t.Run(method+"/"+row[1], func(t *testing.T) { replayReviewHelper(t, dir, row[1], method, row[3]) })
	}
}

func TestOrgLimitsAnonymousHelperNativeConformance(t *testing.T) {
	dir := "testdata/conformance/orglimits-versioned-keys"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "RouteHelper51.cls"))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "glade")
	build := exec.Command("go", "build", "-o", binary, "../../cmd/glade")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build glade: %v: %s", err, out)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || row[2] != "anonymous" || (row[0] != "helper-count" && row[0] != "helper-list") {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSuffix(row[1], ".0"))
		if err != nil {
			t.Fatal(err)
		}
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			name := "RouteHelper" + strconv.Itoa(v)
			path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
			writeFile(t, path, strings.ReplaceAll(string(source), "RouteHelper51", name))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			key, method := "COUNT", "cnt"
			if row[0] == "helper-list" {
				key, method = "LIST", "lst"
			}
			apex := fmt.Sprintf("System.debug('%s|' + %s.%s());", key, name, method)
			cmd := exec.Command(binary, "exec", "--project", root, "--json", apex)
			cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "glade-home"))
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("glade exec: %v: %s", err, out)
			}
			var result struct {
				Data struct {
					Debug []string `json:"debug"`
				} `json:"data"`
			}
			if err = json.Unmarshal(out, &result); err != nil {
				t.Fatal(err)
			}
			if len(result.Data.Debug) != 1 || result.Data.Debug[0] != row[3] {
				t.Fatalf("native=%q; Glade=%q", row[3], result.Data.Debug)
			}
		})
	}
}
