package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

// liveDiskRemote writes from Visualforce remoting and Apex REST. The delta
// save after each call uses the live org as its baseline, so any state the
// live org holds that SQLite lacks is never written by a later save and is
// lost at restart (review of a111e65498: "delta save after drain omits
// earlier in-memory edits").
const liveDiskRemote = `public class LiveDisk {
    @RemoteAction public static String ping() { return 'pong'; }
    @RemoteAction public static String write(String tag) { return AsyncCtrl.noAsync(tag); }
    @RemoteAction public static String writeThenThrow(String tag) {
        AsyncCtrl.noAsync(tag);
        throw new IllegalArgumentException('boom');
    }
    @RemoteAction public static void writeThenThrowWithWork(String tag) {
        send(tag);
        AsyncCtrl.allThenPlain(tag);
    }
    @RemoteAction public static void send(String tag) {
        Messaging.SingleEmailMessage mail = new Messaging.SingleEmailMessage();
        mail.setToAddresses(new List<String>{'test@example.invalid'});
        mail.setSubject(tag);
        mail.setPlainTextBody('message');
        Messaging.sendEmail(new List<Messaging.SingleEmailMessage>{mail});
    }
    @RemoteAction public static void writeThenThrowWithFuture(String tag) {
        removeLater(tag);
        throw new IllegalArgumentException('rejected');
    }
    @future public static void removeLater(String tag) { remove(tag); }
    @RemoteAction public static String rename(String fromTag, String toTag) {
        Account a = [SELECT Id FROM Account WHERE Name = :('D-' + fromTag)];
        a.Name = 'D-' + toTag;
        update a;
        return 'ret';
    }
    @RemoteAction public static String openCase(String tag) {
        insert new Case(Subject = 'NATIVE_CASE_SHARE_PROBE', Description = tag);
        return 'ret';
    }
    @RemoteAction public static String remove(String tag) {
        delete [SELECT Id FROM Account WHERE Name = :('D-' + tag)];
        return 'left=' + [SELECT count() FROM Account WHERE Name = :('D-' + tag)];
    }
}`

const liveDiskResource = `@RestResource(urlMapping='/livedisk/*')
global class LiveDiskResource {
    @HttpDelete global static void publish() { LiveDisk.writeThenThrowWithWork('rest'); }
    @HttpPatch global static String submitFuture() { return AsyncCtrl.enqFuture('rest'); }
    @HttpPost global static String openCases() {
        insert new Case(Subject = 'NATIVE_CASE_SHARE_PROBE', Description = 'rest');
        caseLater();
        return 'ret';
    }
    @future static void caseLater() {
        insert new Case(Subject = 'NATIVE_CASE_SHARE_PROBE', Description = 'future');
    }
}`

const liveDiskPostController = `public class LiveDiskPost {
    public String mode { get; set; }
    public PageReference start() { mode = 'failed'; return go(); }
    public PageReference go() {
        insert new Account(Name = 'P-' + mode, Description = 'postback');
        if (mode == 'queued') { System.enqueueJob(new AsyncCtrl.Q('post', false, false)); }
        if (mode == 'failed') { LiveDisk.writeThenThrowWithWork('failed'); }
        return null;
    }
}`

func newLiveDiskHost(t *testing.T) (asyncDrainHost, func() *storage.SQLiteStore, func() *storage.SQLiteStore) {
	t.Helper()
	return liveDiskHostWithEvent(t, asyncDrainController, asyncDrainTrigger)
}

