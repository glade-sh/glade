package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The logs of the jobs that a logged anonymous run queued are listed and read
// the way "sf apex list log" and "sf apex get log" do it.
//
// NATIVE job_logs internal/server/testdata/soap_job_logs/org.tsv anonymous 62.0,68.0
func TestToolingApexLogsOfJobs(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"classes/LgQueue.cls":  `public class LgQueue implements Queueable { public void execute(QueueableContext c) { System.attachFinalizer(new LgFinal()); System.debug('LG|job'); } }`,
		"classes/LgFinal.cls":  `public class LgFinal implements Finalizer { public void execute(FinalizerContext c) { System.debug('LG|finalizer'); } }`,
		"classes/LgFuture.cls": `public class LgFuture { @future public static void run() { System.debug('LG|future'); } }`,
	})
	defer h.Close()
	get := func(path string, status int) string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != status {
			t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	const base = "/services/data/v62.0/tooling/"
	list := func() []map[string]any {
		t.Helper()
		query := "SELECT Id, Application, DurationMilliseconds, Location, LogLength, LogUser.Name, Operation, Request, StartTime, Status FROM ApexLog ORDER BY StartTime DESC"
		var out struct{ Records []map[string]any }
		if err := json.Unmarshal([]byte(get(base+"query?q="+url.QueryEscape(query), http.StatusOK)), &out); err != nil {
			t.Fatal(err)
		}
		return out.Records
	}
	if got := list(); len(got) != 0 {
		t.Fatalf("logs before any run: %v", got)
	}
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `System.debug('LG|caller'); LgFuture.run(); System.enqueueJob(new LgQueue());`, "true")
	var kinds []string
	for _, record := range list() {
		id, _ := record["Id"].(string)
		body := get(base+"sobjects/ApexLog/"+id+"/Body", http.StatusOK)
		_, line, _ := strings.Cut(body, "|DEBUG|LG")
		line, _, _ = strings.Cut(line, "\n")
		kinds = append(kinds, record["Operation"].(string)+" "+record["Request"].(string)+" "+strings.TrimLeft(line, "&#124;|"))
		if attributes, _ := record["attributes"].(map[string]any); attributes["url"] != base+"sobjects/ApexLog/"+id {
			t.Errorf("record URL %v", attributes["url"])
		}
		if record["Status"] != "Success" || record["Location"] != "Monitoring" || record["LogLength"] != float64(len(body)) || record["LogUser"] == nil {
			t.Errorf("record %v, %d bytes", record, len(body))
		}
		if strings.Contains(body, "|caller") {
			t.Errorf("a job log holds the caller's line:\n%s", body)
		}
	}
	slices.Sort(kinds)
	if want := []string{"FutureHandler Api future", "N/A Application finalizer", "N/A Application job"}; !slices.Equal(kinds, want) {
		t.Errorf("logs %q, want %q", kinds, want)
	}
	get(base+"sobjects/ApexLog/07L000000000999/Body", http.StatusNotFound)
}

func TestApexLogStoreDropsTheOldest(t *testing.T) {
	var store apexLogStore
	for range maxApexLogs + 2 {
		store.add("x", map[string]storage.Value{})
	}
	if len(store.logs) != maxApexLogs || store.bytes != maxApexLogs || store.logs[0].record.ID != sequenceID("07L", 3) {
		t.Fatalf("%d logs, %d bytes, first %s", len(store.logs), store.bytes, store.logs[0].record.ID)
	}
	store.add(strings.Repeat("y", maxApexLogBytes+1), map[string]storage.Value{"Status": storage.StringValue(strings.Repeat("s", maxApexLogBytes))})
	if len(store.logs) != 1 || store.bytes != maxApexLogBytes || len(store.logs[0].record.Fields["Status"].String) != maxApexStatusBytes {
		t.Fatalf("%d logs, %d bytes", len(store.logs), store.bytes)
	}
}

