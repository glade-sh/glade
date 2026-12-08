package apextest

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSharingUndeleteSourceVersions(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "sharing_access_follow")
	table := filepath.Join(fixture, "foreign_undelete", "org.tsv")
	rows := readReleaseGateTSV(t, table, "api,method,observation")
	if len(rows) != 19 {
		t.Fatalf("got %d source versions, want all 19 from 50.0 through 68.0", len(rows))
	}
	names := []string{"SamFollow62", "SamFollow66", "SamFollow67", "SamFollow68"}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		if row[0] != api || row[1] != "f_undelete_sh_user" {
			t.Fatalf("%s:%d: expected f_undelete_sh_user at %s, got %v", table, i+2, api, row[:2])
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			copyTreePlain(t, filepath.Join(fixture, "project"), root)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			for _, class := range names {
				writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			}
			index := loadTestIndex(t, root)
			for _, class := range names {
				t.Run(class, func(t *testing.T) {
					run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: row[1], NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
					if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
						t.Fatalf("expected one observation, got %+v", run.Summary())
					}
					got := run.Suites[0].Cases[0]
					want := "Assertion Failed: RESULT => " + row[2]
					if got.ClassName != class || got.MethodName != row[1] || got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" || got.Problem.Message != want {
						t.Fatalf("NATIVE %s.%s %s:%d istest %s\nwant %q; got %s %+v", class, row[1], table, i+2, api, want, got.Status, got.Problem)
					}
				})
			}
		})
	}
}
