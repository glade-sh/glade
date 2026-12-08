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

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/testreport"
)

// Native deploys at 50.0, 62.0, 67.0 and 68.0 rejected the static query
// in B4CategoryProbe before it could run any of its data category DML.
func TestMissingKnowledgeDataCategoryGroupNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/knowledge_publishing/project"
	const class = "force-app/main/default/classes/B4CategoryProbe.cls"
	const group = "force-app/main/default/datacategorygroups/Guides.datacategorygroup-meta.xml"
	const want = "Invalid data category group name provided: Guides. There is no category group matching the provided data category group developer name."
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyFixture := func(path string) {
				t.Helper()
				source, err := os.ReadFile(filepath.Join(fixture, path))
				if err != nil {
					t.Fatal(err)
				}
				writeTestFile(t, filepath.Join(root, path), string(source))
			}
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			copyFixture("config/project-scratch-def.json")
			copyFixture(class)
			writeTestFile(t, filepath.Join(root, class+"-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")

			check := func() (int, []nativeSemaProblem) {
				var out, stderr bytes.Buffer
				code := Run(context.Background(), []string{"check", "--project", root, "--no-progress", "--json"}, &out, &stderr)
				var report diagnostic.Report
				if err := json.Unmarshal(out.Bytes(), &report); err != nil {
					t.Fatalf("decode compile report: %v\n%s\n%s", err, out.String(), stderr.String())
				}
				var errors []nativeSemaProblem
				for _, d := range report.Diagnostics {
					if d.Severity == diagnostic.Error && d.Range != nil {
						errors = append(errors, nativeSemaProblem{Message: d.Message, Line: d.Range.Start.Line, Column: d.Range.Start.Column})
					}
				}
				return code, errors
			}
			if code, actual := check(); code != 1 || !slices.Equal(actual, []nativeSemaProblem{{Message: want, Line: 5, Column: 24}}) {
				t.Errorf("native deployment rejected with %q at 5:24, Glade exit=%d diagnostics=%+v", want, code, actual)
			}
			result := runSemaNativeTest(t, root, "B4CategoryProbe", 1)
			if result.Status != testreport.StatusCompileError || result.Problem == nil || !strings.Contains(result.Problem.ResultMessage(), ":5:24: GLADESEMA_QUERY_DATA_CATEGORY: "+want) {
				t.Errorf("native compilation failed, Glade status=%s problem=%+v", result.Status, result.Problem)
			}

			copyFixture(group)
			if code, problems := check(); code != 0 || len(problems) != 0 {
				t.Errorf("existing category group should compile, Glade exit=%d diagnostics=%+v", code, problems)
			}
		})
	}
}
