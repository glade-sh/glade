package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// The database manager saves as the data API does: with the triggers.
func TestDBManagerSavesRunTriggers(t *testing.T) {
	root := deployProject(t, map[string]string{
		"triggers/GuardAccount.trigger": `trigger GuardAccount on Account (before insert, before update, before delete, after undelete) {
			for (Account a : Trigger.isDelete ? Trigger.old : Trigger.new) {
				if (Trigger.isDelete) { if (a.Description == 'keep') a.addError('Kept'); continue; }
				if (Trigger.isUndelete) { if (a.Description == 'gone') a.addError('Stays deleted'); continue; }
				if (a.Name == 'refused') a.Name.addError('Not this name');
				if (a.Description == null) a.Description = Trigger.isInsert ? 'created' : 'changed';
			}
		}`,
		"triggers/GuardAccount.trigger-meta.xml": `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`,
	})
	org := testOrg()
	store := &memoryStore{}
	s := deployServer(t, root, &org, store)
	base := serverTestDataPath + "/glade/db-manager/objects/Account/records"
	send := func(method, path, fields string) (id string, failure salesforceError) {
		t.Helper()
		body := ""
		if fields != "" {
			body = `{"fields":` + fields + `}`
		}
		before := store.saves
		rec := httptest.NewRecorder()
		s.server.ServeHTTP(rec, httptest.NewRequest(method, base+path, strings.NewReader(body)))
		if rec.Code == http.StatusOK {
			var saved struct{ ID string }
			if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil || saved.ID == "" || store.saves != before+1 {
				t.Fatalf("%s %s = %s after %d saves", method, path, rec.Body, store.saves-before)
			}
			return saved.ID, salesforceError{}
		}
		var failures []salesforceError
		if err := json.Unmarshal(rec.Body.Bytes(), &failures); err != nil || len(failures) != 1 || store.saves != before {
			t.Fatalf("%s %s = HTTP %d: %s after %d saves", method, path, rec.Code, rec.Body, store.saves-before)
		}
		return "", failures[0]
	}
	refused := func(what string, failure salesforceError, message string, fields ...string) {
		t.Helper()
		if failure.ErrorCode != "FIELD_CUSTOM_VALIDATION_EXCEPTION" || !strings.Contains(failure.Message, message) || !slices.Equal(failure.Fields, fields) {
			t.Errorf("%s = %+v, want %s on %v", what, failure, message, fields)
		}
	}
	value := func(name, text string) string { return fmt.Sprintf(`{%q:{"state":"value","value":%q}}`, name, text) }

	_, failure := send(http.MethodPost, "", value("Name", "refused"))
	refused("create", failure, "Not this name", "Name")
	if n := len(org.Objects["Account"].Records); n != 0 {
		t.Fatalf("%d records after a refused create", n)
	}
	id, _ := send(http.MethodPost, "", value("Name", "First"))
	row := func() storage.Record { return org.Objects["Account"].Records[storage.ID(id)] }
	if got := row().Fields["Description"].String; got != "created" {
		t.Errorf("the insert trigger wrote %q", got)
	}
	_, failure = send(http.MethodPatch, "/"+id, value("Name", "refused"))
	refused("update", failure, "Not this name", "Name")
	send(http.MethodPatch, "/"+id, `{"Description":{"state":"null"}}`)
	if got := row().Fields["Description"].String; got != "changed" {
		t.Errorf("the update trigger wrote %q", got)
	}
	send(http.MethodPatch, "/"+id, value("Description", "keep"))
	_, failure = send(http.MethodDelete, "/"+id, "")
	refused("delete", failure, "Kept")
	if row().System.IsDeleted {
		t.Fatal("a refused delete removed the record")
	}
	send(http.MethodPatch, "/"+id, value("Description", "gone"))
	send(http.MethodDelete, "/"+id, "")
	_, failure = send(http.MethodPost, "/"+id+"/undelete", "")
	refused("undelete", failure, "Stays deleted")
	if !row().System.IsDeleted {
		t.Fatal("a refused undelete restored the record")
	}
	row().Fields["Description"] = storage.StringValue("back")
	send(http.MethodPost, "/"+id+"/undelete", "")
	if row().System.IsDeleted {
		t.Error("the record stayed deleted")
	}
}

