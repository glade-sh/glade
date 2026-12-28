package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Apex REST and Visualforce remoting reach Apex through VM.CallStatic. Work
// queued by the call runs after its transaction commits, as on the Lightning
// action route: an after-commit platform event's Apex trigger sees the
// caller's DML, and a Queueable runs in its own transaction.
const apexCallAsyncResource = `@RestResource(urlMapping='/asyncsignals/*')
global class AsyncSignalResource {
    @HttpPost global static String publish() { return AsyncCtrl.pubEvent('r'); }
    @HttpPut global static String enqueue() { return AsyncCtrl.enqQueueable('r'); }
    @HttpPatch global static Integer submitFuture() {
        AsyncCtrl.enqFuture('r');
        return [SELECT count() FROM Account WHERE Name = 'F-r'];
    }
    @HttpDelete global static String enqueueFailure() { return AsyncCtrl.enqQueueableFail('r'); }
    @HttpGet global static String siblings() {
        if (RestContext.request.requestURI.endsWith('/future-finalizer-failure')) {
            enqueueFromFuture();
            return 'ret';
        }
        System.enqueueJob(new AsyncCtrl.Q('throw', true, false));
        System.enqueueJob(new AsyncCtrl.Q('ok', false, false));
        System.enqueueJob(new AsyncCtrl.Q('chain', false, true));
        AsyncCtrl.fut('later');
        return 'ret';
    }
    @future static void enqueueFromFuture() { System.enqueueJob(new FailingFinalizer()); }
    class FailingFinalizer implements Queueable, Finalizer {
        public void execute(QueueableContext ctx) {
            insert new Account(Name='Q-finalizer', Description='body');
            System.attachFinalizer(this);
        }
        public void execute(FinalizerContext ctx) {
            insert new Account(Name='F-finalizer');
            throw new IllegalArgumentException('finalizer failed');
        }
    }
}`

const apexCallAsyncRemoting = `public class AsyncRemote {
    @RemoteAction public static String publish(String tag) { return AsyncCtrl.pubEvent(tag); }
    @RemoteAction public static String enqueue(String tag) { return AsyncCtrl.enqQueueable(tag); }
    @RemoteAction public static String write(String tag) { return AsyncCtrl.noAsync(tag); }
    @RemoteAction public static String enqueueFuture(String tag) { return AsyncCtrl.enqFuture(tag); }
    @RemoteAction public static Receipt receipt() { return new Receipt(); }
    @RemoteAction public static List<AsyncApexJob> jobAtSubmission() {
        Id jobId = System.enqueueJob(new AsyncCtrl.Q('snapshot', false, false));
        return [SELECT Status FROM AsyncApexJob WHERE Id = :jobId];
    }
    public class Receipt {
        public String value {
            get {
                insert new Account(Name='Receipt', Description='getter');
                return 'saved';
            }
        }
    }
    @RemoteAction public static String siblings() {
        AsyncCtrl.enqQueueable('first');
        AsyncCtrl.enqQueueable('rejected');
        return AsyncCtrl.enqQueueable('last');
    }
}`

func newApexCallAsyncHost(t *testing.T, api string) asyncDrainHost {
	t.Helper()
	meta := func(kind string) string {
		return fmt.Sprintf(`<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></%s>`, kind, api, kind)
	}
	host := newAsyncDrainHostWithFiles(t, api, map[string]string{
		"classes/AsyncSignalResource.cls":          apexCallAsyncResource,
		"classes/AsyncSignalResource.cls-meta.xml": meta("ApexClass"),
		"classes/AsyncRemote.cls":                  apexCallAsyncRemoting,
		"classes/AsyncRemote.cls-meta.xml":         meta("ApexClass"),
		"pages/Remote.page":                        `<apex:page controller="AsyncRemote"></apex:page>`,
		"pages/Remote.page-meta.xml":               `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Remote</label></ApexPage>`,
	})
	configureVisualforceTestPrincipal(t, host.handler)
	return host
}

