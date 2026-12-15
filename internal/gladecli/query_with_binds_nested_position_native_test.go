package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestQueryWithBindsNestedPositionNativeConformance(t *testing.T) {
	const dir = "../sema/testdata/conformance/query-with-binds-overload-diagnostic/nested-call-position"
	for _, row := range readNeighborCompilerRows(t, dir, 19) {
		t.Run(row.api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.api))
			class := "NeighborNested" + strings.TrimSuffix(row.api, ".0") + "Test"
			template := "NeighborNested60Test"
			if row.api == "68.0" {
				template = class
			}
			src, err := os.ReadFile(filepath.Join(dir, template+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			source := strings.Replace(string(src), template, class, 1)
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes", class+".cls"), source)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache"}, &stdout, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatalf("check exit=%d stderr=%q stdout=%q: %v", code, &stderr, &stdout, err)
			}
			var errors []diagnostic.Diagnostic
			for _, item := range report.Diagnostics {
				if item.Severity == diagnostic.Error {
					errors = append(errors, item)
				}
			}
			if code == 0 || len(errors) != 1 || errors[0].Message != row.message || errors[0].Range == nil ||
				errors[0].Range.Start.Line != row.line || errors[0].Range.Start.Column != row.column {
				t.Fatalf("check exit=%d errors=%+v, want %s at %d:%d; output=%s", code, errors, row.message, row.line, row.column, &stdout)
			}
		})
	}
}
