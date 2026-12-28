package server

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func deployProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app"}],"sourceApiVersion":"67.0"}`)
	for file, body := range files {
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default", file), body)
	}
	return root
}

func deployServer(t *testing.T, root string, org *storage.OrgState, store interface{ Save(storage.OrgState) error }) *gatePageState {
	t.Helper()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	s := NewWithStoreAndSource(org, store, source)
	t.Cleanup(func() { s.Close() })
	if err := s.SetProjectIndex(typesys.Build(p, objects)); err != nil {
		t.Fatal(err)
	}
	return &gatePageState{server: s}
}

func deployJob(t *testing.T, s *gatePageState, options string, classes, triggers, resources map[string]string) metadataLocalJob {
	t.Helper()
	body := deployPackageBody(t, "67.0", options, classes, triggers, resources)
	base := gateBase("67") + "metadata/deployRequest"
	post := s.send("POST", base, body, map[string]string{"Content-Type": "multipart/form-data; boundary=B"})
	var reply struct{ ID string }
	if post.code != 201 || json.Unmarshal(post.raw, &reply) != nil {
		t.Fatalf("deploy: HTTP %d %s", post.code, post.raw)
	}
	job, ok := s.server.lookupMetadataJob(reply.ID, "deploy")
	if !ok {
		t.Fatal("missing job")
	}
	poll := s.send("GET", base+"/"+reply.ID+"?includeDetails=true", nil, nil)
	if poll.code != 200 || !strings.Contains(string(poll.raw), `"status":"`+job.status()+`"`) {
		t.Fatalf("poll: HTTP %d %s", poll.code, poll.raw)
	}
	return job
}

func TestMetadataDeployRejectsManifestBeforePublishing(t *testing.T) {
	root := deployProject(t, map[string]string{
		"classes/SmokeTest.cls":      "@IsTest private class SmokeTest { @IsTest static void ok() {} }",
		"flows/CritEA.flow-meta.xml": `<Flow><actionCalls><actionType>emailSimple</actionType><flowTransactionModel>Automatic</flowTransactionModel></actionCalls></Flow>`,
	})
	writeServerTestFile(t, filepath.Join(root, "package.xml"), `<Package><types><members>CritEA</members><name>Flow</name></types><version>50.0</version></Package>`)
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	job := deployJob(t, s, `{"rollbackOnError":true,"testLevel":"RunSpecifiedTests","runTests":["SmokeTest"]}`, nil, nil, map[string]string{"Rejected": "wrong"})
	if job.status() != "Failed" || len(job.Failures) != 1 || job.Failures[0].FullName != "CritEA" {
		t.Fatalf("manifest failures: %+v", job.Failures)
	}
	if _, found := resourceForName(org.Metadata.StaticResources, "Rejected"); found || len(org.Metadata.ToolingRecords) != 0 || s.count(t, "StaticResource", "Rejected") != float64(0) {
		t.Fatal("failed manifest published a resource")
	}
}

func TestMetadataDeployUsesReplacementResource(t *testing.T) {
	root := deployProject(t, map[string]string{
		"classes/LoadRowsTest.cls":               "@IsTest private class LoadRowsTest { @IsTest static void readRows() { System.assertEquals(1,Test.loadData(Account.sObjectType,'Rows').size()); } }",
		"staticresources/Rows.resource":          "Name\nfirst\n",
		"staticresources/Rows.resource-meta.xml": "<StaticResource><contentType>text/csv</contentType></StaticResource>",
	})
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	const named = `{"rollbackOnError":true,"testLevel":"RunSpecifiedTests","runTests":["LoadRowsTest"]}`
	for _, tc := range []struct{ data, status string }{{"Name\nnew\n", "Succeeded"}, {"NoSuchHeader\nwrong\n", "Failed"}} {
		job := deployJob(t, s, named, nil, nil, map[string]string{"Rows": tc.data})
		if job.status() != tc.status || job.Tests == nil || job.Tests.total != 1 {
			t.Errorf("data %q: %s, tests %+v, want %s", tc.data, job.status(), job.Tests, tc.status)
		}
		if got := s.send("GET", "/resource/Rows", nil, nil); got.code != 200 || string(got.raw) != "Name\nnew\n" {
			t.Errorf("published resource: HTTP %d %q", got.code, got.raw)
		}
	}
}

func TestMetadataDeployClassKeepsTriggerWithSameName(t *testing.T) {
	root := deployProject(t, map[string]string{
		"classes/Orders.cls":      "public class Orders { public static String label() { return 'old'; } }",
		"triggers/Orders.trigger": "trigger Orders on Account (before insert) { Trigger.new[0].Description = 'marked'; }",
		"classes/OrderTest.cls":   "@IsTest private class OrderTest { @IsTest static void verify() { System.assertEquals('new', Orders.label()); Account a = new Account(Name='a'); insert a; System.assertEquals('marked',[SELECT Description FROM Account WHERE Id=:a.Id].Description); } }",
	})
	org := testOrg()
	s := deployServer(t, root, &org, nil)
	job := deployJob(t, s, `{"checkOnly":true,"testLevel":"RunSpecifiedTests","runTests":["OrderTest"]}`, map[string]string{"Orders": "public class Orders { public static String label() { return 'new'; } }"}, nil, nil)
	if job.status() != "Succeeded" || job.Tests == nil || job.Tests.completed != 1 {
		t.Fatalf("same name validation: %+v, tests %+v", job.Failures, job.Tests)
	}
	if len(org.Metadata.ToolingRecords) != 0 {
		t.Fatal("validation saved a class")
	}
}

