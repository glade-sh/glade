package gladecli

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestQueryWithBindsOracleNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/query-with-binds-overload-diagnostic"
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil || len(rows) != 28 {
		t.Fatalf("rows=%d err=%v", len(rows), err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "QwbTwo.cls"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, row := range rows[1:] {
		if len(row) == 4 && strings.HasPrefix(row[0], "neighbor-") {
			continue // Covered by the semantic route conformance test.
		}
		if len(row) != 4 || row[0] != "floor50-qwb-two" || row[2] != "test-deploy" || seen[row[1]] {
			t.Fatalf("bad row: %v", row)
		}
		api := row[1]
		seen[api] = true
		t.Run(api, func(t *testing.T) {
			var expected struct {
				Success bool   `json:"success"`
				Line    int    `json:"line"`
				Column  int    `json:"column"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal([]byte(strings.ReplaceAll(row[3], `\"`, `"`)), &expected); err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			classes := filepath.Join(root, "force-app/main/default/classes")
			if err := os.MkdirAll(classes, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api)), 0644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(classes, "QwbTwo.cls"), src, 0644); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache"}, &stdout, &stderr)
			var report struct {
				Diagnostics []diagnostic.Diagnostic `json:"diagnostics"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatalf("check=%d err=%v stderr=%s stdout=%s", code, err, &stderr, &stdout)
			}
			if (code == 0) != expected.Success {
				t.Fatalf("native=%s exit=%d diagnostics=%+v", row[3], code, report.Diagnostics)
			}
			if expected.Success {
				return
			}
			errors, matched := 0, false
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors++
					matched = d.Message == expected.Message && d.Range != nil && d.Range.Start.Line == expected.Line && d.Range.Start.Column == expected.Column
				}
			}
			if errors != 1 || !matched {
				t.Fatalf("native=%s diagnostics=%+v", row[3], report.Diagnostics)
			}
		})
	}
}