// A save in the database manager runs the jobs its triggers start. Only a
// delayed job stays in the database, for glade server, and the editor says so.
func TestDBManagerTriggerJobs(t *testing.T) {
	const meta = `<%s xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><status>Active</status></%[1]s>`
	root := deployProject(t, map[string]string{
		"classes/Work.cls": `public class Work implements Queueable {
			private String name;
			public Work(String name) { this.name = name; }
			public void execute(QueueableContext context) { insert new Account(Name=name); }
			@future public static void later() { insert new Account(Name='future'); }
		}`,
		"classes/Work.cls-meta.xml": fmt.Sprintf(meta, "ApexClass"),
		"triggers/StartWork.trigger": `trigger StartWork on Account (after insert) {
			String name = Trigger.new[0].Name;
			if (name == 'now') { Work.later(); System.enqueueJob(new Work('queueable')); }
			if (name == 'wait') System.enqueueJob(new Work('delayed'), 5);
		}`,
		"triggers/StartWork.trigger-meta.xml": fmt.Sprintf(meta, "ApexTrigger"),
	})
	for _, jobsWait := range []bool{true, false} {
		t.Run(fmt.Sprintf("jobsWait=%t", jobsWait), func(t *testing.T) {
			org := testOrg()
			storage.EnsureDeterministicPlatformData(&org)
			storage.EnsureStandardObject(&org, "AsyncApexJob")
			store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "jobs.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.SetProjectBinding(storage.ProjectBinding{ProjectRoot: root}); err != nil {
				t.Fatal(err)
			}
			if err := store.Save(org); err != nil {
				t.Fatal(err)
			}
			s := deployServer(t, root, &org, store).server
			s.JobsWait = jobsWait
			create := func(name string) (notice string) {
				t.Helper()
				rec := httptest.NewRecorder()
				s.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/db-manager/objects/Account/records",
					strings.NewReader(fmt.Sprintf(`{"fields":{"Name":{"state":"value","value":%q}}}`, name))))
				var saved struct{ Notice string }
				if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil || rec.Code != http.StatusOK {
					t.Fatalf("create %s = HTTP %d: %s", name, rec.Code, rec.Body)
				}
				return saved.Notice
			}
			accounts := func() []string {
				t.Helper()
				disk, err := store.Load()
				if err != nil {
					t.Fatal(err)
				}
				var names []string
				for _, row := range disk.Objects["Account"].Records {
					names = append(names, row.Fields["Name"].String)
				}
				slices.Sort(names)
				return names
			}
			if notice := create("now"); notice != "" {
				t.Errorf("notice %q for jobs that ran", notice)
			}
			if got := accounts(); !slices.Equal(got, []string{"future", "now", "queueable"}) {
				t.Errorf("saved %v", got)
			}
			notice := create("wait")
			if strings.Contains(notice, "waits in this database until glade server runs") != jobsWait {
				t.Errorf("notice %q", notice)
			}
			if got := accounts(); len(got) != 4 || s.Org.LocalJobCount() != 1 {
				t.Errorf("%d waiting jobs beside %v", s.Org.LocalJobCount(), got)
			}
			if notice := create("plain"); notice != "" {
				t.Errorf("a later save repeats %q", notice)
			}
			// The worker of glade server takes the job.
			worker, err := NewRestartingServer(func() (*Server, error) { return s, nil })
			if err != nil {
				t.Fatal(err)
			}
			if ran, err := worker.RunDueJob(time.Now().Add(6 * time.Minute)); !ran || err != nil {
				t.Fatalf("worker ran=%t, err=%v", ran, err)
			}
			if got := accounts(); !slices.Contains(got, "delayed") {
				t.Errorf("the delayed job left %v", got)
			}
		})
	}
}

// deployEntryTrigger gives a signed-in server a trigger that stamps and
// guards the rows of Entry__c.
func deployEntryTrigger(t *testing.T, f signedInFixture) {
	t.Helper()
	deployToSignedIn(t, f, "StampEntry", `trigger StampEntry on Entry__c (before insert, before update) {
		for (Entry__c e : Trigger.new) {
			if (e.Name == 'Blocked') e.addError('Blocked by trigger');
			e.Secret__c = Trigger.isInsert ? 'created' : 'changed';
		}
	}`)
}

