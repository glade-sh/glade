package server

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSubscriberSaveAcrossActions(t *testing.T) {
	const trigger = `trigger AsyncEvtTrg on AsyncEvt__e (after insert) {
   insert new Account(Name='Subscriber', Description='saved');
   System.enqueueJob(new AsyncCtrl.Q('child', false, false));
 }`
	for _, route := range []string{"Tooling", "SOAP", "lightning", "wire"} {
		for _, reject := range []string{"D-r", "Subscriber", "Q-child", ""} {
			t.Run(route+"/"+reject, func(t *testing.T) {
				host := newAsyncDrainHostWithTrigger(t, "68.0", nil, asyncDrainController, trigger)
				event := host.org.Objects["AsyncEvt__e"]
				event.Definition.Metadata = map[string]string{"publishBehavior": "PublishImmediately"}
				host.org.Objects["AsyncEvt__e"] = event
				accounts := []string{"D-r:action", "Q-child:seesAction=0", "Subscriber:saved"}
				jobs := "Queueable:Completed"
				switch reject {
				case "D-r":
					accounts = accounts[1:]
				case "Subscriber":
					accounts = accounts[:1]
					jobs = ""
				case "Q-child":
					accounts = []string{accounts[0], accounts[2]}
					jobs = "Queueable:Failed"
				}
				host.checkAsyncRestart(t, accounts, jobs, func(store *storage.SQLiteStore) string {
					host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
						for _, a := range org.Objects["Account"].Records {
							if a.Fields["Name"].String == reject {
								return fmt.Errorf("refused %s", reject)
							}
						}
						return store.Save(org)
					})
					const source = `insert new Account(Name='D-r', Description='action'); EventBus.publish(new AsyncEvt__e(Tag__c='r'));`
					var failed bool
					switch route {
					case "Tooling":
						query := url.Values{"anonymousBody": {source}}
						rec := neighborHTTPRequest(host.handler, http.MethodGet, "/services/data/v68.0/tooling/executeAnonymous?"+query.Encode(), "", "")
						failed = rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"success":true`)
					case "SOAP":
						rec := neighborHTTPRequest(host.handler, http.MethodPost, strings.Replace(soapApexTestPath, "65.0", "68.0", 1), "text/xml", "<Envelope><Body><executeAnonymous><String>"+source+"</String></executeAnonymous></Body></Envelope>")
						failed = rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<success>true</success>")
					default:
						failed = host.call(t, route, "pubEvent", map[string]any{"tag": "r"}, false).Error != nil
					}
					if failed != (reject == "D-r") {
						t.Errorf("action failed = %t, refused %q", failed, reject)
					}
					return ""
				})
			})
		}
	}
}

func TestRejectedPublisherFlowDelivery(t *testing.T) {
	for _, behavior := range []string{"PublishImmediately", "PublishAfterCommit"} {
		t.Run(behavior, func(t *testing.T) {
			host := newApexCallAsyncHost(t, "68.0")
			host.handler.runtime.Triggers = nil
			event := host.org.Objects["AsyncEvt__e"]
			event.Definition.Metadata = map[string]string{"publishBehavior": behavior}
			create := storage.FlowRecordCreate{Name: "Write", ObjectName: "Account", InputAssignments: []storage.WorkflowFieldUpdate{
				{Field: "Name", SourceField: "Tag__c"}, {Field: "Description", SourceField: "Tag__c"},
			}}
			event.Definition.FlowRules = []storage.FlowRule{{Name: "RecordSignal", Active: true, TriggerType: "PlatformEvent", Steps: []storage.FlowStep{{Kind: "recordCreate", RecordCreate: create}}}}
			host.org.Objects["AsyncEvt__e"] = event
			var accounts []string
			if behavior == "PublishImmediately" {
				accounts = []string{"r:r"}
			}
			host.checkAsyncRestart(t, accounts, "", func(store *storage.SQLiteStore) string {
				host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
					for _, a := range org.Objects["Account"].Records {
						if a.Fields["Name"].String == "D-r" {
							return fmt.Errorf("refused publisher")
						}
					}
					return store.Save(org)
				})
				rec := neighborHTTPRequest(host.handler, http.MethodPost, "/services/apexrest/asyncsignals/1", "", "")
				if rec.Code == http.StatusOK || !strings.Contains(rec.Body.String(), "refused publisher") {
					t.Errorf("publisher HTTP %d", rec.Code)
				}
				return ""
			})
		})
	}
}

func TestCallbackViewSnapshot(t *testing.T) {
	host := newAsyncDrainHostWithController(t, "68.0", nil, `@RestResource(urlMapping='/viewjobs/*')
 global class AsyncCtrl implements Queueable {
  @HttpGet global static Integer submit() {
   System.enqueueJob(new AsyncCtrl());
   System.enqueueJob(new AsyncCtrl());
   return [SELECT COUNT() FROM ListView WHERE DeveloperName='Local'];
  }
  public void execute(QueueableContext ctx) {
   Integer seen = [SELECT COUNT() FROM ListView WHERE DeveloperName='Local'];
   insert new Account(Name='Worker', Description='views=' + seen);
  }
 }`)
	s := host.handler
	view := addPageListView(t, s)
	host.checkAsyncRestart(t, []string{"Worker:views=1", "Worker:views=1"}, "Queueable:Completed Queueable:Completed", func(store *storage.SQLiteStore) string {
		removed := false
		s.Store = asyncSaveFunc(func(org storage.OrgState) error {
			if !removed {
				if err := os.Remove(view); err != nil {
					t.Fatal(err)
				}
				removed = true
			}
			if len(org.Objects["ListView"].Records) != 0 {
				t.Error("saved project views")
			}
			return store.Save(org)
		})
		rec := neighborHTTPRequest(s, http.MethodGet, "/services/apexrest/viewjobs/", "", "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "1" {
			t.Errorf("view count: HTTP %d %s", rec.Code, rec.Body.String())
		}
		return ""
	})
}

func BenchmarkCallbackListViews(b *testing.B) {
	dir := filepath.Join(b.TempDir(), "Account", "listViews")
	if err := os.MkdirAll(dir, 0755); err != nil {
		b.Fatal(err)
	}
	org := testOrg()
	s := New(&org)
	for i := 0; i < 500; i++ {
		name := fmt.Sprintf("View%d", i)
		path := filepath.Join(dir, name+".listView-meta.xml")
		if err := os.WriteFile(path, []byte("<ListView><fullName>"+name+"</fullName></ListView>"), 0600); err != nil {
			b.Fatal(err)
		}
		s.Source.Project.ListViewFiles = append(s.Source.Project.ListViewFiles, path)
	}
	b.ReportAllocs()
	for b.Loop() {
		machine := vm.New(nil)
		working := org.CloneCopyOnWrite()
		machine.SetOrg(&working)
		call := &apexAction{server: s, machine: machine}
		for i := 0; i < 100; i++ {
			restore := call.stageCallbackMetadata()
			if len(working.Objects["ListView"].Records) != 500 {
				b.Fatal("views missing")
			}
			restore()
			working.Replace(org.CloneCopyOnWrite())
		}
	}
}

// A lookup to a publisher's new row can commit only with that row.
func TestSubscriberLookupRollback(t *testing.T) {
	const trigger = `trigger AsyncEvtTrg on AsyncEvt__e (after insert) {
   insert new Contact(LastName='Dependent',AccountId=Trigger.new[0].Tag__c);
   System.enqueueJob(new AsyncCtrl.Q('child',false,false));
 }`
	const action = `Account a = new Account(Name='parent'); insert a;
 EventBus.publish(new AsyncEvt__e(Tag__c=a.Id));`
	for _, mode := range []string{"rollback", "throw", "accepted"} {
		t.Run(mode, func(t *testing.T) {
			source := "Savepoint sp=Database.setSavepoint();" + action
			switch mode {
			case "rollback":
				source += "Database.rollback(sp);"
			case "throw":
				source += "throw new IllegalArgumentException('rejected');"
			}
			controller := strings.Replace(asyncDrainController, "act(tag); EventBus.publish(new AsyncEvt__e(Tag__c = tag));", source, 1)
			host := newAsyncDrainHostWithTrigger(t, "68.0", nil, controller, trigger)
			event := host.org.Objects["AsyncEvt__e"]
			event.Definition.Metadata = map[string]string{"publishBehavior": "PublishImmediately"}
			host.org.Objects["AsyncEvt__e"] = event
			storage.EnsureStandardObject(host.org, "Contact")
			storage.EnsureStandardObject(host.org, "AsyncApexJob")
			store, path := storeMetadataTestOrg(t, *host.org)
			host.handler.Store = store
			out := host.call(t, "lightning", "pubEvent", map[string]any{"tag": "r"}, false)
			if (out.Error != nil) != (mode == "throw") {
				t.Fatalf("action error = %v", out.Error)
			}
			disk, err := storage.LoadSQLite(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, org := range []*storage.OrgState{host.org, &disk} {
				want := 0
				if mode == "accepted" {
					want = 1
				}
				if len(org.Objects["Contact"].Records) != want || len(org.Objects["AsyncApexJob"].Records) != want || len(org.Objects["Account"].Records) != 2*want {
					t.Errorf("contacts, jobs, accounts = %d %d %d", len(org.Objects["Contact"].Records), len(org.Objects["AsyncApexJob"].Records), len(org.Objects["Account"].Records))
				}
			}
		})
	}
}
