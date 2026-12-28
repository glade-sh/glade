package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

func sendJSON(t *testing.T, s *Server, method, path, body string) string {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec.Body.String()
}

func saveRecord(t *testing.T, s *Server, object, body string) {
	t.Helper()
	if got := sendJSON(t, s, http.MethodPost, "/services/data/v62.0/sobjects/"+object+"/", body); !strings.Contains(got, `"success":true`) {
		t.Fatalf("insert of %s: %.300s", object, got)
	}
}

func saveCollectionOf(t *testing.T, s *Server, name string) {
	t.Helper()
	body := `{"allOrNone":false,"records":[{"attributes":{"type":"Account"},"Name":"` + name + `"}]}`
	if got := sendJSON(t, s, http.MethodPost, "/services/data/v62.0/composite/sobjects", body); !strings.Contains(got, `"success":true`) {
		t.Fatalf("collection insert: %.300s", got)
	}
}

func addAccountFlow(org *storage.OrgState) {
	a := org.Objects["Account"]
	a.Definition.FlowRules = []storage.FlowRule{{
		Name: "Harmless", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
		Steps: []storage.FlowStep{{Kind: "recordLookup", RecordLookup: storage.FlowRecordLookup{Name: "Found", ObjectName: "Account", GetFirstRecordOnly: true, StoreOutputAutomatically: true}}},
	}}
	org.Objects["Account"] = a
}

// The time of a triggered save ends with it. Permissions that expire and the
// audit fields of the next save read the clock of the server again.
func TestTriggeredSaveLeavesClock(t *testing.T) {
	for _, route := range []string{"record", "collection", "anonymous"} {
		t.Run(route, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, "62.0", apexSource("Quiet", "trigger", `trigger Quiet on Account (before insert) { Trigger.new[0].Description = 'seen'; }`))
			storage.EnsureStandardObject(host.org, "Contact")
			old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
			host.org.SetLocalJobClock(func() time.Time { return old })
			switch route {
			case "record":
				saveRecord(t, host.handler, "Account", `{"Name":"A"}`)
			case "collection":
				addAccountFlow(host.org)
				saveCollectionOf(t, host.handler, "A")
			case "anonymous":
				if got := sendJSON(t, host.handler, http.MethodGet, "/services/data/v62.0/tooling/executeAnonymous/?anonymousBody=insert%20new%20Account(Name='A')%3B", ""); !strings.Contains(got, `"success":true`) {
					t.Fatalf("anonymous: %.300s", got)
				}
			}
			if now := host.org.Now; now != nil && now().Year() == 2020 {
				t.Error("the org still has the time of the saved transaction")
			}
			saveRecord(t, host.handler, "Contact", `{"LastName":"later"}`)
			for _, row := range host.org.Objects["Contact"].Records {
				if strings.HasPrefix(row.System.CreatedDate, "2020") {
					t.Errorf("the next save was created at %s", row.System.CreatedDate)
				}
			}
		})
	}
}

// NATIVE g2p_events/org.tsv:20 EvT_explicit fut:trigger and fut:future.
func TestSaveDeliversEventsAsAutomatedProcess(t *testing.T) {
	needsApexInSaves(t)
	for _, behavior := range []string{"PublishAfterCommit", "PublishImmediately"} {
		for _, route := range []string{"record", "collection"} {
			t.Run(behavior+"/"+route, func(t *testing.T) {
				host := newAsyncDrainHostWithTrigger(t, "68.0", joinSources(
					apexSource("Later", "class", `public class Later {
						@future public static void note() { insert new Account(Name='future', Description=UserInfo.getUserType()); }
					}`),
					apexSource("Announce", "trigger", `trigger Announce on Account (after insert) {
						if (Trigger.new[0].Name == 'A') { EventBus.publish(new AsyncEvt__e(Tag__c='t')); }
					}`)), asyncDrainController, `trigger AsyncEvtTrg on AsyncEvt__e (after insert) {
						insert new Account(Name='subscriber', Description=UserInfo.getUserType());
						Later.note();
					}`)
				// A server starts with the generated users and takes the unused
				// process user out of its org.
				storage.EnsureDeterministicPlatformData(host.org)
				built := host.handler
				host.handler = NewWithStoreAndSource(host.org, host.store, built.Source)
				host.handler.SetProjectRuntime(*built.Index, built.runtime, built.runtimeErr)
				if process, _ := storage.StoredAutomatedUsers(host.org.Objects["User"]); process.ID != "" {
					t.Fatal("the org still has the process user")
				}
				host.org.Objects["AsyncEvt__e"].Definition.Metadata["publishBehavior"] = behavior
				if route == "record" {
					saveRecord(t, host.handler, "Account", `{"Name":"A"}`)
				} else {
					addAccountFlow(host.org)
					saveCollectionOf(t, host.handler, "A")
				}
				if got := host.accounts(); !equalRows(got, "A:", "future:AutomatedProcess", "subscriber:AutomatedProcess") {
					t.Errorf("saved %v", got)
				}
			})
		}
	}
}

