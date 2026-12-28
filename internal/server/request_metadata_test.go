package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestLightningLookupThenRecordSave(t *testing.T) {
	s := sparseLightningServer(t)
	metadataWireResult(t, s, "getObjectInfos", `{"objectApiNames":["Contact","Account"]}`, `"AccountNumber":`)
	local := neighborHTTPRequest(s, http.MethodGet, "/lightning/local/objects.json?q=Contact", "", "")
	if local.Code != http.StatusOK || !strings.Contains(local.Body.String(), `"apiName":"Contact"`) {
		t.Error("object search lost the standard object")
	}
	metadataWireResult(t, s, "getRelatedListInfo", `{"parentObjectApiName":"Account","relatedListId":"Contacts"}`, `"fieldApiName":"AccountId"`)
	if _, found := s.Org.Objects["Account"].Definition.Fields["AccountNumber"]; found {
		t.Error("read changed the saved definition")
	}
	metadataWireResult(t, s, "updateRecord", `{"fields":{"Id":"001000000000001AAA","AccountNumber":"123"}}`, `"id":"001000000000001AAA"`)
	disk, err := s.Store.(*storage.SQLiteStore).Load()
	if err != nil {
		t.Fatal(err)
	}
	if disk.Objects["Account"].Records["001000000000001AAA"].Fields["AccountNumber"].String != "123" {
		t.Error("updated field did not reach SQLite")
	}
	if _, found := disk.Objects["Contact"]; found {
		t.Error("unrelated schema was saved with the update")
	}
}

func TestProjectViewsAcrossApexRequests(t *testing.T) {
	const controller = `@RestResource(urlMapping='/viewcount/*')
 global class AjaxController {
  @HttpGet global static Integer total() {
   return [SELECT COUNT() FROM ListView WHERE DeveloperName = 'Local'];
  }
  @AuraEnabled public static Integer countViews() { return total(); }
  @RemoteAction public static Integer options() { return total(); }
 }`
	for _, route := range []string{"Lightning", "REST", "Remoting", "Anonymous"} {
		t.Run(route, func(t *testing.T) {
			s := newVisualforceRemotingFixtureServer(t, "Remote.page", `<apex:page controller="AjaxController">ready</apex:page>`, controller)
			s.Org.Objects["Account"] = testOrg().Objects["Account"]
			addPageListView(t, s)
			store, path := storeMetadataTestOrg(t, *s.Org)
			s.Store = store
			envelope := remotingEnvelopeWithViewState(t, s, `[{"action":"AjaxController","method":"options","data":[],"type":"rpc","tid":1}]`)
			if err := s.runtime.RegisterTrigger(vm.Trigger{Name: "Observe", Object: "AccountChangeEvent", Timing: "after", Operation: "insert"}); err != nil {
				t.Fatal(err)
			}
			switch route {
			case "Lightning":
				rec := neighborHTTPRequest(s, http.MethodPost, "/lightning/apex/AjaxController/countViews", "application/json", "{}")
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":1`) {
					t.Errorf("Lightning view count = %s", rec.Body.String())
				}
			case "REST":
				rec := neighborHTTPRequest(s, http.MethodGet, "/services/apexrest/viewcount/", "", "")
				if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "1" {
					t.Errorf("REST view count = %s", rec.Body.String())
				}
			case "Remoting":
				rows := postVisualforceRemoting(t, s, envelope)
				if len(rows) != 1 || !rows[0].Status || rows[0].Result != float64(1) {
					t.Errorf("remoting view count = %+v", rows)
				}
			case "Anonymous":
				query := url.Values{"anonymousBody": {"System.assertEquals(1, AjaxController.total());"}}
				rec := neighborHTTPRequest(s, http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), "", "")
				var result struct{ Success bool }
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || !result.Success {
					t.Errorf("anonymous view count assertion failed, HTTP %d", rec.Code)
				}
			}
			disk, err := storage.LoadSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, state := range []*storage.OrgState{s.Org, &disk} {
				if _, found := state.Objects["AccountChangeEvent"]; found || len(state.Objects["ListView"].Records) != 0 {
					t.Error("request published runtime metadata")
				}
			}
		})
	}
}

