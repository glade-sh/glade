package sema

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func TestPermissionSetAssignmentDeploymentVersions(t *testing.T) {
	// Both methods deploy together with R6Probe. Compare every component error
	// even when multiple diagnostics have the same message on different lines.
	project := "../apextest/testdata/conformance/r6flow_expiry/api62/force-app/main/default/classes"
	files := map[string]string{}
	for _, name := range []string{"R6ExpiryTest.cls", "R6Probe.cls"} {
		source, err := os.ReadFile(filepath.Join(project, name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(source)
	}
	oracle, err := os.Open("testdata/permission_assignment_expiry/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer oracle.Close()
	reader := csv.NewReader(oracle)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 || strings.Join(rows[0], ",") != "api,component,line,column,problem" {
		t.Fatalf("invalid native deployment rows: %v", err)
	}
	expected := map[string][]string{}
	for _, row := range rows[1:] {
		api := row[0]
		if row[1] == "" {
			expected[api] = []string{}
		} else {
			expected[api] = append(expected[api], strings.Join(row[1:], "\t"))
		}
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			want, ok := expected[api]
			if !ok {
				t.Fatal("missing native deployment outcome")
			}
			var got []string
			for _, d := range analyzeDeclarationProjectWithAPIVersion(t, files, api).Diagnostics {
				if d.Severity != diagnostic.Error {
					continue
				}
				if d.Range == nil {
					t.Fatalf("missing source location for %q", d.Message)
				}
				// The test runner reports a column only for a native position or
				// a verified token range. An internal source span alone is insufficient.
				if d.NativePosition == nil && !d.HasNativeTokenRange {
					t.Errorf("missing deployment column for %q", d.Message)
				}
				pos := d.Range.Start
				if d.NativePosition != nil {
					pos = *d.NativePosition
				}
				message := d.Message
				if d.NativeMessage != "" {
					message = d.NativeMessage
				}
				component := strings.TrimSuffix(filepath.Base(d.File), ".cls")
				got = append(got, fmt.Sprintf("%s\t%d\t%d\t%s", component, pos.Line, pos.Column, message))
			}
			slices.Sort(got)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("component diagnostics\ngot  %q\nwant %q", got, want)
			}
		})
	}
}
