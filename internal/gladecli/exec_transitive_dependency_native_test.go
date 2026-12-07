package gladecli

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecTransitiveDependencyNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/compile_diagnostics/neighbor_r3g3/transitive"
	capture, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()
	reader := csv.NewReader(capture)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 8 || strings.Join(rows[0], ",") != "id,api,route,compiled,success,outcome,class_api,trigger_api,residue" {
		t.Fatalf("invalid transitive dependency matrix: %d rows, %v", len(rows), err)
	}

	source, err := os.ReadFile(filepath.Join(fixture, "transitive.anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows[1:] {
		api := row[1]
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			for _, name := range []string{"NeighborG3Mid", "NeighborG3Root", "NeighborG3Top"} {
				body, err := os.ReadFile(filepath.Join(fixture, name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
				writeTestFile(t, path, string(body))
				writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>62.0</apiVersion></ApexClass>")
			}
			err := runExec(context.Background(), []string{"--project", root, "--dry-run", string(source)}, io.Discard)
			if err == nil {
				t.Fatalf("expected native compile error %q", row[5])
			}
			got := "compile " + strings.Join(strings.Fields(err.Error()), " ")
			if got != row[5] {
				t.Fatalf("Glade %q; native %q", got, row[5])
			}
		})
	}
}