// apexLogsOf runs source with a debug header and returns the job logs as the
// user of the header lists and reads them.
func apexLogsOf(t *testing.T, h *Server, userID string) (records []map[string]any, bodies []string) {
	t.Helper()
	get := func(path string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/services/data/v62.0/tooling/"+path, nil)
		if userID != "" {
			req.Header.Set("X-GLADE-User-Id", userID)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d %s", path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	var out struct{ Records []map[string]any }
	query := "SELECT Id, LogUserId, Operation, Status FROM ApexLog ORDER BY Id"
	if err := json.Unmarshal([]byte(get("query?q="+url.QueryEscape(query))), &out); err != nil {
		t.Fatal(err)
	}
	for _, record := range out.Records {
		bodies = append(bodies, get("sobjects/ApexLog/"+record["Id"].(string)+"/Body"))
	}
	return out.Records, bodies
}

// logWith returns the one log that holds mark.
func logWith(t *testing.T, records []map[string]any, bodies []string, mark string) (map[string]any, string) {
	t.Helper()
	var found []int
	for i, body := range bodies {
		if strings.Contains(body, "|DEBUG|"+mark+"\n") {
			found = append(found, i)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%d logs hold %s:\n%s", len(found), mark, strings.Join(bodies, "\n---\n"))
	}
	return records[found[0]], bodies[found[0]]
}

// A job that fails says so in its own log; the Queueable of a failing
// Finalizer succeeded.
func TestToolingApexLogsReportTheJobThatFailed(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"classes/LgQueue.cls":  `public class LgQueue implements Queueable { public void execute(QueueableContext c) { System.attachFinalizer(new LgFinal()); System.debug('job'); } }`,
		"classes/LgFinal.cls":  `public class LgFinal implements Finalizer { public void execute(FinalizerContext c) { System.debug('finalizer'); System.assert(false, 'in finalizer'); } }`,
		"classes/LgFuture.cls": `public class LgFuture { @future public static void run() { System.debug('future'); System.assert(false, 'in future'); } }`,
	})
	defer h.Close()
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `LgFuture.run(); System.enqueueJob(new LgQueue());`, "true")
	records, bodies := apexLogsOf(t, h, "")
	for mark, failure := range map[string]string{"job": "", "finalizer": "in finalizer", "future": "in future"} {
		record, body := logWith(t, records, bodies, mark)
		status, _ := record["Status"].(string)
		if failure == "" && (status != "Success" || strings.Contains(body, "FATAL_ERROR")) ||
			failure != "" && (!strings.Contains(status, failure) || !strings.Contains(body, "|FATAL_ERROR|")) {
			t.Errorf("%s: status %q\n%s", mark, status, body)
		}
	}
}

// Each transaction of a batch keeps its own counters.
func TestToolingApexLogsOfBatchTransactions(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"classes/LgBatch.cls": `public class LgBatch implements Database.Batchable<SObject> {
			public List<SObject> start(Database.BatchableContext c) { System.debug('start'); List<Account> found = [SELECT Id FROM Account]; return new List<SObject>{ new Account(Name='scope') }; }
			public void execute(Database.BatchableContext c, List<SObject> scope) { System.debug('execute'); insert new Account(Name='made'); }
			public void finish(Database.BatchableContext c) { System.debug('finish'); } }`,
	})
	defer h.Close()
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `Database.executeBatch(new LgBatch());`, "true")
	records, bodies := apexLogsOf(t, h, "")
	for mark, counters := range map[string][2]string{"start": {"1", "0"}, "execute": {"0", "1"}, "finish": {"0", "0"}} {
		_, body := logWith(t, records, bodies, mark)
		if !strings.Contains(body, "Number of SOQL queries: "+counters[0]+" out of") || !strings.Contains(body, "Number of DML statements: "+counters[1]+" out of") {
			t.Errorf("%s:\n%s", mark, body)
		}
	}
}

