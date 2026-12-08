package testdaemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/testreport"
)

// The project's only page arrives after the daemon indexed it, with markup
// that page deployment rejects until the controller exists. Native results are
// in ../apextest/testdata/visualforce_page_source/org.tsv. The daemon picks
// up each arrival through Reload, as a watcher does for a page or class save.
func TestDaemonRejectsLateOnlyVisualforcePageUntilItsControllerArrives(t *testing.T) {
	for _, route := range []string{"direct", "V1"} {
		t.Run(route, func(t *testing.T) {
			t.Cleanup(apextest.InvalidateRuntimeCaches)
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS("../apextest/testdata/visualforce_page_source")); err != nil {
				t.Fatal(err)
			}
			base := filepath.Join(root, "force-app/main/default")
			if err := os.RemoveAll(filepath.Join(base, "pages")); err != nil {
				t.Fatal(err)
			}
			d, err := New(root)
			if err != nil {
				t.Fatal(err)
			}
			opts := apextest.Options{NoDiskCache: true, Parallelism: 1}
			runTests := func() (testreport.Summary, string) {
				t.Helper()
				if err := d.Reload(); err != nil {
					t.Fatal(err)
				}
				var run testreport.Run
				if route == "direct" {
					run = d.RunOptions(opts)
				} else {
					var err error
					run, _, _, err = d.RunRequestV1(t.Context(), NewRunRequestV1(opts, "", 0, 0, false), nil, nil)
					if err != nil {
						t.Fatal(err)
					}
				}
				var problems []string
				for _, suite := range run.Suites {
					for _, testCase := range suite.Cases {
						if testCase.Problem != nil {
							problems = append(problems, testCase.MethodName+": "+testCase.Problem.Message)
						}
					}
				}
				return run.Summary(), strings.Join(problems, "\n")
			}

			writeFile(t, filepath.Join(base, "pages/ProbeScreen.page"),
				`<apex:page controller="NativeF21Controller">{!greeting}</apex:page>`)
			if got, problems := runTests(); got.Total != 2 || got.Passed != 1 ||
				!strings.Contains(problems, "namedPage: ") || !strings.Contains(problems, "unknown Visualforce page Page.ProbeScreen") {
				t.Fatalf("before controller: summary = %#v; %s", got, problems)
			}

			writeFile(t, filepath.Join(base, "classes/NativeF21Controller.cls"),
				`public class NativeF21Controller { public String getGreeting() { return 'probe'; } }`)
			if got, problems := runTests(); got.Total != 2 || got.Passed != 2 {
				t.Fatalf("after controller: summary = %#v; %s", got, problems)
			}
		})
	}
}
