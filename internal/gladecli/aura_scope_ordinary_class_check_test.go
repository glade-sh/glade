package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TestAuraScopeOrdinaryClassCheckRoute runs `glade check` on the shape of
// NATIVE internal/sema/testdata/conformance/aura-scope-ordinary-class/org.tsv:2-20
// (saved class deploy, API 50.0-68.0): a top-level, non-test
// class whose public static String method carries
// @AuraEnabled(cacheable=true scope='global'). Native reports the scope version
// message at API 50.0-54.0 and compiles the class from 55.0.
func TestAuraScopeOrdinaryClassCheckRoute(t *testing.T) {
	const message = "Annotation property, scope on AuraEnabled, must be in version 55 or higher"
	for _, api := range []string{"50.0", "54.0", "55.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/Probe.cls"), "public class Probe {\n  @AuraEnabled(cacheable=true scope='global')\n  public static String scoped() { return 'SCOPED'; }\n}\n")
			var out, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--no-progress", "--json"}, &out, &stderr)
			var report diagnostic.Report
			if err := json.Unmarshal(out.Bytes(), &report); err != nil {
				t.Fatalf("decode %v: %s", err, stderr.String())
			}
			var errors []diagnostic.Diagnostic
			for _, d := range report.Diagnostics {
				if d.Severity == diagnostic.Error {
					errors = append(errors, d)
				}
			}
			if api == "55.0" || api == "68.0" {
				if code != 0 || len(errors) != 0 {
					t.Fatalf("code=%d errors=%+v", code, errors)
				}
				return
			}
			if code != 1 || len(errors) != 1 || errors[0].Message != message {
				t.Fatalf("want %q code=%d errors=%+v", message, code, errors)
			}
		})
	}
}