// A job that an event trigger queued is the subscriber's, not the publisher's.
func TestToolingApexLogUserOfSubscriberJobs(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"main/default/objects/Lg__e/Lg__e.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><eventType>HighVolume</eventType><label>Lg</label><pluralLabel>Lgs</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`,
		"main/default/triggers/LgOn.trigger":               `trigger LgOn on Lg__e (after insert) { System.enqueueJob(new LgWho()); }`,
		"main/default/triggers/LgOn.trigger-meta.xml":      `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`,
		"classes/LgWho.cls":                                `public class LgWho implements Queueable { public void execute(QueueableContext c) { System.debug('who ' + UserInfo.getUserId()); } }`,
	})
	defer h.Close()
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `EventBus.publish(new Lg__e());`, "true")
	records, bodies := apexLogsOf(t, h, "")
	for i, body := range bodies {
		if _, after, ok := strings.Cut(body, "|DEBUG|who "); ok {
			id, _, _ := strings.Cut(after, "\n")
			if !storage.IDsEqual(storage.ID(id), storage.ID(records[i]["LogUserId"].(string))) {
				t.Errorf("log of user %v, the job ran as %s", records[i]["LogUserId"], id)
			}
			return
		}
	}
	t.Fatalf("no log of the job:\n%s", strings.Join(bodies, "\n---\n"))
}

// A user who is no administrator reads the logs of that user's own jobs only.
func TestToolingApexLogsAreTheirUsers(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"classes/LgFuture.cls": `public class LgFuture { @future public static void run() { System.debug('private'); } }`,
	})
	defer h.Close()
	const profileID, userID = "00e000000000999", "005000000000999"
	h.Org.Objects["Profile"].Records[profileID] = storage.Record{ID: profileID, Object: "Profile", Fields: map[string]storage.Value{"Name": storage.StringValue("Standard User")}}
	h.Org.Objects["User"].Records[userID] = storage.Record{ID: userID, Object: "User", Fields: map[string]storage.Value{"Username": storage.StringValue("other@example.invalid"), "ProfileId": storage.StringValue(profileID), "IsActive": storage.BooleanValue(true)}}
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `LgFuture.run();`, "true")
	own, _ := apexLogsOf(t, h, "")
	if len(own) != 1 {
		t.Fatalf("the administrator lists %d logs", len(own))
	}
	for _, other := range []string{userID, "005000000000998"} {
		if records, _ := apexLogsOf(t, h, other); len(records) != 0 {
			t.Errorf("%s lists %v", other, records)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/services/data/v62.0/tooling/sobjects/ApexLog/"+own[0]["Id"].(string)+"/Body", nil)
		req.Header.Set("X-GLADE-User-Id", other)
		h.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK || strings.Contains(rec.Body.String(), "private") {
			t.Errorf("%s reads the body: %d %s", other, rec.Code, rec.Body.String())
		}
	}
}