func TestMetadataDeploySavedApexAndRollback(t *testing.T) {
	const old = "public class Revision { public static Integer value() { return 1; } }"
	const current = "public class Revision { public static Integer value() { return 2; } }"
	const endpoint = "@RestResource(urlMapping='/revision') global class RevisionEndpoint { @HttpGet global static Integer read() { return Revision.value(); } }"
	const trigger = "trigger SetRevision on Account (before insert) { Trigger.new[0].Description = String.valueOf(Revision.value()); }"
	const test = "@IsTest private class RevisionTest { @IsTest static void verify() { Account a = new Account(Name='a'); insert a; System.assertEquals('2',[SELECT Description FROM Account WHERE Id=:a.Id].Description); System.assertEquals(1,Test.loadData(Account.sObjectType,'Rows').size()); } }"
	root := deployProject(t, map[string]string{"classes/Revision.cls": old})
	file := filepath.Join(root, "force-app/main/default/classes/Revision.cls")
	db := filepath.Join(t.TempDir(), "saved.db")
	store, err := storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { store.Close() }()
	org := testOrg()
	s := deployServer(t, root, &org, store)
	const named = `{"checkOnly":false,"testLevel":"RunSpecifiedTests","runTests":["RevisionTest"],"rollbackOnError":true}`
	const noTests = `{"checkOnly":false,"testLevel":"NoTestRun"}`
	job := deployJob(t, s, noTests, map[string]string{"Revision": current, "RevisionTest": test, "RevisionEndpoint": endpoint}, map[string]string{"SetRevision": trigger}, map[string]string{"Rows": "Name\nnew\n"})
	if job.status() != "Succeeded" {
		t.Fatalf("save: %+v", job.Failures)
	}
	ids := map[string]any{}
	check := func() {
		t.Helper()
		base := gateBase("67") + "tooling/"
		for _, tc := range []struct{ kind, name, body string }{{"ApexClass", "Revision", current}, {"ApexTrigger", "SetRevision", trigger}} {
			r := s.send("GET", base+"query?q="+url.QueryEscape("SELECT Id, Name, Body, ApiVersion FROM "+tc.kind+" WHERE Name='"+tc.name+"'"), nil, nil)
			rows, _ := gateObject(r.data)["records"].([]any)
			if r.code != 200 || len(rows) != 1 {
				t.Fatalf("%s query: HTTP %d %s", tc.kind, r.code, r.raw)
			}
			row := gateObject(rows[0])
			if row["Body"] != tc.body || row["ApiVersion"] != float64(67) || row["Id"] == nil || (ids[tc.name] != nil && ids[tc.name] != row["Id"]) {
				t.Fatalf("%s readback: %v", tc.name, row)
			}
			ids[tc.name] = row["Id"]
		}
		if got := s.send("GET", "/services/apexrest/revision", nil, nil); got.code != 200 || strings.TrimSpace(string(got.raw)) != "2" {
			t.Fatalf("deployed REST endpoint: HTTP %d %s", got.code, got.raw)
		}
		anon := "System.assertEquals(2, Revision.value()); Account a = new Account(Name='a'); insert a; System.assertEquals('2',[SELECT Description FROM Account WHERE Id=:a.Id].Description);"
		r := s.send("GET", base+"executeAnonymous?anonymousBody="+url.QueryEscape(anon), nil, nil)
		if r.code != 200 || gateObject(r.data)["success"] != true {
			t.Fatalf("execute saved class and trigger: HTTP %d %s", r.code, r.raw)
		}
		run := deployJob(t, s, `{"checkOnly":true,"testLevel":"RunSpecifiedTests","runTests":["RevisionTest"]}`, nil, nil, map[string]string{"Unrelated": "x"})
		if run.status() != "Succeeded" || run.Tests == nil || run.Tests.completed != 1 {
			t.Fatalf("saved test: %+v, %+v", run.Tests, run.Failures)
		}
	}
	check()
	for _, source := range []string{old, strings.Replace(old, "return 1", "return invalidValue", 1)} {
		bad := deployJob(t, s, named, map[string]string{"Revision": source}, map[string]string{"SetRevision": strings.Replace(trigger, "String.valueOf(Revision.value())", "'failed'", 1)}, map[string]string{"Rows": "BadField\nbad\n"})
		if bad.status() != "Failed" {
			t.Fatal("bad revision accepted")
		}
		check()
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != old {
		t.Fatal("deploy changed project file")
	}
	if err := s.server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.OpenSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	s = deployServer(t, root, &loaded, store)
	check()

	// A project reload picks up other edits but keeps the saved override.
	writeServerTestFile(t, file, strings.Replace(old, "return 1", "return 3", 1))
	writeServerTestFile(t, filepath.Join(filepath.Dir(file), "Added.cls"), "public class Added { public static Integer value() { return 4; } }")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	objects, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.server.ReloadProjectState(source, typesys.Build(p, objects), nil, nil); err != nil {
		t.Fatal(err)
	}
	check()
	if got := s.send("GET", gateBase("67")+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape("System.assertEquals(4,Added.value());"), nil, nil); gateObject(got.data)["success"] != true {
		t.Fatalf("other project change unavailable: %s", got.raw)
	}
}

func TestMetadataDeployOrgTests(t *testing.T) {
	for _, level := range []string{"RunLocalTests", "RunAllTestsInOrg"} {
		t.Run(level, func(t *testing.T) {
			root := deployProject(t, map[string]string{
				"classes/ExistingTest.cls": "@IsTest private class ExistingTest { @IsTest static void existing() { System.assert(true); } }",
			})
			org := testOrg()
			s := deployServer(t, root, &org, nil)
			opts := `{"checkOnly":false,"rollbackOnError":true,"testLevel":"` + level + `"}`
			classes := map[string]string{
				"Score":     "public class Score { public static Integer points() { return 10; } }",
				"ScoreTest": "@IsTest private class ScoreTest { @IsTest static void checkPoints() { System.assertEquals(10,Score.points()); } }",
			}
			good := deployJob(t, s, opts, classes, nil, nil)
			if good.status() != "Succeeded" || good.Tests == nil || good.Tests.completed != 2 {
				t.Fatalf("org and package tests: %+v, %+v", good.Failures, good.Tests)
			}
			bad := deployJob(t, s, opts, map[string]string{"Score": strings.Replace(classes["Score"], "10", "9", 1)}, nil, nil)
			if bad.status() != "Failed" || bad.Tests == nil || bad.Tests.total != 2 || bad.Tests.errors != 1 {
				t.Fatalf("replacement: %+v, %+v", bad.Failures, bad.Tests)
			}
			low := deployJob(t, s, opts, map[string]string{"Unused": "public class Unused { public static Integer none() {\n Integer n = 0;\n return n;\n} }"}, nil, nil)
			if low.status() != "Failed" || low.Tests == nil || low.Tests.completed != 2 || len(low.Tests.warnings) != 1 {
				t.Fatalf("coverage: %+v, %+v", low.Failures, low.Tests)
			}
		})
	}
}

func TestMetadataDeployStoreFailureLeavesRuntime(t *testing.T) {
	root := deployProject(t, map[string]string{"classes/Revision.cls": "public class Revision { public static Integer value() { return 1; } }"})
	org := testOrg()
	saves := 0
	store := asyncSaveFunc(func(next storage.OrgState) error {
		saves++
		if saves == 1 {
			return (&failingStore{}).Save(next)
		}
		return nil
	})
	s := deployServer(t, root, &org, store)
	before, index := s.server.runtime, s.server.Index
	body := deployPackageBody(t, "67.0", `{"testLevel":"NoTestRun"}`, map[string]string{"Revision": "public class Revision { public static Integer value() { return 2; } }"}, map[string]string{"MarkAccount": "trigger MarkAccount on Account (before insert) { Trigger.new[0].Description = 'changed'; }"}, map[string]string{"Rejected": "wrong"})
	r := s.send("POST", gateBase("67")+"metadata/deployRequest", body, map[string]string{"Content-Type": "multipart/form-data; boundary=B"})
	if r.code != 500 || saves != 1 || len(s.server.metadataJobs) != 0 || len(org.Metadata.ToolingRecords) != 0 || s.server.runtime != before || s.server.Index != index || len(s.server.toolingSources) != 0 {
		t.Fatalf("failed save changed state: HTTP %d, %s", r.code, r.raw)
	}
	if _, found := resourceForName(org.Metadata.StaticResources, "Rejected"); found {
		t.Fatal("saved rejected resource")
	}
	if got := s.send("GET", gateBase("67")+"tooling/executeAnonymous?anonymousBody="+url.QueryEscape("System.assertEquals(1,Revision.value());"), nil, nil); gateObject(got.data)["success"] != true {
		t.Fatalf("previous runtime unavailable: %s", got.raw)
	}
}

// Preserve the local behavior for malformed option types outside the captures.
func TestMetadataDeployUnrecognizedOptionTypes(t *testing.T) {
	org := testOrg()
	s := &gatePageState{server: New(&org)}
	defer s.server.Close()
	for _, opts := range []string{`{"checkOnly":true,"testLevel":7}`, `{"checkOnly":true,"runTests":false}`} {
		job := deployJob(t, s, opts, nil, nil, map[string]string{"Unchanged": "body"})
		if job.status() != "Succeeded" || !job.CheckOnly || job.Tests != nil {
			t.Fatalf("options %s: %+v", opts, job)
		}
	}
}
