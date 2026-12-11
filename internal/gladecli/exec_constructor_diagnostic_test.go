package gladecli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestExecAnonymousBooleanConstructorNativeDiagnostic(t *testing.T) {
	data, err := os.ReadFile("../apextest/testdata/conformance/sobject_constructor_values/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		API, Route, ID, Source string
		Accepted               bool
		Problems               []string
	}
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows {
		if row.Route != "anonymous" || row.ID != "stringBoolean" {
			continue
		}
		count++
		t.Run(row.API, func(t *testing.T) {
			if row.Accepted || len(row.Problems) != 1 {
				t.Fatalf("invalid constructor diagnostic row: %+v", row)
			}
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"),
				fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, row.API))
			var stdout, stderr bytes.Buffer
			code := Run(t.Context(), []string{"exec", "--project", root, row.Source}, &stdout, &stderr)
			want := ": " + row.Problems[0]
			if code != 1 || !strings.HasSuffix(strings.TrimSpace(stderr.String()), want) {
				t.Fatalf("exec exit=%d, stderr=%q, want exit 1 and diagnostic ending in %q", code, stderr.String(), want)
			}
		})
	}
	if count == 0 {
		t.Fatal("missing native String-to-Boolean constructor rows")
	}
}

// C168RP_077 reports the constructor expression's start in anonymous Apex.
func TestAnonymousConstructorFieldDiagnosticPosition(t *testing.T) {
	const message = "Field does not exist: Text__c on C168A5000000000Record__c"
	item := diagnostic.Diagnostic{
		Code: "GLADESEMA019", Message: message, NativeMessage: message,
		Range:               &diagnostic.Range{Start: diagnostic.Position{Line: 1, Column: 41}},
		HasNativeTokenRange: true,
	}
	if got, want := anonymousBodyDiagnosticError(item, "").Error(), "GLADESEMA019: 1:41 "+message; got != want {
		t.Fatalf("diagnostic = %q, want %q", got, want)
	}
}
