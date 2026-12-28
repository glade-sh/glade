package server

import (
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func deployTriggers(t *testing.T, s *gatePageState, api, options string, triggers map[string]string, inactive ...string) {
	t.Helper()
	body := deployPackageBody(t, api, options, nil, triggers, nil, inactive...)
	r := s.send("POST", gateBase(api)+"metadata/deployRequest", body, map[string]string{"Content-Type": "multipart/form-data; boundary=B"})
	id, _ := gateObject(r.data)["id"].(string)
	job, ok := s.server.lookupMetadataJob(id, "deploy")
	if r.code != 201 || !ok || job.status() != "Succeeded" {
		t.Fatalf("deploy HTTP %d: %s, failures: %+v", r.code, r.raw, job.Failures)
	}
}

// NATIVE subscriber visibility no_rows_subscriber/org.tsv:2-39 anonymous and isTest 50.0-68.0.
func TestMetadataDeployEventSubscriber(t *testing.T) {
	root := deployProject(t, map[string]string{
		"objects/SyntheticEvent__e/SyntheticEvent__e.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Synthetic Event</label><pluralLabel>Synthetic Events</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`,
	})
	org := testOrg()
	org.Objects["SyntheticEvent__e"] = storage.NewObjectState(storage.ObjectDefinition{APIName: "SyntheticEvent__e"})
	storage.EnsureStandardObject(&org, "EventBusSubscriber")
	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "event.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := deployServer(t, root, &org, store)
	const name = "SyntheticEventTrigger"
	source := map[string]string{name: "trigger SyntheticEventTrigger on SyntheticEvent__e (after insert) {}"}
	const save = `{"testLevel":"NoTestRun"}`
	check := func(want int) {
		t.Helper()
		if got := len(s.server.Org.Objects["EventBusSubscriber"].Records); got != want {
			t.Errorf("live subscribers = %d, want %d", got, want)
		}
		for _, row := range s.server.Org.Objects["EventBusSubscriber"].Records {
			trigger := s.server.Source.componentBy[metadataComponentKey("ApexTrigger", name)]
			if got := storage.ProjectEventSubscriberTriggerID(row); got == "" || !storage.IDsEqual(got, trigger.ID) {
				t.Error("subscriber URL does not point at the deployed trigger")
			}
		}
		assertion := "System.assertEquals(0, [SELECT COUNT() FROM EventBusSubscriber WHERE Topic='SyntheticEvent__e']);"
		if want == 1 {
			assertion = "System.assertEquals('SyntheticEventTrigger', [SELECT Name FROM EventBusSubscriber WHERE Topic='SyntheticEvent__e' AND Type='ApexTrigger'].Name);"
		}
		r := s.send("GET", gateBase("67")+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape(assertion), nil, nil)
		if r.code != 200 || gateObject(r.data)["success"] != true {
			t.Errorf("anonymous subscriber query wanted %d: %s", want, r.raw)
		}
	}
	deployTriggers(t, s, "67.0", `{"checkOnly":true}`, source)
	check(0)
	deployTriggers(t, s, "67.0", save, source)
	check(1)
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Objects["EventBusSubscriber"].Records) != 1 {
		t.Error("subscriber absent in saved org")
	}
	// Opening the database refreshes project rows before restoring saved code.
	orgWithoutTriggers := storage.NewOrgState()
	resource.SyncProjectEventSubscribers(&loaded, &orgWithoutTriggers)
	if len(loaded.Objects["EventBusSubscriber"].Records) != 1 {
		t.Error("project refresh discarded the deployed subscriber")
	}
	s = deployServer(t, root, &loaded, store)
	check(1)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	base, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	storage.AdvanceProjectEventSubscriberTestPositions(&loaded, []storage.Record{{Object: "SyntheticEvent__e"}})
	if err := s.server.ReloadProjectState(base, typesys.Build(p, objects), nil, nil); err != nil {
		t.Fatal(err)
	}
	check(1)
	for _, row := range loaded.Objects["EventBusSubscriber"].Records {
		if row.Fields["Position"].Integer != 2 {
			t.Error("reload reset a deployed subscriber's position")
		}
	}
	for _, scope := range []string{"data", "all"} {
		if r := s.send("POST", gateBase("67")+"glade/reset/"+scope, nil, nil); r.code != 200 {
			t.Fatalf("reset %s: HTTP %d", scope, r.code)
		}
		check(1)
	}
	deployTriggers(t, s, "67.0", `{"checkOnly":true}`, source, name)
	check(1)
	deployTriggers(t, s, "67.0", save, source, name)
	check(0)
	deployTriggers(t, s, "67.0", save, source)
	check(1)
}

