package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// TestStandardObjectShapeCompileNamedPositions compares the line, column and
// text of every native compile error of a named class with Glade's, as sets.
// The message-only test above accepts any position.
//
// NATIVE standard-object-shape-compile-named-positions internal/apextest/testdata/conformance/standard_object_shape_compile/org.tsv named rows N01 to N15, H04 to H12, API 50.0 through 68.0
//
// Fail before: on merge base c129a4430b this test fails (property positions,
// accessor copies and absent-object companion errors differ):
//
//	go test ./internal/apextest -run TestStandardObjectShapeCompileNamedPositions/62.0
func TestStandardObjectShapeCompileNamedPositions(t *testing.T) {
	rows := readStandardObjectShapeRows(t)
	expected := map[string][]string{}
	var order []string
	for _, row := range rows {
		if row.Route != "named" {
			continue
		}
		key := row.API + "|" + row.Case
		if _, seen := expected[key]; !seen {
			order = append(order, key)
			expected[key] = nil
		}
		if row.Compile == "COMPILE_ERROR" {
			expected[key] = append(expected[key], row.Observed)
		}
	}
	declared := []string{"EnableSetPasswordInApi"}
	byAPI := map[string][]string{}
	for _, key := range order {
		api, _, _ := strings.Cut(key, "|")
		byAPI[api] = append(byAPI[api], key)
	}
	for api, keys := range byAPI {
		t.Run(api, func(t *testing.T) {
			for _, key := range keys {
				_, name, _ := strings.Cut(key, "|")
				source, err := os.ReadFile(filepath.Join(standardObjectShapeDir, "named", name+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				classes := standardObjectShapeBaseClasses(t)
				classes[name] = string(source)
				var got []string
				for _, d := range sema.Analyze(standardObjectShapeProject(t, api, declared, classes)).Diagnostics {
					if d.Severity == diagnostic.Error && d.Range != nil && strings.HasSuffix(d.File, "/"+name+".cls") {
						got = append(got, fmt.Sprintf("line %d col %d: %s", d.Range.Start.Line, d.Range.Start.Column, nativeDiagnosticText(d)))
					}
				}
				want := slices.Clone(expected[key])
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s named %s: Glade %q; native %q", name, api, got, want)
				}
			}
		})
	}
}