func TestApexCallRoutesDrainCommittedAsyncWork(t *testing.T) {
	cases := []struct {
		name, httpMethod, remoteMethod string
		want                           []string
	}{
		{"after-commit event trigger", http.MethodPost, "publish", []string{"D-r:action", "E-r:seesAction=1"}},
		{"queueable", http.MethodPut, "enqueue", []string{"D-r:action", "Q-r:seesAction=1"}},
	}
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range cases {
			t.Run(api+"/apexrest/"+tc.name, func(t *testing.T) {
				host := newApexCallAsyncHost(t, api)
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(tc.httpMethod, "/services/apexrest/asyncsignals/1", strings.NewReader(`{}`)))
				if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"ret"` {
					t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
				}
				if !equalRows(host.accounts(), tc.want...) {
					t.Fatalf("committed accounts = %v, want %v", host.accounts(), tc.want)
				}
			})
			t.Run(api+"/remoting/"+tc.name, func(t *testing.T) {
				host := newApexCallAsyncHost(t, api)
				responses := postVisualforceRemotingWithViewState(t, host.handler,
					`[{"action":"AsyncRemote","method":"`+tc.remoteMethod+`","data":["r"],"type":"rpc","tid":1}]`)
				if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
					t.Fatalf("responses = %#v", responses)
				}
				if !equalRows(host.accounts(), tc.want...) {
					t.Fatalf("committed accounts = %v, want %v", host.accounts(), tc.want)
				}
			})
		}
	}
}

// A callback failure rolls back only its own transaction. The caller's
// response and committed DML are unchanged.
func TestApexCallRoutesIsolateFailedAsyncCallback(t *testing.T) {
	const resource = `@RestResource(urlMapping='/asyncfail/*')
global class AsyncFailResource {
    @HttpPost global static String fail() { return AsyncCtrl.enqQueueableFail('r'); }
}`
	host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
		"classes/AsyncFailResource.cls":          resource,
		"classes/AsyncFailResource.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
	})
	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/asyncfail/1", strings.NewReader(`{}`)))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"ret"` {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	if want := []string{"D-r:action"}; !equalRows(host.accounts(), want...) {
		t.Fatalf("committed accounts = %v, want %v", host.accounts(), want)
	}
}

type asyncSaveFunc func(storage.OrgState) error

func (save asyncSaveFunc) Save(org storage.OrgState) error { return save(org) }

func TestApexRestAsyncWritesSurviveRestart(t *testing.T) {
	const q = "Queueable:Completed"
	const f = "Future:Completed"
	const failed = "Queueable:Failed"
	const siblings = "F-later:seesAction=0 Q-chain:seesAction=0 Q-chainc:seesAction=0 Q-ok:seesAction=0"
	for _, tc := range []struct {
		name, method, response, accounts, jobs, rejectAccount string
	}{
		{"after-commit subscriber", http.MethodPost, `"ret"`, "D-r:action E-r:seesAction=1", "", ""},
		{"queueable", http.MethodPut, `"ret"`, "D-r:action Q-r:seesAction=1", q, ""},
		{"future", http.MethodPatch, "0", "D-r:action F-r:seesAction=1", f, ""},
		{"future finalizer failure", http.MethodGet, `"ret"`, "Q-finalizer:body", f + " " + q, ""},
		{"failed queueable", http.MethodDelete, `"ret"`, "D-r:action", failed, ""},
		{"siblings", http.MethodGet, `"ret"`, siblings, strings.Join([]string{failed, q, q, f, q}, " "), ""},
		{"uncommittable queueable", http.MethodGet, `"ret"`, "F-later:seesAction=0 Q-ok:seesAction=0", strings.Join([]string{failed, q, failed, f}, " "), "Q-chain"},
		{"uncommittable future", http.MethodGet, `"ret"`, "Q-chain:seesAction=0 Q-chainc:seesAction=0 Q-ok:seesAction=0", strings.Join([]string{failed, q, q, "Future:Failed", q}, " "), "F-later"},
	} {
		run := func(t *testing.T, rejectSecond bool) {
			t.Helper()
			host := newApexCallAsyncHost(t, "67.0")
			host.checkAsyncRestart(t, strings.Fields(tc.accounts), tc.jobs, func(store *storage.SQLiteStore) string {
				if rejectSecond || tc.rejectAccount != "" {
					saves := 0
					host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
						saves++
						if rejectSecond && saves == 2 {
							return fmt.Errorf("transient save failure")
						}
						for _, record := range org.Objects["Account"].Records {
							if record.Fields["Name"].String == tc.rejectAccount && tc.rejectAccount != "" {
								return fmt.Errorf("rejected Account %s", tc.rejectAccount)
							}
						}
						return store.Save(org)
					})
				}
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(tc.method, "/services/apexrest/asyncsignals/"+strings.ReplaceAll(tc.name, " ", "-"), nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("submit status = %d body = %s", rec.Code, rec.Body.String())
				}
				if got := strings.TrimSpace(rec.Body.String()); got != tc.response {
					t.Errorf("submit response = %s, want %s", got, tc.response)
				}
				return ""
			})
		}
		t.Run(tc.name, func(t *testing.T) { run(t, false) })
		if tc.rejectAccount == "" {
			t.Run(tc.name+"/second save rejected", func(t *testing.T) { run(t, true) })
		}
	}
}

// The Queueable action/callback split is captured in
// testdata/visualforce_remoting_async_drain/org.tsv (success rows).
// Losing a SQLite save acknowledgement is a local store fault.
func TestApexRestLostCallbackAcknowledgementAfterRemoting(t *testing.T) {
	host := newApexCallAsyncHost(t, "68.0")
	const jobs = "Queueable:Completed Queueable:Completed"
	want := []string{"D-before:action", "D-r:action", "Q-before:seesAction=1", "Q-r:seesAction=1"}
	host.checkAsyncRestart(t, want, jobs, func(store *storage.SQLiteStore) string {
		responses := postVisualforceRemotingWithViewState(t, host.handler,
			`[{"action":"AsyncRemote","method":"enqueue","data":["before"],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
			t.Fatalf("remoting response = %#v", responses)
		}
		saved, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		var accounts, jobStates []string
		for _, account := range saved.Objects["Account"].Records {
			accounts = append(accounts, account.Fields["Name"].String+":"+account.Fields["Description"].String)
		}
		for _, job := range saved.Objects["AsyncApexJob"].Records {
			jobStates = append(jobStates, job.Fields["JobType"].String+":"+job.Fields["Status"].String)
		}
		slices.Sort(accounts)
		if !equalRows(accounts, "D-before:action", "Q-before:seesAction=1") || !equalRows(jobStates, "Queueable:Completed") {
			t.Errorf("SQLite before Apex REST has accounts %v and jobs %v, want D-before:action Q-before:seesAction=1 and Queueable:Completed", accounts, jobStates)
		}

		var lostReply bool
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			if err := store.Save(org); err != nil {
				return err
			}
			for _, account := range org.Objects["Account"].Records {
				if !lostReply && account.Fields["Name"].String == "Q-r" {
					lostReply = true
					return fmt.Errorf("reply lost after Apex REST callback commit")
				}
			}
			return nil
		})
		rec := httptest.NewRecorder()
		host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/services/apexrest/asyncsignals/1", nil))
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"ret"` {
			t.Fatalf("Apex REST response = %d %s", rec.Code, rec.Body.String())
		}
		if !lostReply {
			t.Error("Apex REST callback commit acknowledgement was never lost")
		}
		return ""
	})
}

func (host asyncDrainHost) checkAsyncRestart(t *testing.T, wantAccounts []string, wantJobs string, submit func(*storage.SQLiteStore) string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "glade.db")
	openStore := func(t *testing.T) *storage.SQLiteStore {
		t.Helper()
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	store := openStore(t)
	storage.EnsureStandardObject(host.org, "AsyncApexJob")
	if err := store.Save(*host.org); err != nil {
		t.Fatal(err)
	}
	host.handler.Store = store
	jobID := submit(store)
	check := func(t *testing.T, handler *Server) {
		t.Helper()
		queryPairs := func(first, second, object, order string) []string {
			rows := neighborRESTQueryRows(t, handler, serverTestDataPath, "query", "SELECT "+first+", "+second+" FROM "+object+" ORDER BY "+order)
			var pairs []string
			for _, row := range rows {
				pairs = append(pairs, fmt.Sprintf("%s:%s", row[first], row[second]))
			}
			return pairs
		}
		if got := queryPairs("Name", "Description", "Account", "Name"); !slices.Equal(got, wantAccounts) {
			t.Errorf("accounts = %v, want %v", got, wantAccounts)
		}
		if got := queryPairs("JobType", "Status", "AsyncApexJob", "Id"); !slices.Equal(got, strings.Fields(wantJobs)) {
			t.Errorf("jobs = %v, want %s", got, wantJobs)
		}
		if jobID != "" {
			rows := neighborRESTQueryRows(t, handler, serverTestDataPath, "query",
				fmt.Sprintf("SELECT JobType, Status FROM AsyncApexJob WHERE Id = '%s'", jobID))
			jobType, status, _ := strings.Cut(wantJobs, ":")
			if len(rows) != 1 || rows[0]["JobType"] != jobType || rows[0]["Status"] != status {
				t.Errorf("returned job = %v, want %s", rows, wantJobs)
			}
		}
	}
	checkStored := func(t *testing.T, db *storage.SQLiteStore) {
		t.Helper()
		org, err := db.Load()
		if err != nil {
			t.Fatal(err)
		}
		check(t, NewWithStore(&org, db))
	}
	t.Run("later request", func(t *testing.T) {
		check(t, host.handler)
		checkStored(t, store)
	})
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	t.Run("after restart", func(t *testing.T) { checkStored(t, openStore(t)) })
}

func newApexRestAsyncStore(t *testing.T, host asyncDrainHost, rejectAccount string, rejectSecond bool) (*storage.SQLiteStore, func(*testing.T) *storage.SQLiteStore) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "glade.db")
	openStore := func(t *testing.T) *storage.SQLiteStore {
		t.Helper()
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	store := openStore(t)
	storage.EnsureStandardObject(host.org, "AsyncApexJob")
	if err := store.Save(*host.org); err != nil {
		t.Fatal(err)
	}
	host.handler.Store = store
	if rejectSecond || rejectAccount != "" {
		saves := 0
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			saves++
			if rejectSecond && saves == 2 {
				return fmt.Errorf("transient save failure")
			}
			for _, record := range org.Objects["Account"].Records {
				if record.Fields["Name"].String == rejectAccount && rejectAccount != "" {
					return fmt.Errorf("rejected Account %s", rejectAccount)
				}
			}
			return store.Save(org)
		})
	}
	return store, openStore
}