func TestPageRuntimeSchemaDuringWrite(t *testing.T) {
	s, path := pageRecordServer(t, `<apex:page controller="AjaxController" action="{!save}">saved</apex:page>`, `public class AjaxController {
  public void save() { insert new Account(Name='Saved'); }
 }`)
	if err := s.runtime.RegisterTrigger(vm.Trigger{Name: "Observe", Object: "AccountChangeEvent", Timing: "after", Operation: "insert"}); err != nil {
		t.Fatal(err)
	}
	rec := neighborHTTPRequest(s, http.MethodGet, "/apex/Edit", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "saved") {
		t.Fatalf("page HTTP %d", rec.Code)
	}
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, found := disk.Objects["AccountChangeEvent"]; found || len(disk.Objects["Account"].Records) != 1 {
		t.Error("expected only the controller edit on disk")
	}
}

func TestVisualforceRemotingProjectViewEdits(t *testing.T) {
	s := newVisualforceRemotingFixtureServer(t, "Remote.page", `<apex:page controller="AjaxController">ready</apex:page>`, `public class AjaxController {
  @RemoteAction public static String save() {
   ApexPages.StandardSetController rows = new ApexPages.StandardSetController(new List<Account>{new Account()});
   String label = rows.getListViewOptions()[0].getLabel();
   insert new Account(Name=label);
   return label;
  }
 }`)
	s.Org.Objects["Account"] = testOrg().Objects["Account"]
	addPageListView(t, s)
	store, path := storeMetadataTestOrg(t, *s.Org)
	s.Store = store
	responses := postVisualforceRemotingWithViewState(t, s, `[{"action":"AjaxController","method":"save","data":[],"type":"rpc","tid":1},{"action":"AjaxController","method":"save","data":[],"type":"rpc","tid":2}]`)
	if len(responses) != 2 || responses[0].Result != "Project view" || responses[1].Result != "Project view" {
		t.Fatalf("remoting edits failed: %+v", responses)
	}
	disk, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(disk.Objects["ListView"].Records) != 0 || len(disk.Objects["Account"].Records) != 2 {
		t.Error("expected only the two account edits on disk")
	}
	for _, row := range disk.Objects["Account"].Records {
		if row.Fields["Name"].String != "Project view" {
			t.Error("saved the wrong view label")
		}
	}
}

func TestProjectViewsInQueuedWork(t *testing.T) {
	const controller = `@RestResource(urlMapping='/viewjobs/*')
 global class AsyncCtrl {
  @HttpGet global static String submit() {
   System.enqueueJob(new Work('first'));
   System.enqueueJob(new Work('second'));
   return 'queued';
  }
  @AuraEnabled public static String enqueue() { return submit(); }
  @RemoteAction public static String scheduleWork() { return submit(); }
  public class Work implements Queueable {
   String tag;
   public Work(String value) { tag = value; }
   public void execute(QueueableContext ctx) {
    Integer seen = [SELECT COUNT() FROM ListView WHERE DeveloperName = 'Local'];
    insert new Account(Name=tag, Description='views=' + seen);
   }
  }
 }`
	for _, route := range []string{"lightning", "wire", "REST", "Remoting"} {
		t.Run(route, func(t *testing.T) {
			host := newAsyncDrainHostWithController(t, "67.0", map[string]string{
				"pages/Remote.page":          `<apex:page controller="AsyncCtrl">ready</apex:page>`,
				"pages/Remote.page-meta.xml": `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><label>Remote</label></ApexPage>`,
			}, controller)
			s := host.handler
			configureVisualforceTestPrincipal(t, s)
			addPageListView(t, s)
			host.checkAsyncRestart(t, []string{"first:views=1", "second:views=1"}, "Queueable:Completed Queueable:Completed", func(store *storage.SQLiteStore) string {
				envelope := remotingEnvelopeWithViewState(t, s, `[{"action":"AsyncCtrl","method":"scheduleWork","data":[],"type":"rpc","tid":1}]`)
				switch route {
				case "Remoting":
					rows := postVisualforceRemoting(t, s, envelope)
					if len(rows) != 1 || !rows[0].Status || rows[0].Result != "queued" {
						t.Fatalf("remoting submission = %+v", rows)
					}
				case "REST":
					rec := neighborHTTPRequest(s, http.MethodGet, "/services/apexrest/viewjobs/", "", "")
					if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"queued"` {
						t.Fatalf("REST submission = %s", rec.Body.String())
					}
				default:
					if result := host.call(t, route, "enqueue", map[string]any{}, false); result.Error != nil || result.Data != "queued" {
						t.Fatalf("Lightning submission = %+v", result)
					}
				}
				disk, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				if len(disk.Objects["ListView"].Records) != 0 || len(s.Org.Objects["ListView"].Records) != 0 {
					t.Error("queued work published project views")
				}
				return ""
			})
		})
	}
}