// NATIVE metadata_deploy_levels/org.tsv:29, followed by a local REST write.
func TestMetadataDeployTriggerOnRESTInsert(t *testing.T) {
	needsApexInSaves(t)
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	classes, triggers := deployLevelPackage(t, "named")
	if job := deployJob(t, s, `{"testLevel":"RunSpecifiedTests","runTests":["GdReadTest"],"rollbackOnError":true}`, classes, triggers, nil); job.status() != "Succeeded" {
		t.Fatalf("deploy: %+v", job.Failures)
	}
	r := s.send("POST", gateBase("67")+"sobjects/Account", []byte(`{"Name":"Posted"}`), nil)
	id, _ := gateObject(r.data)["id"].(string)
	_, row, ok := storage.LookupRecordByID(org.Objects["Account"].Records, storage.ID(id))
	if r.code != 201 || !ok || row.Fields["Description"].String != "ok" {
		t.Errorf("POST HTTP %d, description %q", r.code, row.Fields["Description"].String)
	}
}

func TestMetadataDeployInactiveTrigger(t *testing.T) {
	root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	const name = "DisabledRows"
	source := map[string]string{name: "trigger DisabledRows on Account (before insert) { for(Account a: Trigger.new) a.Description='disabled'; }"}
	deployTriggers(t, s, "67.0", `{"testLevel":"NoTestRun"}`, source, name)
	check := func() {
		t.Helper()
		query := "SELECT Status FROM ApexTrigger WHERE Name='DisabledRows'"
		rows := neighborRESTQueryRows(t, s.server, "/services/data/v67.0", "tooling/query", query)
		if len(rows) != 1 || rows[0]["Status"] != "Inactive" {
			t.Error("Tooling did not retain Inactive status")
		}
		runAfterImport(t, s.server, "Account a=new Account(Name='Allowed'); insert a; System.assertEquals(null,[SELECT Description FROM Account WHERE Id=:a.Id].Description);")
	}
	check()
	s = deployServer(t, root, &org, nil)
	check()
}

func TestMetadataDeployResourceAndFixtureReset(t *testing.T) {
	for _, scope := range []string{"all", "data"} {
		root := deployProject(t, map[string]string{"classes/Anchor.cls": "public class Anchor {}"})
		org := testOrg()
		s := deployServer(t, root, &org, nil)
		job := deployJob(t, s, `{"testLevel":"NoTestRun"}`, nil, nil, map[string]string{"SavedBanner": "hello"})
		if job.status() != "Succeeded" {
			t.Fatalf("deploy: %+v", job.Failures)
		}
		fixture := storage.NewFixture()
		fixture.Objects = []storage.FixtureObject{{Name: "StaticResource", Records: []storage.FixtureRecord{{
			Alias: "data", Fields: map[string]storage.Value{"Name": storage.StringValue("FixtureOnly")},
		}}}}
		if err := storage.ApplyFixture(&org, fixture); err != nil {
			t.Fatal(err)
		}
		if len(org.Objects["StaticResource"].Records) != 2 {
			t.Fatal("expected both a saved resource and a fixture record")
		}
		r := s.send("POST", gateBase("67")+"glade/reset/"+scope, nil, nil)
		if r.code != 200 || len(org.Objects["StaticResource"].Records) != 1 {
			t.Fatalf("%s: HTTP %d, expected just the deployed resource", scope, r.code)
		}
		for _, row := range org.Objects["StaticResource"].Records {
			if row.Fields["Name"].String != "SavedBanner" || row.Fields["Body"].Kind != storage.ValueBlob || row.Fields["Body"].String != "hello" {
				t.Error("lost deployed resource")
			}
		}
	}
}
