package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSOQLProjectionErrorsMatchNativePrecedence(t *testing.T) {
	cases := []struct {
		fixture, probe, api, route, code string
	}{
		{"soql_child_depth_levels/neighbor-g2-36", "36-branch", "60.0", "anonymous", "GLADESEMA_QUERY_CONTRACT"},
		{"soql_child_depth_levels/neighbor-g2-36", "36-competing", "60.0", "anonymous", "GLADESEMA_QUERY_FIELD"},
		{"api50_51_gates/neighbor-g2-32", "32-multiline", "50.0", "saved", "GLADESEMA_QUERY_CONTRACT"},
		{"api50_51_gates/neighbor-g2-32", "32-nested", "50.0", "saved", "GLADESEMA_QUERY_CONTRACT"},
		{"api50_51_gates/neighbor-g2-32", "32-repeated", "50.0", "saved", "GLADESEMA_QUERY_CONTRACT"},
		{"api50_51_gates/neighbor-g2-32", "32-competing", "50.0", "saved", "GLADESEMA_QUERY_CONTRACT"},
	}
	for _, tc := range cases {
		t.Run(tc.probe, func(t *testing.T) {
			dir := filepath.Join("..", "apextest", "testdata", "conformance", tc.fixture)
			data, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			reader := csv.NewReader(strings.NewReader(string(data)))
			reader.Comma = '\t'
			rows, err := reader.ReadAll()
			if err != nil {
				t.Fatal(err)
			}
			var want string
			for _, row := range rows[1:] {
				if strings.Contains(row[0], "_"+strings.ReplaceAll(tc.probe, "-", "_")+"_") && row[1] == tc.api && row[2] == tc.route {
					if want != "" || row[3] != "false" || !strings.HasPrefix(row[5], "compile error: ") {
						t.Fatalf("unexpected native row for %s API %s", tc.probe, tc.api)
					}
					want = strings.TrimPrefix(row[5], "compile error: ")
				}
			}
			if want == "" {
				t.Fatal("missing native compile error")
			}
			body, err := os.ReadFile(filepath.Join(dir, tc.probe+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			var result Result
			if tc.route == "saved" {
				source := "public class Probe {\n    public static void verify() {\n        " +
					strings.ReplaceAll(strings.TrimSuffix(string(body), "\n"), "\n", "\n        ") +
					"\n    }\n}\n"
				result = analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, tc.api)
			} else {
				result = AnalyzeAnonymous(typesys.Index{}, string(body), tc.api)
			}
			if len(result.Diagnostics) != 1 {
				t.Fatalf("want one native compile error %q, got %v", want, result.Diagnostics)
			}
			d := result.Diagnostics[0]
			if d.Severity != diagnostic.Error || d.Code != tc.code || d.Range == nil {
				t.Fatalf("unexpected diagnostic %+v, want %s at %q", d, tc.code, want)
			}
			// The fixture stores native diagnostic newlines escaped in its TSV field.
			message := strings.ReplaceAll(d.NativeMessage, "\n", " \\n ")
			got := fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, strings.TrimPrefix(message, " "))
			if got != want {
				t.Fatalf("native diagnostic %q, got %q", want, got)
			}
		})
	}
}