func TestApexRestImmediateEventWritesSurviveRestart(t *testing.T) {
	const route = "/services/apexrest/async-immediate/"
	const resource = `@RestResource(urlMapping='/async-immediate/*')
global class AsyncImmediateResource {
    public class Publisher implements Queueable {
        public void execute(QueueableContext context) {
            insert new Account(Name = 'Pub');
            EventBus.publish(new ImmediateSignal__e());
        }
    }
    @HttpPost global static String enqueue() {
        System.enqueueJob(new Publisher());
        return 'queued';
    }
    @HttpPut global static String followup() {
        insert new Account(Name = 'Next');
        return 'saved';
    }
}`
	const trigger = `trigger ImmediateSignalTrigger on ImmediateSignal__e (after insert) {
    insert new Account(Name = 'Sub');
}`
	for _, tc := range []struct {
		name, rejectAccount, status string
		accounts                    []string
	}{
		{name: "save accepted", status: "Completed", accounts: []string{"Pub", "Sub"}},
		// Local contract: a rejected transaction cannot undo the other one.
		{name: "subscriber save rejected", rejectAccount: "Sub", status: "Completed", accounts: []string{"Pub"}},
		{name: "publisher save rejected", rejectAccount: "Pub", status: "Failed", accounts: []string{"Sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
				"classes/AsyncImmediateResource.cls":                            resource,
				"classes/AsyncImmediateResource.cls-meta.xml":                   `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
				"triggers/ImmediateSignalTrigger.trigger":                       trigger,
				"triggers/ImmediateSignalTrigger.trigger-meta.xml":              `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`,
				"objects/ImmediateSignal__e/ImmediateSignal__e.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Immediate Signal</label><pluralLabel>Immediate Signals</pluralLabel><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`,
			})
			_, openStore := newApexRestAsyncStore(t, host, tc.rejectAccount, false)
			call := func(method, want string) {
				t.Helper()
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(method, route, nil))
				if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
					t.Fatalf("%s status = %d body = %s, want 200 and %s", method, rec.Code, rec.Body.String(), want)
				}
			}
			check := func(t *testing.T, handler *Server, wantAccounts []string) {
				t.Helper()
				accounts := neighborRESTQueryRows(t, handler, serverTestDataPath, "query", "SELECT Name FROM Account ORDER BY Name")
				var names []string
				for _, row := range accounts {
					names = append(names, fmt.Sprint(row["Name"]))
				}
				if !equalRows(names, wantAccounts...) {
					t.Errorf("accounts = %v, want %v", names, wantAccounts)
				}
				jobs := neighborRESTQueryRows(t, handler, serverTestDataPath, "query", "SELECT JobType, Status, ExtendedStatus FROM AsyncApexJob")
				if len(jobs) != 1 {
					t.Fatalf("job count = %d, want 1", len(jobs))
				}
				job := jobs[0]
				if job["JobType"] != "Queueable" || job["Status"] != tc.status {
					t.Errorf("job = %v:%v, want Queueable:%s", job["JobType"], job["Status"], tc.status)
				}
				if tc.status == "Failed" {
					if want := "rejected Account " + tc.rejectAccount; job["ExtendedStatus"] != want {
						t.Errorf("job error = %v, want %q", job["ExtendedStatus"], want)
					}
				}
			}
			checkLiveAndDisk := func(t *testing.T, wantAccounts []string) {
				t.Helper()
				t.Run("later request", func(t *testing.T) { check(t, host.handler, wantAccounts) })
				t.Run("fresh SQLite load", func(t *testing.T) {
					reopened := openStore(t)
					saved, err := reopened.Load()
					if err != nil {
						t.Fatal(err)
					}
					if tc.rejectAccount != "" && !orgStateEqual(*host.org, saved) {
						t.Error("live org differs from the SQLite load")
					}
					check(t, NewWithStore(&saved, reopened), wantAccounts)
				})
			}

			call(http.MethodPost, `"queued"`)
			checkLiveAndDisk(t, tc.accounts)
			if tc.rejectAccount != "" {
				call(http.MethodPut, `"saved"`)
				t.Run("next write", func(t *testing.T) { checkLiveAndDisk(t, append([]string{"Next"}, tc.accounts...)) })
			}
		})
	}
}