// What event triggers write as the subscriber is the subscriber's, also when
// they run inside the publishing transaction; a Flow's lines and a failed
// trigger stay where they belong.
func TestToolingApexLogsOfEventSubscribers(t *testing.T) {
	event := func(name, behavior string) string {
		return `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><eventType>HighVolume</eventType><label>` + name + `</label><pluralLabel>` + name + `s</pluralLabel><publishBehavior>` + behavior + `</publishBehavior></CustomObject>`
	}
	const meta = `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`
	h := soapCounterServer(t, "62.0", map[string]string{
		"main/default/objects/Now__e/Now__e.object-meta.xml":     event("Now", "PublishImmediately"),
		"main/default/objects/Later__e/Later__e.object-meta.xml": event("Later", "PublishAfterCommit"),
		"main/default/triggers/NowOn.trigger":                    `trigger NowOn on Now__e (after insert) { System.debug('now ' + UserInfo.getUserId()); }`,
		"main/default/triggers/NowOn.trigger-meta.xml":           meta,
		"main/default/triggers/LaterOn.trigger":                  `trigger LaterOn on Later__e (after insert) { List<Account> a = [SELECT Id FROM Account]; System.debug('later'); throw new IllegalArgumentException('failed in trigger'); }`,
		"main/default/triggers/LaterOn.trigger-meta.xml":         meta,
		"classes/LgFuture.cls":                                   `public class LgFuture { @future public static void run() { System.debug('future'); EventBus.publish(new Now__e()); } }`,
	})
	defer h.Close()
	const automated = "005000000000998"
	h.Org.Objects["User"].Records[automated] = storage.Record{ID: automated, Object: "User", Fields: map[string]storage.Value{"Username": storage.StringValue("autoproc@example.invalid"), "Name": storage.StringValue(storage.AutomatedProcessName), "UserType": storage.StringValue("AutomatedProcess"), "IsActive": storage.BooleanValue(true)}}
	log, _ := soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `System.debug('caller'); EventBus.publish(new Now__e()); LgFuture.run(); EventBus.publish(new Later__e());`, "true")
	if strings.Contains(log, "|DEBUG|now ") || strings.Contains(log, "|DEBUG|later") {
		t.Errorf("the publisher's log holds a subscriber's lines:\n%s", log)
	}
	records, bodies := apexLogsOf(t, h, "")
	subscribers := 0
	for i, body := range bodies {
		if _, after, ok := strings.Cut(body, "|DEBUG|now "); ok {
			id, _, _ := strings.Cut(after, "\n")
			subscribers++
			if strings.Contains(body, "|DEBUG|future") || !storage.IDsEqual(storage.ID(id), automated) || !storage.IDsEqual(storage.ID(id), storage.ID(records[i]["LogUserId"].(string))) {
				t.Errorf("log of user %v:\n%s", records[i]["LogUserId"], body)
			}
		}
	}
	if subscribers != 2 {
		t.Errorf("%d subscriber logs:\n%s", subscribers, strings.Join(bodies, "\n---\n"))
	}
	record, body := logWith(t, records, bodies, "later")
	if status, _ := record["Status"].(string); !strings.Contains(status, "failed in trigger") || !strings.Contains(body, "|FATAL_ERROR|") || !strings.Contains(body, "Number of SOQL queries: 1 out of") {
		t.Errorf("status %q:\n%s", status, body)
	}
}

// A Flow subscriber's invocable Apex runs as the publisher, and so is its log.
func TestToolingApexLogOfAFlowSubscriber(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"main/default/objects/Fl__e/Fl__e.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><eventType>HighVolume</eventType><label>Fl</label><pluralLabel>Fls</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`,
		"classes/LgSay.cls": `public class LgSay { @InvocableMethod public static void say(List<String> ids) { System.debug('flow ' + UserInfo.getUserId()); } }`,
		"main/default/flows/Say.flow-meta.xml": `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><label>Say</label><processType>AutoLaunchedFlow</processType>
			<actionCalls><name>Call</name><label>Call</label><actionName>LgSay</actionName><actionType>apex</actionType></actionCalls>
			<start><connector><targetReference>Call</targetReference></connector><object>Fl__e</object><triggerType>PlatformEvent</triggerType></start><status>Active</status></Flow>`,
	})
	defer h.Close()
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `EventBus.publish(new Fl__e());`, "true")
	records, bodies := apexLogsOf(t, h, "")
	for i, body := range bodies {
		if _, after, ok := strings.Cut(body, "|DEBUG|flow "); ok {
			id, _, _ := strings.Cut(after, "\n")
			if !storage.IDsEqual(storage.ID(id), storage.ID(records[i]["LogUserId"].(string))) {
				t.Errorf("log of user %v, the Flow ran as %s", records[i]["LogUserId"], id)
			}
			return
		}
	}
	t.Fatalf("no log of the Flow: %d logs\n%s", len(bodies), strings.Join(bodies, "\n---\n"))
}

