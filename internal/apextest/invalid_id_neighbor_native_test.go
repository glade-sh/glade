package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidIDNeighborNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/invalid-id-literal"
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
		if len(row) != 4 || row[0] != "neighbor-hash" {
			continue
		}
		count++
		t.Run(row[1]+"/"+row[2], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			if row[2] == "anonymous" {
				source, err := os.ReadFile(filepath.Join(dir, "neighbor.apex"))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "exec", "--project", root, "--json", string(source))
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
				if len(result.Data.Debug) != 1 || result.Data.Debug[0] != row[3] {
					t.Fatalf("native=%q; got=%q", row[3], result.Data.Debug)
				}
				return
			}
			src, err := os.ReadFile(filepath.Join(dir, "ProbeId50.cls"))
			if err != nil {
				t.Fatal(err)
			}
			ver := strings.TrimSuffix(row[1], ".0")
			src = []byte(strings.ReplaceAll(string(src), "ProbeId50", "ProbeId"+ver))
			src = []byte(strings.ReplaceAll(string(src), "ID|50|", "ID|"+ver+"|"))
			path := filepath.Join(root, "force-app/main/default/classes/ProbeId"+ver+".cls")
			writeFile(t, path, string(src))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected run: %+v", report)
			}
			got := report.Suites[0].Cases[0]
			if got.Problem == nil || !strings.Contains(got.Problem.ResultMessage(), row[3]) {
				t.Fatalf("native=%q; got=%+v", row[3], got.Problem)
			}
		})
	}
	if count != 8 {
		t.Fatalf("expected 8 native rows, got %d", count)
	}
}