func deployToSignedIn(t *testing.T, f signedInFixture, name, trigger string) {
	t.Helper()
	sch, err := schema.LoadProject(f.s.Source.Project)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.s.SetProjectIndex(typesys.Build(f.s.Source.Project, sch)); err != nil {
		t.Fatal(err)
	}
	f.s.Org.IDSequences["Entry__c"] = uint64(len(f.s.Org.Objects["Entry__c"].Records))
	deployTriggers(t, &gatePageState{server: f.s}, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{name: trigger})
}

// A flow of the saved object writes a record of another object, which only that
// object's trigger guards.
func TestSaveWithFlowReachesTriggersOfItsWrites(t *testing.T) {
	for _, route := range []string{"editor", "record", "restricted upsert"} {
		t.Run(route, func(t *testing.T) {
			f := signedInServer(t, "Standard User", "68.0", 1)
			deployToSignedIn(t, f, "GuardVault", `trigger GuardVault on Vault__c (before insert) {
				for (Vault__c v : Trigger.new) {
					if (v.Name == 'No') v.addError('Vault refused');
					v.Name = v.Name + ' seen';
				}
			}`)
			org := f.s.Org
			entry := org.Objects["Entry__c"]
			entry.Definition = entry.Definition.Clone()
			key := entry.Definition.Fields["Visible__c"]
			key.ExternalID = true
			entry.Definition.Fields["Visible__c"] = key
			entry.Definition.FlowRules = []storage.FlowRule{{
				Name: "KeepVault", Active: true, TriggerType: "RecordAfterSave", RecordTriggerType: "Create",
				RecordCreates: []storage.FlowRecordCreate{{Name: "Vault", ObjectName: "Vault__c",
					InputAssignments: []storage.WorkflowFieldUpdate{{Name: "Name", Field: "Name", SourceField: "Name"}}}},
			}}
			org.Objects["Entry__c"] = entry
			save := func(name string) *httptest.ResponseRecorder {
				switch route {
				case "editor":
					f.actor = ""
					return f.request("POST", "glade/db-manager/objects/Entry__c/records", fmt.Sprintf(`{"fields":{"Name":{"state":"value","value":%q}}}`, name))
				case "record":
					f.actor = ""
					return f.request("POST", "sobjects/Entry__c", fmt.Sprintf(`{"Name":%q}`, name))
				}
				return f.request("PATCH", "sobjects/Entry__c/Visible__c/"+name, fmt.Sprintf(`{"Name":%q}`, name))
			}
			rows := len(org.Objects["Entry__c"].Records)
			if w := save("No"); w.Code < 400 || !strings.Contains(w.Body.String(), "Vault refused") {
				t.Errorf("save with a refused flow write = HTTP %d: %s", w.Code, w.Body)
			}
			if len(org.Objects["Vault__c"].Records) != 0 || len(org.Objects["Entry__c"].Records) != rows {
				t.Error("the refused save left records")
			}
			if w := save("Yes"); w.Code >= 300 {
				t.Errorf("save = HTTP %d: %s", w.Code, w.Body)
			}
			var vaults []string
			for _, row := range org.Objects["Vault__c"].Records {
				vaults = append(vaults, row.Fields["Name"].String)
			}
			if !slices.Equal(vaults, []string{"Yes seen"}) {
				t.Errorf("vaults = %q", vaults)
			}
		})
	}
}

// A restricted user's edit is checked before the triggers run.
func TestDBManagerRestrictedSaveRunsTriggers(t *testing.T) {
	f := signedInServer(t, "Standard User", "68.0", 1)
	deployEntryTrigger(t, f)
	path := "glade/db-manager/objects/Entry__c/records/"
	entry := func(id storage.ID) storage.Record { return f.s.Org.Objects["Entry__c"].Records[id] }
	const rename = `{"fields":{"Name":{"state":"value","value":"Changed"}}}`
	if w := f.request("PATCH", path+string(f.hidden), rename); w.Code != 400 || entry(f.hidden).Fields["Secret__c"].String != "Hidden" {
		t.Errorf("edit of a hidden record = HTTP %d: %s", w.Code, w.Body)
	}
	if w := f.request("PATCH", path+string(f.visible), rename); w.Code != 200 || strings.Contains(w.Body.String(), "Secret__c") {
		t.Errorf("edit = HTTP %d: %s", w.Code, w.Body)
	}
	if got := entry(f.visible); got.Fields["Name"].String != "Changed" || got.Fields["Secret__c"].String != "changed" {
		t.Errorf("stored %+v", got.Fields)
	}
}