// A future runs after the save that calls it, with or without a record flow.
func TestCollectionSaveRunsFuturesAfterwards(t *testing.T) {
	needsApexInSaves(t)
	for _, flow := range []bool{false, true} {
		host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(
			apexSource("Counter", "class", `public class Counter {
				@future public static void countRows() {
					Integer n = [SELECT COUNT() FROM Account];
					insert new Account(Name='future', Description=String.valueOf(n));
				}
				@future public static void fail() { throw new IllegalArgumentException('late'); }
			}`),
			apexSource("CallLater", "trigger", `trigger CallLater on Account (before insert) {
				if (Trigger.new[0].Name == 'A') { Counter.fail(); Counter.countRows(); }
			}`)))
		if flow {
			addAccountFlow(host.org)
		}
		saveCollectionOf(t, host.handler, "A")
		if got := host.accounts(); !equalRows(got, "A:", "future:1") {
			t.Errorf("flow=%t: saved %v", flow, got)
		}
	}
}

// The parent of a roll-up runs its triggers when the detail has none.
// NATIVE apextest/testdata/conformance/parent_refusal/org.tsv has the refusal through Apex.
func TestDetailSaveRunsTriggersOfItsMaster(t *testing.T) {
	needsApexInSaves(t)
	host := masterDetailHost(t)
	saveRecord(t, host.handler, "Master__c", `{"Name":"M"}`)
	only := func(object string) (storage.ID, storage.Record) {
		for id, row := range host.org.Objects[object].Records {
			return id, row
		}
		t.Fatalf("no %s", object)
		return "", storage.Record{}
	}
	note := func(want string) {
		t.Helper()
		if _, row := only("Master__c"); row.Fields["Note__c"].String != want {
			t.Errorf("master says %q, want %q", row.Fields["Note__c"].String, want)
		}
	}
	master, _ := only("Master__c")
	detail := `{"Name":"line","Master__c":"` + string(master) + `"}`
	saveRecord(t, host.handler, "Detail__c", detail)
	note("count 1")
	if got := sendJSON(t, host.handler, http.MethodPost, "/services/data/v62.0/sobjects/Detail__c/", detail); !strings.Contains(got, "Too many") {
		t.Errorf("refused detail: %.300s", got)
	}
	if n := len(host.org.Objects["Detail__c"].Records); n != 1 {
		t.Fatalf("%d details saved, want 1", n)
	}
	line, _ := only("Detail__c")
	if got := sendJSON(t, host.handler, http.MethodDelete, "/services/data/v62.0/sobjects/Detail__c/"+string(line), ""); got != "" {
		t.Errorf("delete: %.300s", got)
	}
	note("count 0")
	saveRecord(t, host.handler, "Unrelated__c", `{"Name":"U"}`)
}

