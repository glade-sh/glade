package vm_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The saved test observes both Case counts, Lead count, access bits and describe flags.
// At API 62 the older Lead-only public-read capture rejected the Lead count.
func TestCommunityLeadCountWithPublicReadModels(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/lead_read_model_recalculation"
	for _, tc := range []struct {
		api      string
		caseRead bool
		count    string
	}{
		{"50.0", true, "0"}, {"62.0", true, "0"}, {"66.0", true, "0"},
		{"62.0", false, "E"}, {"67.0", true, "E"},
	} {
		t.Run(fmt.Sprintf("%s/CaseRead=%t", tc.api, tc.caseRead), func(t *testing.T) {
			root := t.TempDir()
			meta := filepath.Join(root, "force-app/main/default")
			if err := os.CopyFS(meta, os.DirFS(fixture+"/project")); err != nil {
				t.Fatal(err)
			}
			if !tc.caseRead {
				if err := os.Remove(filepath.Join(meta, "objects/Case/Case.object-meta.xml")); err != nil {
					t.Fatal(err)
				}
			}
			write := func(path, body string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0644); err != nil {
					t.Fatal(err)
				}
			}
			scratch, err := os.ReadFile(fixture + "/project-scratch-def.json")
			if err != nil {
				t.Fatal(err)
			}
			write(filepath.Join(root, "config/project-scratch-def.json"), string(scratch))
			write(filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, tc.api))
			for _, name := range []string{"PclCcTest", "PclSupport"} {
				write(filepath.Join(meta, "classes", name+".cls-meta.xml"), "<ApexClass><apiVersion>"+tc.api+"</apiVersion></ApexClass>")
			}
			proj := mustLoadProject(t, root)
			model, err := schema.LoadProject(proj)
			if err != nil {
				t.Fatal(err)
			}
			run := apextest.Run(typesys.Build(proj, model), apextest.Options{SelectedClasses: []string{"PclCcTest"}, SelectedMethod: "run", NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatal("missing saved-test observation")
			}
			problem := run.Suites[0].Cases[0].Problem
			want := "Assertion Failed: cc|r=000|e=000|q=0,0," + tc.count + "|a=10"
			if problem == nil || problem.Type != "System.AssertException" || problem.Message != want {
				t.Fatalf("got %+v, want %q", problem, want)
			}
		})
	}
}
