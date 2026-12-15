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

func TestCheckCapi2AssignedOutputNativeConformance(t *testing.T) {
	// capi2_assigned_outputs/org.tsv records both sides of these class API boundaries.
	for _, row := range []struct {
		name               string
		before, introduced string
	}{
		{"SmartDataDiscoveryMulticlassPredict", "51.0", "52.0"},
		{"ExternalLearningOutput", "59.0", "60.0"},
	} {
		for _, api := range []string{row.before, row.introduced} {
			t.Run(row.name+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"62.0","packageDirectories":[{"path":"force-app","default":true}]}`)
				writeNeighborOverrideClass(t, root, "AssignedOutputProbe", api, fmt.Sprintf(`@IsTest private class AssignedOutputProbe {
					@IsTest static void probe() {
						ConnectApi.%[1]s x = new ConnectApi.%[1]s();
						x.type = 'wrong';
						String value = String.valueOf(x.type);
					}
				}`, row.name))
				var out, stderr bytes.Buffer
				code := Run(context.Background(), []string{"check", "--project", root, "--no-cache", "--json"}, &out, &stderr)
				var report diagnostic.Report
				if err := json.Unmarshal(out.Bytes(), &report); err != nil {
					t.Fatalf("decode check report: %v\n%s\n%s", err, &out, &stderr)
				}
				wantError := api == row.before
				wantCode := 0
				if wantError {
					wantCode = 1
				}
				want := "Property not added until version " + row.introduced + ": type"
				for _, d := range report.Diagnostics {
					if d.Severity == diagnostic.Error {
						if d.Message != want {
							t.Errorf("check diagnostic = %q, want %q", d.Message, want)
						}
					}
				}
				if code != wantCode || report.HasErrors() != wantError {
					t.Fatalf("check exit = %d, want %d, diagnostics = %+v, stderr = %s", code, wantCode, report.Diagnostics, &stderr)
				}
			})
		}
	}
}