// What a batch's own iterator does in the start transaction is in that log and
// in its counters.
func TestToolingApexLogCountsTheBatchIterator(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"classes/LgScope.cls": `public class LgScope implements Iterable<SObject> { public Iterator<SObject> iterator() {
			List<Account> found = [SELECT Id FROM Account]; insert new Account(Name='seen'); System.debug('iterator');
			return new List<SObject>{ new Account(Name='scope') }.iterator(); } }`,
		"classes/LgBatch.cls": `public class LgBatch implements Database.Batchable<SObject> {
			public Iterable<SObject> start(Database.BatchableContext c) { return new LgScope(); }
			public void execute(Database.BatchableContext c, List<SObject> scope) { System.debug('execute'); }
			public void finish(Database.BatchableContext c) {} }`,
	})
	defer h.Close()
	soapAnonymousDebugResult(t, h, "62.0", "Debugonly", `Database.executeBatch(new LgBatch());`, "true")
	records, bodies := apexLogsOf(t, h, "")
	for mark, counters := range map[string][2]string{"iterator": {"1", "1"}, "execute": {"0", "0"}} {
		_, body := logWith(t, records, bodies, mark)
		if !strings.Contains(body, "Number of SOQL queries: "+counters[0]+" out of") || !strings.Contains(body, "Number of DML statements: "+counters[1]+" out of") {
			t.Errorf("%s:\n%s", mark, body)
		}
	}
}

// The Body of a user's own log is a field of ApexLog: a user who may not read
// it does not get it.
func TestToolingApexLogBodyNeedsItsFieldPermission(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"main/default/permissionsets/LgUnrelated.permissionset-meta.xml": `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>LgUnrelated</label></PermissionSet>`,
	})
	defer h.Close()
	add := func(object, id string, fields map[string]storage.Value) {
		state, ok := h.Org.Objects[object]
		if !ok || state.Records == nil {
			state.Definition.APIName = object
			state.Records = map[storage.ID]storage.Record{}
		}
		state.Records[storage.ID(id)] = storage.Record{ID: storage.ID(id), Object: object, Fields: fields}
		h.Org.Objects[object] = state
	}
	text, yes, no := storage.StringValue, storage.BooleanValue(true), storage.BooleanValue(false)
	for i, body := range map[string]storage.Value{"7": no, "8": yes} {
		profile, user := "00e00000000099"+i, "00500000000099"+i
		add("Profile", profile, map[string]storage.Value{"Name": text("Standard User")})
		add("User", user, map[string]storage.Value{"Username": text("user" + i + "@example.invalid"), "ProfileId": text(profile), "IsActive": yes})
		add("ObjectPermissions", "11000000000099"+i, map[string]storage.Value{"ParentId": text(profile), "SobjectType": text("ApexLog"), "PermissionsRead": yes})
		for n, field := range []string{"Body", "Status"} {
			read := yes
			if field == "Body" {
				read = body
			}
			add("FieldPermissions", "01k0000000009"+i+strconv.Itoa(n), map[string]storage.Value{"ParentId": text(profile), "SobjectType": text("ApexLog"), "Field": text("ApexLog." + field), "PermissionsRead": read, "PermissionsEdit": no})
		}
		h.apexLogs.add("private "+i, map[string]storage.Value{"LogUserId": storage.IDValue(storage.ID(user)), "Status": text("Success")})
	}
	// 997 may not read Body, 998 may.
	for userID, status := range map[string]int{"005000000000997": http.StatusBadRequest, "005000000000998": http.StatusOK} {
		id := ""
		for _, log := range h.apexLogs.logs {
			if string(log.record.Fields["LogUserId"].ID) == userID {
				id = string(log.record.ID)
			}
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/services/data/v62.0/tooling/sobjects/ApexLog/"+id+"/Body", nil)
		req.Header.Set("X-GLADE-User-Id", userID)
		h.ServeHTTP(rec, req)
		if rec.Code != status || strings.Contains(rec.Body.String(), "private") != (status == http.StatusOK) {
			t.Errorf("%s: %d %s, want %d", userID, rec.Code, rec.Body.String(), status)
		}
	}
}

