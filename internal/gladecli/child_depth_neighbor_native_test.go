package gladecli

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecChildDepthNeighborNativeConformance(t *testing.T) {
	const dir = "../apextest/testdata/conformance/soql_child_depth_levels/neighbor-g2-36"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	table := csv.NewReader(file)
	table.Comma = '\t'
	rows, err := table.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read native observations: %v", err)
	}
	for _, row := range rows[1:] {
		if row[1] != "60.0" || row[2] != "anonymous" {
			continue
		}
		t.Run(row[0], func(t *testing.T) {
			parts := strings.Split(row[0], "_")
			source, err := os.ReadFile(filepath.Join(dir, parts[3]+"-"+parts[4]+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"60.0","packageDirectories":[{"path":".","default":true}]}`)
			err = runExec(context.Background(), []string{"--project", root, string(source)}, io.Discard)
			if err == nil {
				t.Fatal("compile error expected")
			}
			got := strings.ReplaceAll(err.Error(), "\n", " \\n ")
			want := strings.TrimPrefix(row[5], "compile error: ")
			if got != want {
				t.Fatalf("diagnostic = %q, want %q", got, want)
			}
		})
	}
}
