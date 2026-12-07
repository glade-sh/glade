package apextest_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

func versionedUserModeIndex(t *testing.T, project, fixtureAPI, targetAPI string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(project)); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if entry.Name() == "sfdx-project.json" || strings.HasSuffix(path, ".cls-meta.xml") {
			body := strings.ReplaceAll(string(c12Read(t, path)), fixtureAPI, targetAPI)
			return os.WriteFile(path, []byte(body), 0600)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := c12LoadIndex(t, root)
	if index.HasErrors() || sema.Analyze(index).HasErrors() {
		t.Fatal("fixture has source diagnostics")
	}
	return index
}

func TestUserModeFieldResolutionNativeVersions(t *testing.T) {
	const class = "V35IaShapesTest"
	methods := []string{
		"agg_group2", "m_denied_lookup_where", "g_group_only", "acct_rel",
		"o_child_where_then_order", "o_group_having", "g_group_in_having_both", "g_group_two_in",
	}
	project := filepath.Join("testdata", "conformance", "user_mode_inaccessible_shapes", "project")
	native := loadUserModeNativeVersions(t)
	messages := userModeNativeMessages(t)
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			index := versionedUserModeIndex(t, project, "62.0", api)
			c12VerifyContext(t, index, class, "", api)
			checkUserModeBaseline(t, index, api, class, messages)
			for _, method := range methods {
				t.Run(method, func(t *testing.T) {
					result := runUserModeCase(t, index, class, method)
					want, ok := native[api+"/"+class+"."+method]
					if !ok {
						t.Fatal("missing native observation")
					}
					raw, err := c12CapturePayload(result, class, method, method)
					if err != nil {
						t.Fatal(err)
					}
					messages[api+"/"+class+"."+method].check(t, result.Problem.Message)
					got, err := c12JSONObject(raw)
					if err != nil || !reflect.DeepEqual(got, want) {
						t.Fatalf("native=%v\nGlade=%v (decode error %v)", want, got, err)
					}
				})
			}
		})
	}
}

func runUserModeCase(t *testing.T, index typesys.Index, class, method string) testreport.Case {
	t.Helper()
	run := apextest.Run(index, apextest.Options{
		SelectedClasses: []string{class}, SelectedMethod: method, Parallelism: 1, NoDiskCache: true,
	})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatal("expected one selected Apex test")
	}
	return run.Suites[0].Cases[0]
}

func checkUserModeBaseline(t *testing.T, index typesys.Index, api, class string, messages map[string]userModeObservation) {
	t.Helper()
	t.Run("baseline", func(t *testing.T) {
		result := runUserModeCase(t, index, class, "baseline")
		if result.ClassName != class || result.MethodName != "baseline" || result.Status != testreport.StatusPass || result.Problem != nil {
			t.Fatal("expected passing arithmetic baseline")
		}
		messages[api+"/"+class+".baseline"].check(t, "Pass")
	})
}

type userModeObservation struct {
	message string
	line    int
}

func (o userModeObservation) check(t *testing.T, message string) {
	t.Helper()
	if o.message == "" || message != o.message {
		t.Fatalf("result differs from user_mode_field_resolution_versions/org.tsv:%d", o.line)
	}
}

// user_mode_field_resolution_versions/org.tsv retains the archived assertions on
// lines 2–11. Lines 12–334 and 335–657 record the first validation and its repeat
// at source APIs 50.0 through 68.0, in cases.tsv order within each version.
func userModeNativeMessages(t *testing.T) map[string]userModeObservation {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", "user_mode_field_resolution_versions")
	cases := strings.Split(strings.TrimSuffix(string(c12Read(t, filepath.Join(dir, "cases.tsv"))), "\n"), "\n")
	rows := strings.Split(strings.TrimSuffix(string(c12Read(t, filepath.Join(dir, "org.tsv"))), "\n"), "\n")
	const archiveCount = 10
	if len(cases) != 18 || len(rows) != 1+archiveCount+2*19*(len(cases)-1) ||
		cases[0] != "project\tclass\tmethod\tfixture_api" || rows[0] != "source_apis\tclass\tmethod\tmessage\trun" {
		t.Fatal("incomplete field resolution captures")
	}
	var methods []string
	seen := map[string]bool{}
	for i, row := range cases[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) != 4 || cols[0] == "" || cols[1] == "" || cols[2] == "" || cols[3] == "" {
			t.Fatalf("invalid cases.tsv:%d", i+2)
		}
		method := cols[1] + "." + cols[2]
		if seen[method] {
			t.Fatalf("duplicate case %s", method)
		}
		seen[method] = true
		methods = append(methods, method)
	}
	line := 1
	read := func(api, method, run string) userModeObservation {
		t.Helper()
		cols := strings.Split(rows[line], "\t")
		line++
		if len(cols) != 5 || cols[0] != api || cols[1]+"."+cols[2] != method || cols[3] == "" || cols[4] != run {
			t.Fatalf("invalid org.tsv:%d for %s %s run %s", line, api, method, run)
		}
		return userModeObservation{message: cols[3], line: line}
	}
	archive := map[string]userModeObservation{}
	for _, method := range methods[:archiveCount] {
		archive[method] = read("50.0-68.0", method, "archive")
	}
	observations := map[string]userModeObservation{}
	for _, run := range []string{"1", "2"} {
		for major := 50; major <= 68; major++ {
			api := fmt.Sprintf("%d.0", major)
			for _, method := range methods {
				obs := read(api, method, run)
				if previous, ok := archive[method]; ok {
					previous.check(t, obs.message)
				}
				key := api + "/" + method
				if run == "1" {
					observations[key] = obs
				} else {
					observations[key].check(t, obs.message)
				}
			}
		}
	}
	return observations
}