func TestRejectedPublisherKeepsSubscriberJob(t *testing.T) {
	for _, route := range []string{"rest", "remoting"} {
		t.Run(route, func(t *testing.T) {
			host := newAsyncDrainHostWithTrigger(t, "68.0", map[string]string{
				"classes/AsyncSignalResource.cls":          apexCallAsyncResource,
				"classes/AsyncSignalResource.cls-meta.xml": `<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`,
				"classes/AsyncRemote.cls":                  apexCallAsyncRemoting,
				"classes/AsyncRemote.cls-meta.xml":         `<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>`,
				"pages/Remote.page":                        `<apex:page controller="AsyncRemote"></apex:page>`,
				"pages/Remote.page-meta.xml":               `<ApexPage><apiVersion>68.0</apiVersion><label>Remote</label></ApexPage>`,
			}, asyncDrainController, `trigger AsyncEvtTrg on AsyncEvt__e (after insert) {
				insert new Account(Name='Subscriber', Description='saved');
				System.enqueueJob(new AsyncCtrl.Q('child', false, false));
			}`)
			configureVisualforceTestPrincipal(t, host.handler)
			event := host.org.Objects["AsyncEvt__e"]
			event.Definition.Metadata = map[string]string{"publishBehavior": "PublishImmediately"}
			host.org.Objects["AsyncEvt__e"] = event
			host.checkAsyncRestart(t, []string{"Q-child:seesAction=0", "Subscriber:saved"}, "Queueable:Completed", func(store *storage.SQLiteStore) string {
				host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
					for _, record := range org.Objects["Account"].Records {
						if record.Fields["Name"].String == "D-r" {
							return fmt.Errorf("rejected publisher")
						}
					}
					return store.Save(org)
				})
				if route == "rest" {
					rec := httptest.NewRecorder()
					host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/asyncsignals/1", nil))
					if rec.Code == http.StatusOK || !strings.Contains(rec.Body.String(), "rejected publisher") {
						t.Errorf("response = %d %s", rec.Code, rec.Body.String())
					}
				} else {
					got := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"AsyncRemote","method":"publish","data":["r"],"type":"rpc","tid":1}]`)
					if len(got) != 1 || got[0].Status || got[0].Message != "rejected publisher" {
						t.Errorf("response = %#v", got)
					}
				}
				return ""
			})
		})
	}
}
