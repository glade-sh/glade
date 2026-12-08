package apextest

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// NATIVE partial undelete with a missing delete grant: testdata/conformance/partial_undelete_versions/org.tsv:2, saved Apex APIs 50.0–68.0.
func TestPartialUndeleteSourceVersions(t *testing.T) {
	const base = "testdata/conformance/"
	const method = "f_undelete_obj_partial_user"
	classes := []string{"SamFollow62", "SamFollow66", "SamFollow67", "SamFollow68"}
	rows := readReleaseGateTSV(t, base+"partial_undelete_versions/org.tsv", "api,class,message,capture")
	repeat := readReleaseGateTSV(t, base+"partial_undelete_versions/repeat.tsv", "api,class,method,status,exception_type,message,utc")
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			want := make(map[string]string)
			for _, row := range rows {
				if row[0] != api {
					continue
				}
				if _, duplicate := want[row[1]]; duplicate || row[2] == "" || row[3] == "" {
					t.Fatalf("duplicate or incomplete native observation for %s", row[1])
				}
				want[row[1]] = row[2]
			}
			if len(want) != len(classes) {
				t.Fatalf("got %d native observations, want %d", len(want), len(classes))
			}
			if major >= 63 && major <= 65 {
				repeated := map[string]bool{}
				for _, row := range repeat {
					if row[0] != api {
						continue
					}
					class := row[1]
					message, ok := want[class]
					if !ok || repeated[class] || row[2] != method || row[3] != "fail" ||
						row[4] != "System.AssertException" || row[5] != message || row[6] == "" {
						t.Fatalf("repeat capture differs for %s at API %s: %v", class, api, row)
					}
					repeated[class] = true
				}
				if len(repeated) != len(classes) {
					t.Fatalf("got %d repeat observations, want %d", len(repeated), len(classes))
				}
			}
			root := copyNativeBehaviorProject(t, base+"sharing_access_follow/project", api)
			index := loadTestIndex(t, root)
			opts := Options{SelectedClasses: classes, SelectedMethod: method, NoDiskCache: true, Parallelism: 1}
			cases := Discover(index, opts)
			for _, c := range cases {
				if c.APIVersion != api {
					t.Fatalf("%s has source API %s, want %s", c.ClassName, c.APIVersion, api)
				}
			}
			run := RunCasesContext(t.Context(), index, opts, cases)
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					message, ok := want[c.ClassName]
					if !ok || c.MethodName != method || c.Status != testreport.StatusFail || c.Problem == nil || c.Problem.Type != "System.AssertException" || c.Problem.NativeResultMessage() != message {
						t.Errorf("%s.%s: got %s %+v, want assertion %q", c.ClassName, c.MethodName, c.Status, c.Problem, message)
					}
					delete(want, c.ClassName)
				}
			}
			if len(want) > 0 {
				t.Fatalf("missing results for %v", want)
			}
		})
	}
}
