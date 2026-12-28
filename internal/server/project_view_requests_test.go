package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func addRequestViews(t *testing.T, s *Server, names ...string) {
	t.Helper()
	for _, name := range names {
		path := filepath.Join(s.Source.Project.Root, "force-app/main/default/objects/Account/listViews", name+".listView-meta.xml")
		writeServerTestFile(t, path, fmt.Sprintf(`<ListView><fullName>%[1]s</fullName><label>%[1]s</label><columns>ACCOUNT.NAME</columns><filterScope>Everything</filterScope></ListView>`, name))
		view, err := loadListView(path, len(s.Source.Project.ListViewFiles)+1)
		if err != nil {
			t.Fatal(err)
		}
		s.Source.ListViews["Account"] = append(s.Source.ListViews["Account"], view)
		s.Source.Project.ListViewFiles = append(s.Source.Project.ListViewFiles, path)
	}
}

func TestProjectFilterAfterListDelete(t *testing.T) {
	s := newVisualforceFixtureServer(t, "Views.page", `<apex:page controller="AjaxController">selected={!selected}</apex:page>`, `public class AjaxController {
		public String getSelected() {
			ApexPages.StandardSetController rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
			for (SelectOption opt : rows.getListViewOptions()) if (opt.getLabel() == 'B') return opt.getValue();
			return 'missing';
		}
	}`)
	addRequestViews(t, s, "A", "B", "C")
	readID := func() string {
		t.Helper()
		rec := neighborHTTPRequest(s, http.MethodGet, "/apex/Views", "", "")
		match := regexp.MustCompile(`selected=([A-Za-z0-9]{18})`).FindStringSubmatch(rec.Body.String())
		if rec.Code != http.StatusOK || len(match) != 2 {
			t.Fatalf("page did not return the filter ID, HTTP %d", rec.Code)
		}
		return match[1]
	}
	id := readID()
	metadataWireResult(t, s, "deleteListInfo", `{"objectApiName":"Account","listViewApiName":"A"}`, "null")
	if readID() != id {
		t.Error("deleting the preceding view changed the retained filter ID")
	}
	if err := s.ReloadProjectState(s.Source, *s.Index, s.runtime, nil); err != nil {
		t.Fatal(err)
	}
	if readID() != id {
		t.Error("project reload changed the retained filter ID")
	}
}

func TestRESTListViewAfterPage(t *testing.T) {
	s := newVisualforceFixtureServer(t, "Views.page", `<apex:page>ready</apex:page>`, "")
	storage.EnsureStandardObject(s.Org, "ListView")
	addRequestViews(t, s, "Local")
	checkViewPage(t, s, "ready")
	check := func(want int) {
		t.Helper()
		path := "/services/data/v67.0/query?q=" + url.QueryEscape("SELECT Id FROM ListView WHERE DeveloperName='Local'")
		rec := neighborHTTPRequest(s, http.MethodGet, path, "", "")
		var result struct {
			TotalSize int
			Records   []struct{ ID string }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusOK || result.TotalSize != want || len(result.Records) != want || want == 1 && result.Records[0].ID == "" {
			t.Errorf("REST returned HTTP %d and %d views, want %d", rec.Code, len(result.Records), want)
		}
		if len(s.Org.Objects["ListView"].Records) != 0 {
			t.Fatal("REST published project views as stored rows")
		}
	}
	check(1)
	metadataWireResult(t, s, "deleteListInfo", `{"objectApiName":"Account","listViewApiName":"Local"}`, "null")
	check(0)
}

func TestApexRESTUnrelatedViewWork(t *testing.T) {
	s := newVisualforceFixtureServer(t, "Views.page", `<apex:page>ready</apex:page>`, `@RestResource(urlMapping='/simple/*')
	global class AjaxController {
		@HttpGet global static Integer one() { return 1; }
	}`)
	call := func() {
		rec := neighborHTTPRequest(s, http.MethodGet, "/services/apexrest/simple/", "", "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "1" {
			t.Fatalf("expected 1 from REST, HTTP %d", rec.Code)
		}
	}
	base := testing.AllocsPerRun(3, call)
	for i := 0; i < 1000; i++ {
		addRequestViews(t, s, fmt.Sprintf("Local%d", i))
	}
	withViews := testing.AllocsPerRun(3, call)
	t.Logf("Apex REST allocations per request, zero views %.0f, 1000 views %.0f", base, withViews)
	if withViews > base+1000 {
		t.Error("unrelated REST call allocated per project view")
	}
}