// ApexLog has no field permissions in a profile file: a restricted user whose
// profile says nothing of it reads their own log, its body too. An explicit
// "no" hides what it names and nothing else.
func TestToolingApexLogsWithoutPermissionRows(t *testing.T) {
	h := soapCounterServer(t, "62.0", map[string]string{
		"main/default/permissionsets/LgUnrelated.permissionset-meta.xml": `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata"><label>LgUnrelated</label></PermissionSet>`,
	})
	defer h.Close()
	add := func(object, id string, fields map[string]storage.Value) {
		state, ok := h.Org.Objects[object]
		if !ok || state.Records == nil {
			state.Definition.APIName = object
			state.Records = map[storage.ID]storage.Record{}
		}
		// Through the funnel: permission indexes follow a table's writes.
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields})
		h.Org.Objects[object] = state
	}
	text, yes, no := storage.StringValue, storage.BooleanValue(true), storage.BooleanValue(false)
	get := func(user, path string) (int, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/services/data/v62.0/tooling/"+path, nil)
		req.Header.Set("X-GLADE-User-Id", user)
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	for i, c := range []struct {
		name                 string
		object, status, body *storage.Value // permission rows, none when nil
		list, record, read   int
	}{
		{name: "no rows", list: 200, record: 200, read: 200},
		{name: "object read", object: &yes, list: 200, record: 200, read: 200},
		{name: "Body refused", body: &no, list: 200, record: 200, read: 400},
		{name: "Status refused", status: &no, list: 400, record: 200, read: 200},
		{name: "object refused", object: &no, list: 400, record: 404, read: 404},
	} {
		n := strconv.Itoa(i)
		profile, user := "00e00000000098"+n, "00500000000098"+n
		add("Profile", profile, map[string]storage.Value{"Name": text("Standard User")})
		add("User", user, map[string]storage.Value{"Username": text("row" + n + "@example.invalid"), "ProfileId": text(profile), "IsActive": yes})
		if c.object != nil {
			add("ObjectPermissions", "11000000000098"+n, map[string]storage.Value{"ParentId": text(profile), "SobjectType": text("ApexLog"), "PermissionsRead": *c.object})
		}
		for f, row := range []*storage.Value{c.status, c.body} {
			if row != nil {
				field := []string{"Status", "Body"}[f]
				add("FieldPermissions", "01k0000000009"+n+strconv.Itoa(f), map[string]storage.Value{"ParentId": text(profile), "SobjectType": text("ApexLog"), "Field": text("ApexLog." + field), "PermissionsRead": *row, "PermissionsEdit": no})
			}
		}
		h.apexLogs.add("private "+n, map[string]storage.Value{"LogUserId": storage.IDValue(storage.ID(user)), "Status": text("Success")})
		id := string(h.apexLogs.logs[len(h.apexLogs.logs)-1].record.ID)
		code, body := get(user, "query?q="+url.QueryEscape("SELECT Id, LogUser.Name, Status FROM ApexLog"))
		if code != c.list || code == http.StatusOK && !strings.Contains(body, id) {
			t.Errorf("%s: query %d %s, want %d", c.name, code, body, c.list)
		}
		code, body = get(user, "sobjects/ApexLog/"+id)
		if code != c.record || code == http.StatusOK && strings.Contains(body, `"Status"`) != (c.status == nil) {
			t.Errorf("%s: record %d %s, want %d", c.name, code, body, c.record)
		}
		code, body = get(user, "sobjects/ApexLog/"+id+"/Body")
		if code != c.read || strings.Contains(body, "private "+n) != (c.read == http.StatusOK) {
			t.Errorf("%s: body %d %s, want %d", c.name, code, body, c.read)
		}
	}
}
