package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type neighborCompilerRow struct {
	id, api, message string
	line, column     int
}

func readNeighborCompilerRows(t *testing.T, dir string, count int) []neighborCompilerRow {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = 9
	rows, err := r.ReadAll()
	if err != nil || len(rows) != count+1 {
		t.Fatalf("native rows=%d, want %d: %v", len(rows)-1, count, err)
	}
	result := make([]neighborCompilerRow, 0, count)
	for _, row := range rows[1:] {
		lineColumnMessage := strings.SplitN(row[5], ";", 3)
		if len(lineColumnMessage) != 3 || row[3] != "false" || row[4] != "false" {
			t.Fatalf("invalid native compiler row %q", row)
		}
		line, lineErr := strconv.Atoi(strings.TrimPrefix(lineColumnMessage[0], "line="))
		column, columnErr := strconv.Atoi(strings.TrimPrefix(lineColumnMessage[1], "column="))
		if lineErr != nil || columnErr != nil {
			t.Fatalf("invalid native position %q", lineColumnMessage[:2])
		}
		result = append(result, neighborCompilerRow{id: row[0], api: row[1], message: lineColumnMessage[2], line: line, column: column})
	}
	return result
}

func runNeighborAnonymous(t *testing.T, api, dir, fixture, class string) (int, string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
		`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	if class != "" {
		content, err := os.ReadFile(filepath.Join(dir, class))
		if err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", class), string(content))
	}
	src, err := os.ReadFile(filepath.Join(dir, fixture))
	if err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"exec", "--project", root, string(src)}, &stdout, &stderr)
	return code, stderr.String()
}

func assertNeighborAnonymousDiagnostic(t *testing.T, row neighborCompilerRow, code int, stderr string) {
	t.Helper()
	want := fmt.Sprintf("line %d, column %d: %s", row.line, row.column, row.message)
	if code == 0 || !strings.Contains(stderr, want) {
		t.Fatalf("exec exit=%d stderr=%q, want rejection %q", code, stderr, want)
	}
}