func liveDiskHostWithEvent(t *testing.T, controller, trigger string) (asyncDrainHost, func() *storage.SQLiteStore, func() *storage.SQLiteStore) {
	t.Helper()
	const api = "67.0"
	meta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`
	host := newAsyncDrainHostWithTrigger(t, api, map[string]string{
		"classes/LiveDisk.cls":                  liveDiskRemote,
		"classes/LiveDisk.cls-meta.xml":         meta,
		"classes/LiveDiskResource.cls":          liveDiskResource,
		"classes/LiveDiskResource.cls-meta.xml": meta,
		"pages/Remote.page":                     `<apex:page controller="LiveDisk"></apex:page>`,
		"classes/LiveDiskPost.cls":              liveDiskPostController,
		"classes/LiveDiskPost.cls-meta.xml":     meta,
		"pages/Start.page":                      `<apex:page controller="LiveDiskPost" action="{!start}"></apex:page>`,
		"pages/Start.page-meta.xml":             `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Start</label></ApexPage>`,
		"pages/Post.page":                       `<apex:page controller="LiveDiskPost"><apex:form id="f1"><apex:inputText value="{!mode}" id="i1"/><apex:commandButton value="Go" action="{!go}" id="btn"/></apex:form></apex:page>`,
		"pages/Post.page-meta.xml":              `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Post</label></ApexPage>`,
		"pages/Remote.page-meta.xml":            `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Remote</label></ApexPage>`,
	}, controller, trigger)
	configureVisualforceTestPrincipal(t, host.handler)
	path := filepath.Join(t.TempDir(), "glade.db")
	open := func() *storage.SQLiteStore {
		t.Helper()
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	store := open()
	storage.EnsureStandardObject(host.org, "AsyncApexJob")
	// The Case criteria rule of the case_phase capture project
	// (apextest/testdata/conformance/case_phase/project, sharingRules/Case):
	// Read access for the CasePhaseReaders public group on a Subject match.
	for _, object := range []string{"Group", "Case", "CaseShare"} {
		storage.EnsureStandardObject(host.org, object)
	}
	storage.EnsureMutableObjectRecords(host.org, "Group")
	host.org.Objects["Group"].Records["00G000000000099"] = storage.Record{ID: "00G000000000099", Object: "Group", Fields: map[string]storage.Value{
		"DeveloperName": storage.StringValue("CasePhaseReaders"),
		"Type":          storage.StringValue("Regular"),
	}}
	cases := host.org.Objects["Case"]
	cases.Definition.CriteriaSharingRules = []storage.CriteriaSharingRule{{
		Name: "CasePhaseProbe", TargetGroup: "CasePhaseReaders", AccessLevel: "Read",
		Criteria: []storage.CriteriaSharingCondition{{Field: "Subject", Operation: "equals", Value: "NATIVE_CASE_SHARE_PROBE"}},
	}}
	host.org.Objects["Case"] = cases
	if err := store.Save(*host.org); err != nil {
		t.Fatal(err)
	}
	host.handler.Store = store
	current := func() *storage.SQLiteStore { return store }
	reopen := func() *storage.SQLiteStore {
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		store = open()
		return store
	}
	return host, current, reopen
}

// requireLiveMatchesDisk checks that the live org's Accounts are exactly
// what SQLite holds, and returns them.
func requireLiveMatchesDisk(t *testing.T, host asyncDrainHost, store *storage.SQLiteStore, step string) []string {
	t.Helper()
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	live := liveDiskAccounts(host.handler.Org)
	disk := liveDiskAccounts(&saved)
	if strings.Join(live, "|") != strings.Join(disk, "|") {
		t.Fatalf("%s: live Accounts %v, SQLite Accounts %v", step, live, disk)
	}
	return live
}

func liveDiskRemoting(t *testing.T, host asyncDrainHost, calls ...string) {
	t.Helper()
	var batch []string
	for i, call := range calls {
		method, args, _ := strings.Cut(call, ":")
		var data []string
		for _, arg := range strings.Split(args, ",") {
			data = append(data, fmt.Sprintf("%q", arg))
		}
		batch = append(batch, fmt.Sprintf(`{"action":"LiveDisk","method":%q,"data":[%s],"type":"rpc","tid":%d}`, method, strings.Join(data, ","), i+1))
	}
	responses := postVisualforceRemotingWithViewState(t, host.handler, "["+strings.Join(batch, ",")+"]")
	if len(responses) != len(calls) {
		t.Fatalf("remoting %v = %#v", calls, responses)
	}
	for i, call := range calls {
		wantOK := !strings.HasPrefix(call, "writeThenThrow")
		if responses[i].Status != wantOK {
			t.Fatalf("remoting %s status = %t (%#v), want %t", call, responses[i].Status, responses[i], wantOK)
		}
	}
}

// A remoting batch whose last invocation throws after writing must leave the
// live org and SQLite agreeing, and later delta saves (remoting update and
// delete, Apex REST future drain) must not lose or resurrect records.
func TestVisualforceRemotingTrailingExceptionKeepsLiveAndDiskAligned(t *testing.T) {
	host, current, reopen := newLiveDiskHost(t)

	liveDiskRemoting(t, host, "write:a", "writeThenThrow:b")
	afterBatch := requireLiveMatchesDisk(t, host, current(), "after trailing exception")

	liveDiskRemoting(t, host, "writeThenThrow:only")
	requireLiveMatchesDisk(t, host, current(), "after lone exception")

	if !equalRows(afterBatch, "D-a:action") {
		t.Fatalf("failed invocation committed: %v", afterBatch)
	}
	// Create the delete target in a successful transaction.
	liveDiskRemoting(t, host, "write:b")
	liveDiskRemoting(t, host, "rename:a,a2", "remove:b")
	requireLiveMatchesDisk(t, host, current(), "after update and delete")

	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/services/apexrest/livedisk/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Apex REST future status = %d body = %s", rec.Code, rec.Body.String())
	}
	final := requireLiveMatchesDisk(t, host, current(), "after Apex REST future")
	for _, row := range final {
		if strings.HasPrefix(row, "D-a:") || row == "D-b:action" {
			t.Errorf("record renamed or deleted after the exception batch is back: %v (after batch %v)", final, afterBatch)
		}
	}
	if !equalRows(filterRows(final, "D-a2:", "D-b:", "D-rest:", "F-rest:"), "D-a2:action", "D-b:action:deleted", "D-rest:action", "F-rest:seesAction=1") {
		t.Errorf("Accounts after Apex REST future = %v", final)
	}

	saved, err := reopen().Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := liveDiskAccounts(&saved); strings.Join(got, "|") != strings.Join(final, "|") {
		t.Errorf("Accounts after restart = %v, want %v", got, final)
	}
}

func TestVisualforceRemotingRejectedFutureKeepsSiblingWrite(t *testing.T) {
	host, _, reopen := newLiveDiskHost(t)
	liveDiskRemoting(t, host, "writeThenThrowWithFuture:alone")
	liveDiskRemoting(t, host, "writeThenThrowWithFuture:sibling", "write:sibling")

	store := reopen()
	if got := requireLiveMatchesDisk(t, host, store, "after rejected future"); !slices.Contains(got, "D-sibling:action") {
		t.Errorf("successful sibling's Account after restart = %v", got)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, job := range saved.Objects["AsyncApexJob"].Records {
		if job.Fields["JobType"].String == "Future" && job.Fields["Status"].String == "Queued" {
			t.Error("rejected remoting action left a queued future after restart")
		}
	}
}

// liveDiskAccounts lists Accounts as Name:Description, marking recycle bin
// rows, which keep their storage record after a delete.
func liveDiskAccounts(org *storage.OrgState) []string {
	var rows []string
	for _, record := range org.Objects["Account"].Records {
		row := record.Fields["Name"].String + ":" + record.Fields["Description"].String
		if record.System.IsDeleted {
			row += ":deleted"
		}
		rows = append(rows, row)
	}
	return sortedRows(rows)
}

func filterRows(rows []string, prefixes ...string) []string {
	var out []string
	for _, row := range rows {
		for _, prefix := range prefixes {
			if strings.HasPrefix(row, prefix) {
				out = append(out, row)
				break
			}
		}
	}
	return out
}

// requireCaseSharesAligned checks that every live Case matching the rule has
// one Rule CaseShare row, that live and SQLite hold the same share rows, and
// that no share Id is used twice.
func requireCaseSharesAligned(t *testing.T, host asyncDrainHost, store *storage.SQLiteStore, step string, wantCases ...string) {
	t.Helper()
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	shares := func(org *storage.OrgState) []string {
		descriptions := map[string]string{}
		for id, record := range org.Objects["Case"].Records {
			descriptions[string(id)[:15]] = record.Fields["Description"].String
		}
		var rows []string
		seen := map[string]bool{}
		for id, row := range org.Objects["CaseShare"].Records {
			if row.Fields["RowCause"].String != "Rule" {
				continue
			}
			short := string(id)[:15]
			if seen[short] {
				t.Errorf("%s: CaseShare Id %s used twice", step, short)
			}
			seen[short] = true
			caseID := row.Fields["CaseId"]
			parent := string(caseID.ID)
			if caseID.Kind == storage.ValueString {
				parent = caseID.String
			}
			if len(parent) > 15 {
				parent = parent[:15]
			}
			rows = append(rows, short+":"+descriptions[parent])
		}
		return sortedRows(rows)
	}
	live, disk := shares(host.handler.Org), shares(&saved)
	if strings.Join(live, "|") != strings.Join(disk, "|") {
		t.Fatalf("%s: live CaseShare %v, SQLite CaseShare %v", step, live, disk)
	}
	var got []string
	for _, row := range live {
		_, description, _ := strings.Cut(row, ":")
		got = append(got, description)
	}
	if !equalRows(sortedRows(got), wantCases...) {
		t.Errorf("%s: Rule shares for Cases %v, want %v", step, got, wantCases)
	}
}

// Review of a111e65498 P1: a Case share created at a remoting commit was lost,
// and a CaseShare Id was reused after the Apex REST drain. Each commit must
// add the Rule share for its matching Case, keep earlier shares, and draw new
// share Ids from the saved counters.
func TestApexCallCaseRuleSharesSurviveDeltaSaves(t *testing.T) {
	host, current, reopen := newLiveDiskHost(t)

	liveDiskRemoting(t, host, "openCase:remoting", "write:after")
	requireCaseSharesAligned(t, host, current(), "after remoting", "remoting")

	liveDiskRemoting(t, host, "openCase:trailing", "writeThenThrow:boom")
	requireCaseSharesAligned(t, host, current(), "after trailing exception", "remoting", "trailing")

	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/livedisk/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Apex REST status = %d body = %s", rec.Code, rec.Body.String())
	}
	requireCaseSharesAligned(t, host, current(), "after Apex REST drain", "remoting", "trailing", "rest", "future")

	liveDiskRemoting(t, host, "openCase:later")
	requireCaseSharesAligned(t, host, current(), "after later remoting", "remoting", "trailing", "rest", "future", "later")

	store := reopen()
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	restarted := asyncDrainHost{handler: NewWithStore(&saved, store)}
	requireCaseSharesAligned(t, restarted, store, "after restart", "remoting", "trailing", "rest", "future", "later")
}

func sortedRows(rows []string) []string {
	slices.Sort(rows)
	return rows
}

func liveDiskPostback(t *testing.T, host asyncDrainHost, mode string) {
	t.Helper()
	first := httptest.NewRecorder()
	host.handler.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/apex/Post", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("GET status = %d body = %s", first.Code, first.Body.String())
	}
	page := first.Body.String()
	form := url.Values{}
	form.Set(visualforce.ViewStateFormFieldName(), extractHTMLInput(page, visualforce.ViewStateFormFieldName()))
	form.Set("__vf_csrf", extractHTMLInput(page, "__vf_csrf"))
	form.Set("__vf_form", "j_id0:f1")
	form.Set("j_id0:f1:i1", mode)
	form.Set("j_id0:f1:btn", "Go")
	req := httptest.NewRequest(http.MethodPost, "/apex/Post", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	host.handler.ServeHTTP(httptest.NewRecorder(), req)
}

// Both a successful postback and a rollback must leave a sound delta baseline.
func TestVisualforcePostbackLiveWritesReachSQLite(t *testing.T) {
	for _, mode := range []string{"saved", "queued", "failed"} {
		t.Run(mode, func(t *testing.T) {
			host, current, reopen := newLiveDiskHost(t)
			liveDiskPostback(t, host, mode)
			afterPost := requireLiveMatchesDisk(t, host, current(), "after postback")
			if mode == "failed" {
				requireNoActionWrites(t, host.org)
			}
			if mode != "failed" && len(filterRows(afterPost, "P-"+mode+":")) != 1 {
				t.Fatalf("postback Accounts = %v, want P-%s", afterPost, mode)
			}
			liveDiskRemoting(t, host, "write:next")
			final := requireLiveMatchesDisk(t, host, current(), "after next remoting save")
			if len(final) != len(afterPost)+1 {
				t.Errorf("Accounts after next save = %v, after postback %v", final, afterPost)
			}
			saved, err := reopen().Load()
			if err != nil {
				t.Fatal(err)
			}
			if got := liveDiskAccounts(&saved); strings.Join(got, "|") != strings.Join(final, "|") {
				t.Errorf("Accounts after restart = %v, want %v", got, final)
			}
		})
	}
}

func requireNoActionWrites(t *testing.T, org *storage.OrgState) {
	t.Helper()
	for _, name := range []string{"Account", "EmailMessage", "AsyncApexJob", "CronTrigger", "AsyncEvt__e"} {
		if n := len(org.Objects[name].Records); n != 0 {
			t.Errorf("failed action left %d %s rows", n, name)
		}
	}
	if org.LocalJobCount() != 0 {
		t.Error("failed action left delayed work")
	}
}

func TestActionRollbackAcrossInvocations(t *testing.T) {
	for _, store := range []bool{false, true} {
		t.Run(fmt.Sprintf("sqlite=%t", store), func(t *testing.T) {
			host, _, reopen := newLiveDiskHost(t)
			if !store {
				host.handler.Store = nil
			}
			rec := httptest.NewRecorder()
			host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/apex/Start", nil))
			if !strings.Contains(rec.Body.String(), "boom") {
				t.Fatalf("GET did not reach the throw: %d %s", rec.Code, rec.Body.String())
			}
			requireNoActionWrites(t, host.org)
			responses := postVisualforceRemotingWithViewState(t, host.handler, `[
 {"action":"LiveDisk","method":"writeThenThrowWithWork","data":["bad"],"type":"rpc","tid":1},
 {"action":"LiveDisk","method":"write","data":["good"],"type":"rpc","tid":2},
 {"action":"LiveDisk","method":"send","data":["good"],"type":"rpc","tid":3},
 {"action":"LiveDisk","method":"writeThenThrowWithWork","data":["last"],"type":"rpc","tid":4}]`)
			if len(responses) != 4 || responses[0].Status || responses[0].Message != "boom" || !responses[1].Status || !responses[2].Status || responses[3].Status || responses[3].Message != "boom" {
				t.Fatalf("unexpected invocation results: %#v", responses)
			}
			check := func(org *storage.OrgState) {
				if rows := liveDiskAccounts(org); !equalRows(rows, "D-good:action") {
					t.Errorf("commit = %v", rows)
				}
				mails := org.Objects["EmailMessage"].Records
				if len(mails) != 1 {
					t.Errorf("got %d messages", len(mails))
				}
				for _, mail := range mails {
					if mail.Fields["Subject"].String != "good" {
						t.Error("wrong email committed")
					}
				}
				if len(org.Objects["AsyncApexJob"].Records) != 0 {
					t.Error("failed call left a job")
				}
			}
			check(host.org)
			if store {
				saved, err := reopen().Load()
				if err != nil {
					t.Fatal(err)
				}
				check(&saved)
			}
		})
	}
}

func TestFailedActionKeepsImmediateSubscriber(t *testing.T) {
	checkFailedSubscriber(t, false)
}

func TestFailedActionKeepsSharedSubscriberRecord(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			checkFailedSubscriber(t, true)
		})
	}
}

func checkFailedSubscriber(t *testing.T, shared bool) {
	t.Helper()
	for _, route := range []string{"remoting", "page", "postback", "rest", "lightning", "wire"} {
		t.Run(route, func(t *testing.T) {
			var host asyncDrainHost
			var current, reopen func() *storage.SQLiteStore
			if !shared {
				host, current, reopen = newLiveDiskHost(t)
			} else {
				controller := strings.Replace(asyncDrainController, "allAsync(tag); throw new IllegalArgumentException", `
                    Account row = [SELECT Id FROM Account WHERE Name='D-shared'];
                    update new Account(Id=row.Id, Description='publisher', Site='publisher', Website='publisher', Fax='publisher');
                    allAsync(tag);
                    update new Account(Id=row.Id, Description='later');
                    throw new IllegalArgumentException`, 1)
				trigger := strings.Replace(asyncDrainTrigger, "Integer seen", `
                    Account row = [SELECT Id FROM Account WHERE Name='D-shared'];
                    update new Account(Id=row.Id, Description='subscriber', Phone='555', Website='subscriber', Fax=null);
                    Integer seen`, 1)
				host, current, reopen = liveDiskHostWithEvent(t, controller, trigger)
				liveDiskRemoting(t, host, "write:shared")
				table := host.org.Objects["Account"]
				for id, row := range table.Records {
					if row.Fields["Name"].String == "D-shared" {
						row = row.Clone()
						if row.ExplicitNulls == nil {
							row.ExplicitNulls = make(map[string]bool)
						}
						row.ExplicitNulls["Website"] = true
						row.Fields["Fax"] = storage.StringValue("original")
						table.PutRecord(id, row)
					}
				}
				host.org.Objects["Account"] = table
			}
			evt := host.org.Objects["AsyncEvt__e"]
			evt.Definition.Metadata = map[string]string{"publishBehavior": "PublishImmediately"}
			host.org.Objects["AsyncEvt__e"] = evt
			if err := current().Save(*host.org); err != nil {
				t.Fatal(err)
			}
			tag := "failed"
			switch route {
			case "lightning", "wire":
				if out := host.call(t, route, "allThenPlain", map[string]any{"tag": tag}, false); out.Error == nil {
					t.Fatal("missing action exception")
				}
			case "page":
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/apex/Start", nil))
				if !strings.Contains(rec.Body.String(), "boom") {
					t.Fatal("missing page exception")
				}
			case "postback":
				liveDiskPostback(t, host, "failed")
			case "remoting":
				got := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"LiveDisk","method":"writeThenThrowWithWork","data":["failed"],"type":"rpc","tid":1}]`)
				if len(got) != 1 || got[0].Status || got[0].Message != "boom" {
					t.Fatalf("unexpected result %+v", got)
				}
			case "rest":
				tag = "rest"
				rec := httptest.NewRecorder()
				host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/services/apexrest/livedisk/", nil))
				if !strings.Contains(rec.Body.String(), "boom") {
					t.Fatal("missing REST exception")
				}
			}
			check := func(org *storage.OrgState) {
				rows := liveDiskAccounts(org)
				if shared {
					found := false
					for _, row := range org.Objects["Account"].Records {
						if row.Fields["Name"].String == "D-shared" {
							found = true
							if row.Fields["Website"].String != "subscriber" || row.ExplicitNulls["Website"] || !row.ExplicitNulls["Fax"] || row.Fields["Fax"].String != "" {
								t.Error("publisher rollback changed subscriber nulls")
							}
							if row.Fields["Description"].String != "subscriber" || row.Fields["Phone"].String != "555" || row.Fields["Site"].String != "" {
								t.Errorf("shared row description=%q phone=%q site=%q", row.Fields["Description"].String, row.Fields["Phone"].String, row.Fields["Site"].String)
							}
						}
					}
					if !found {
						t.Error("lost shared row")
					}
					rows = slices.DeleteFunc(rows, func(s string) bool { return strings.HasPrefix(s, "D-shared:") })
				}
				if len(rows) != 1 || !strings.HasPrefix(rows[0], "E-"+tag+":") {
					t.Errorf("subscriber should be the only write, got %v", rows)
				}
				for _, name := range []string{"AsyncApexJob", "EmailMessage"} {
					if len(org.Objects[name].Records) != 0 {
						t.Errorf("publisher left %s", name)
					}
				}
			}
			check(host.org)
			saved, err := reopen().Load()
			if err != nil {
				t.Fatal(err)
			}
			check(&saved)
		})
	}
}