func masterDetailHost(t *testing.T) asyncDrainHost {
	t.Helper()
	host := newAsyncDrainHostWithFiles(t, "62.0", joinSources(
		apexSource("GuardMaster", "trigger", `trigger GuardMaster on Master__c (before update) {
			if (Trigger.new[0].Count__c > 1) { Trigger.new[0].addError('Too many'); }
			else { Trigger.new[0].Note__c = 'count ' + Trigger.new[0].Count__c.intValue(); }
		}`), map[string]string{
			"objects/Master__c/Master__c.object-meta.xml":       `<CustomObject><label>Master</label><pluralLabel>Masters</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel><deploymentStatus>Deployed</deploymentStatus></CustomObject>`,
			"objects/Master__c/fields/Note__c.field-meta.xml":   `<CustomField><fullName>Note__c</fullName><label>Note</label><type>Text</type><length>80</length></CustomField>`,
			"objects/Master__c/fields/Count__c.field-meta.xml":  `<CustomField><fullName>Count__c</fullName><label>Count</label><type>Summary</type><summaryForeignKey>Detail__c.Master__c</summaryForeignKey><summaryOperation>count</summaryOperation></CustomField>`,
			"objects/Detail__c/Detail__c.object-meta.xml":       `<CustomObject><label>Detail</label><pluralLabel>Details</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ControlledByParent</sharingModel><deploymentStatus>Deployed</deploymentStatus></CustomObject>`,
			"objects/Detail__c/fields/Master__c.field-meta.xml": `<CustomField><fullName>Master__c</fullName><label>Master</label><type>MasterDetail</type><referenceTo>Master__c</referenceTo><relationshipName>Details</relationshipName><relationshipOrder>0</relationshipOrder></CustomField>`,
			"objects/Other__c/Other__c.object-meta.xml":         `<CustomObject><label>Other</label><pluralLabel>Others</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel><deploymentStatus>Deployed</deploymentStatus></CustomObject>`,
			"objects/Detail__c/fields/Other__c.field-meta.xml":  `<CustomField><fullName>Other__c</fullName><label>Other</label><type>Lookup</type><referenceTo>Other__c</referenceTo><relationshipName>OtherDetails</relationshipName><deleteConstraint>Cascade</deleteConstraint></CustomField>`,
			"objects/Unrelated__c/Unrelated__c.object-meta.xml": `<CustomObject><label>Unrelated</label><pluralLabel>Unrelated</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>ReadWrite</sharingModel><deploymentStatus>Deployed</deploymentStatus></CustomObject>`,
		}))
	schema, err := gladeschema.LoadProject(host.handler.Source.Project)
	if err != nil {
		t.Fatal(err)
	}
	for name, describe := range sobject.BuildDescribeRegistry(schema).Objects {
		if strings.HasSuffix(name, "__c") {
			host.org.Objects[name] = storage.ObjectState{Definition: sobject.ToObjectDefinition(describe), Records: map[storage.ID]storage.Record{}}
		}
	}
	host.org.ClearRuntimeSchemaStamp()
	return host
}

// A delete runs through Apex when it can reach a roll-up whose master has a
// trigger, also by its cascade. Other roll-ups of the org do not count: the row
// limit of the VM shows which way the request took.
func TestDeleteReachesMasterTriggers(t *testing.T) {
	needsApexInSaves(t)
	host := masterDetailHost(t)
	s := host.handler
	id := func(object string) string {
		for id := range host.org.Objects[object].Records {
			return string(id)
		}
		t.Fatalf("no %s", object)
		return ""
	}
	saveRecord(t, s, "Unrelated__c", `{"Name":"U1"}`)
	saveRecord(t, s, "Unrelated__c", `{"Name":"U2"}`)
	saveRecord(t, s, "Master__c", `{"Name":"M"}`)
	saveRecord(t, s, "Other__c", `{"Name":"O"}`)
	saveRecord(t, s, "Detail__c", `{"Name":"line","Master__c":"`+id("Master__c")+`","Other__c":"`+id("Other__c")+`"}`)
	if got := sendJSON(t, s, http.MethodDelete, "/services/data/v62.0/sobjects/Other__c/"+id("Other__c"), ""); got != "" {
		t.Fatalf("delete with a cascade: %.300s", got)
	}
	for _, row := range host.org.Objects["Master__c"].Records {
		if note := row.Fields["Note__c"].String; note != "count 0" {
			t.Errorf("master says %q after the cascade", note)
		}
	}
	var ids []string
	for id := range host.org.Objects["Unrelated__c"].Records {
		ids = append(ids, string(id))
	}
	s.LimitCaps.DMLRows = 1
	if got := sendJSON(t, s, http.MethodDelete, "/services/data/v62.0/composite/sobjects?ids="+strings.Join(ids, ","), ""); strings.Count(got, `"success":true`) != 2 {
		t.Errorf("unrelated deletes: %.400s", got)
	}
}
