package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

// All test entries deploy the same eleven classes at one API. Deployment
// fails before method selection. Compare the fields a deployment client
// reads from check --json, including the top-level line and column.
//
// NATIVE reserved-name-and-nested-type internal/apextest/testdata/conformance/inner_type_nesting_deploy/org.tsv:2-39 deploy 50.0-68.0
func TestCheckInnerTypeNestingFullDeployment(t *testing.T) {
	const conformance = "../apextest/testdata/conformance"
	classes := make(map[string]string)
	for _, dir := range []string{"classes", "mixed", "named"} {
		files, err := filepath.Glob(filepath.Join(conformance, "namespace_forname_independent", dir, "*.cls"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			classes[strings.TrimSuffix(filepath.Base(file), ".cls")] = string(source)
		}
	}
	if len(classes) != 11 {
		t.Fatalf("deployment has %d classes, want 11", len(classes))
	}

	rows := testutil.ReadCaptureTSV(t, filepath.Join(conformance, "inner_type_nesting_deploy", "org.tsv"))
	if len(rows) != 39 || strings.Join(rows[0], " ") != "api route file line column problem" {
		t.Fatalf("unexpected deployment capture: %d rows, header %q", len(rows), rows[0])
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			var want []string
			for _, row := range rows[1:] {
				if row[0] == api && row[1] == "deploy" {
					want = append(want, "force-app/main/default/"+strings.Join(row[2:], "\t"))
				}
			}
			root := classFileNameProject(t, api, classes)
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
			var stdout, stderr bytes.Buffer
			code := Run(context.Background(), []string{"check", "--project", root, "--json", "--no-cache", "--no-progress"}, &stdout, &stderr)
			var report struct {
				Status      string
				Diagnostics []struct {
					Severity, File, Message string
					Line, Column            int
				}
			}
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || code != 1 || report.Status != "failed" {
				t.Fatalf("check exit %d, decode %v, stdout %s, stderr %s", code, err, &stdout, &stderr)
			}
			var got []string
			for _, d := range report.Diagnostics {
				if d.Severity == "error" {
					got = append(got, fmt.Sprintf("%s\t%d\t%d\t%s", d.File, d.Line, d.Column, d.Message))
				}
			}
			slices.Sort(got)
			slices.Sort(want)
			if len(want) != 2 || !slices.Equal(got, want) {
				t.Fatalf("API %s deployment errors %q, want %q", api, got, want)
			}
		})
	}
}
