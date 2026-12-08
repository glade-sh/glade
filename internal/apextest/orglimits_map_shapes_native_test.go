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

func TestOrgLimitsMapShapesNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/orglimits-versioned-keys"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "map-shapes.apex"))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "glade")
	cmd := exec.Command("go", "build", "-o", binary, "../../cmd/glade")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		row := strings.SplitN(line, "\t", 4)
		if row[0] != "map-shapes" {
			continue
		}
		if len(row) != 4 {
			t.Fatalf("bad row %q", line)
		}
		count++
		t.Run(row[2]+"/"+row[1], func(t *testing.T) {
			var obs []any
			if err := json.Unmarshal([]byte(row[3]), &obs); err != nil || len(obs) != 6 {
				t.Fatalf("bad observation %q: %v", row[3], err)
			}
			major, err := strconv.Atoi(strings.TrimSuffix(row[1], ".0"))
			if err != nil {
				t.Fatal(err)
			}
			// This scratch org omitted DailyFunctionsApiCallLimit in saved tests.
			// The prior matched follow-up shows it is org-specific, not version-specific.
			if row[2] == "istest" && major >= 52 && obs[3] == false {
				for i := 0; i < 3; i++ {
					obs[i] = obs[i].(float64) + 1
				}
				obs[3] = true
			}
			wantJSON, err := json.Marshal(obs)
			if err != nil {
				t.Fatal(err)
			}
			want := "Assertion Failed: OBS|" + string(wantJSON)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			switch row[2] {
			case "istest":
				path := filepath.Join(root, "force-app/main/default/classes/LimitShapeProbe.cls")
				writeFile(t, path, "@IsTest private class LimitShapeProbe { @IsTest static void probe() { "+string(body)+" } }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
				report := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"LimitShapeProbe"}})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
					t.Fatalf("unexpected report: %+v", report)
				}
				got := report.Suites[0].Cases[0]
				if got.Problem == nil || got.Problem.Type != "System.AssertException" || got.Problem.ResultMessage() != want {
					t.Fatalf("native=%q, Glade=%+v", want, got.Problem)
				}
			case "anonymous":
				if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "exec", "--project", root, "--json", string(body))
				cmd.Env = append(os.Environ(), "GLADE_HOME="+filepath.Join(root, "glade-home"))
				out, err := cmd.CombinedOutput()
				if err == nil || !strings.Contains(string(out), want) {
					t.Fatalf("native=%q, Glade err=%v output=%s", want, err, out)
				}
			default:
				t.Fatalf("unknown route %q", row[2])
			}
		})
	}
	if count != 38 {
		t.Fatalf("expected 38 native rows, got %d", count)
	}
}
