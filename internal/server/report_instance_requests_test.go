package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE distinct submissions report_instances/anonymous-first.tsv:6-9.
// Local history ends with the request. A stale ID must stay unavailable.
func TestReportInstanceAcrossRequests(t *testing.T) {
	const reports = "../apextest/testdata/conformance/report_instances/project/force-app/main/default/reports"
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	if err := os.CopyFS(filepath.Join(base, "reports"), os.DirFS(reports)); err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(base, "classes/ReportRequests.cls"), `
@RestResource(urlMapping='/report-requests')
global class ReportRequests {
    @HttpGet global static String submit() {
        String saved = RestContext.request.params.get('saved');
        String name = saved == null ? 'LocalAccounts' : 'OtherAccounts';
        Id rid = [SELECT Id FROM Report WHERE DeveloperName = :name LIMIT 1].Id;
        String current = Reports.ReportManager.runAsyncReport(rid).getId();
        System.assertEquals(rid, Reports.ReportManager.getReportInstance(current).getReportId());
        System.assertEquals(current, Reports.ReportManager.getReportInstances(rid)[0].getId());
        if (saved != null) {
            try {
                Reports.ReportManager.getReportInstance(saved).getReportId();
                return 'stale instance resolved';
            } catch (System.UnsupportedOperationException e) {
                System.assert(e.getMessage().contains('hosted Reports service'));
            }
        }
        return current;
    }
}`)
	writeServerTestFile(t, filepath.Join(base, "classes/ReportRequests.cls-meta.xml"), `<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			org := storage.NewOrgState()
			if err := resource.ApplyProject(&org, p); err != nil {
				t.Fatal(err)
			}
			host := New(&org)
			host.SetProjectIndex(idx)
			request := func(query string) string {
				t.Helper()
				rec := httptest.NewRecorder()
				host.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/apexrest/report-requests"+query, nil))
				var id string
				if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &id) != nil || len(id) != 18 {
					t.Fatalf("submit: HTTP %d %s", rec.Code, rec.Body.String())
				}
				return id
			}
			first := request("")
			for _, saved := range []string{first, first[:15]} {
				if next := request("?saved=" + saved); next == first {
					t.Fatal("reused a report instance ID")
				}
			}
		})
	}
}