func TestRemotingLargeDatabase(t *testing.T) {
	host, _, _ := newLiveDiskHost(t)
	body := remotingEnvelopeWithViewState(t, host.handler, `[{"action":"LiveDisk","method":"ping","data":[],"type":"rpc","tid":1}]`)
	table := host.org.Objects["Account"]
	for i := range 100000 {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		table.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("sample")}})
	}
	host.org.Objects["Account"] = table
	call := func() {
		got := postVisualforceRemoting(t, host.handler, body)
		if len(got) != 1 || !got[0].Status || got[0].Result != "pong" {
			t.Fatal("unexpected remoting result")
		}
	}
	call()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	call()
	runtime.ReadMemStats(&after)
	t.Logf("100000 records, one remoting call: %d allocations, %d bytes", after.Mallocs-before.Mallocs, after.TotalAlloc-before.TotalAlloc)
	if after.TotalAlloc-before.TotalAlloc > 64<<20 {
		t.Error("remoting allocated a database-sized copy")
	}
	changed := host.org.CloneCopyOnWrite()
	changed.IDSequences["Case"]++
	runtime.ReadMemStats(&before)
	if orgStateEqual(*host.org, changed) {
		t.Error("missed a sequence change")
	}
	runtime.ReadMemStats(&after)
	if n := after.TotalAlloc - before.TotalAlloc; n > 64<<20 {
		t.Errorf("comparing a write outside Account allocated %d bytes", n)
	}
}
