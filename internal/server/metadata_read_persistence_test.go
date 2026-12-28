package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func storeMetadataTestOrg(t *testing.T, org storage.OrgState) (*storage.SQLiteStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "records.db")
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.Save(org); err != nil {
		t.Fatal(err)
	}
	return store, path
}

func createContactAfterLookup(t *testing.T, s *Server) storage.ID {
	t.Helper()
	rec := neighborHTTPRequest(s, http.MethodPost, "/lightning/wire/createRecord", "application/json",
		`{"apiName":"Contact","fields":{"LastName":"Smith"}}`)
	var result struct {
		Data  struct{ ID storage.ID }
		Error *struct{ Message string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Error != nil {
		t.Fatalf("createRecord failed: %s", result.Error.Message)
	}
	if rec.Code != http.StatusOK || result.Data.ID == "" {
		t.Fatalf("createRecord returned HTTP %d without a successful create", rec.Code)
	}
	return result.Data.ID
}

func TestLightningCreateAfterObjectInfo(t *testing.T) {
	seed := testOrg()
	store, _ := storeMetadataTestOrg(t, seed)
	org, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStore(&org, store)
	rec := neighborHTTPRequest(s, http.MethodPost, "/lightning/wire/getObjectInfo", "application/json", `{"objectApiName":"Contact"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"apiName":"Contact"`) {
		t.Fatalf("getObjectInfo did not return Contact, HTTP %d", rec.Code)
	}
	id := createContactAfterLookup(t, s)
	if row := s.Org.Objects["Contact"].Records[id]; row.Fields["LastName"].String != "Smith" {
		t.Error("created Contact is missing")
	}
}

func addPageListView(t *testing.T, s *Server) string {
	t.Helper()
	view := filepath.Join(s.Source.Project.Root, "force-app/main/default/objects/Account/listViews/Local.listView-meta.xml")
	writeServerTestFile(t, view, `<ListView><fullName>Local</fullName><label>Project view</label><columns>ACCOUNT.NAME</columns><filterScope>Everything</filterScope></ListView>`)
	s.Source.Project.ListViewFiles = []string{view}
	return view
}

const viewCountController = `public class AjaxController {
	public Integer getTotal() {
		ApexPages.StandardSetController rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
		return rows.getListViewOptions().size();
	}
}`

func checkViewPage(t *testing.T, s *Server, want string) {
	t.Helper()
	rec := neighborHTTPRequest(s, http.MethodGet, "/apex/Views", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("page returned HTTP %d, want %q", rec.Code, want)
	}
}

func TestVisualforceStaticPageDoesNotSaveListViews(t *testing.T) {
	for _, refuse := range []bool{false, true} {
		t.Run(map[bool]string{false: "Reopen", true: "RefuseSave"}[refuse], func(t *testing.T) {
			s := newVisualforceFixtureServer(t, "Views.page", `<apex:page>static page</apex:page>`, "")
			view := addPageListView(t, s)
			store, path := storeMetadataTestOrg(t, *s.Org)
			s.Store = store
			if refuse {
				s.Store = &failingStore{}
			}
			checkViewPage(t, s, "static page")
			if err := os.Remove(view); err != nil {
				t.Fatal(err)
			}
			org, err := storage.LoadSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			restarted := newVisualforceFixtureServer(t, "Views.page", `<apex:page controller="AjaxController">views={!total}</apex:page>`, viewCountController)
			restarted.Org = &org
			checkViewPage(t, restarted, "views=0")
		})
	}
}
