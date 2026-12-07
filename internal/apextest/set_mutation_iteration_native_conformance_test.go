package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetMutationIterationNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/set-mutation-iteration"
	data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "GateSetIterator.cls"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 68 || lines[0] != "id\tapi\troute\tobservation" {
		t.Fatalf("unexpected matrix: %d lines", len(lines))
	}
	for i, line := range lines[1:] {
		if strings.HasPrefix(line, "helper-mutation\t") || strings.HasPrefix(line, "trigger-mutation\t") {
			continue
		}
		row := strings.SplitN(line, "\t", 4)
		if len(row) != 4 || row[0] != "gate-set-iterator" || row[1] != fmt.Sprintf("%d.0", 50+i) || row[2] != "istest" {
			t.Fatalf("invalid row: %q", line)
		}
		var want []struct {
			Type    string `json:"exception_type"`
			Message string `json:"message"`
			Method  string `json:"method"`
			Status  string `json:"status"`
		}
		if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &want); err != nil || len(want) != 1 {
			t.Fatalf("invalid observation: %q %v", row[3], err)
		}
		t.Run(row[1], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row[1]))
			path := filepath.Join(root, "force-app/main/default/classes/GateSetIterator.cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+row[1]+"</apiVersion></ApexClass>")
			run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected run: %+v", run)
			}
			c := run.Suites[0].Cases[0]
			if c.Problem == nil || string(c.Status) != want[0].Status || c.MethodName != want[0].Method || c.Problem.Type != want[0].Type || c.Problem.ResultMessage() != want[0].Message {
				t.Fatalf("got %+v problem=%+v; want %+v", c, c.Problem, want[0])
			}
		})
	}
}
