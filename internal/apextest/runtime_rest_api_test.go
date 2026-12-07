package apextest

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// This is a local runner-context test, not new Salesforce parity evidence.
func TestRuntimeRESTAPIContextAcrossSetupStaticAndCaches(t *testing.T) {
	restore := EnableDiskCacheForTesting()
	defer restore()
	InvalidateRuntimeCaches()
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"53.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/RuntimeContext.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>53.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/RuntimeContext.cls"), `@IsTest private class RuntimeContext {
 private static String initial = JSON.serialize(new Account(Id='001000000000001'));
 @TestSetup static void setup() { insert new Account(Name='context setup',Description=initial); }
 private static void verify(String version) {
  Account stored = [SELECT Description FROM Account WHERE Name='context setup' LIMIT 1];
  System.assert(stored.Description.contains('/services/data/v'+version+'/sobjects/Account/'),stored.Description);
  System.assert(initial.contains('/services/data/v'+version+'/sobjects/Account/'),initial);
  String current=JSON.serialize(new Account(Id='001000000000001'));
  System.assert(current.contains('/services/data/v'+version+'/sobjects/Account/'),current);
 }
 @IsTest static void defaultContext() { verify('68.0'); }
 @IsTest static void explicit65Context() { verify('65.0'); }
 @IsTest static void explicitContext() { verify('67.0'); }
}`)
	index := loadTestIndex(t, root)
	if index.Project.SourceAPIVersion != "53.0" {
		t.Fatalf("project API drift: %q", index.Project.SourceAPIVersion)
	}
	for _, typ := range index.Types {
		if typ.EffectiveAPIVersion != "53.0" {
			t.Fatalf("component API drift: %q", typ.EffectiveAPIVersion)
		}
	}
	key := RuntimeContentKey(index, nil)
	for _, step := range []struct {
		version, method string
		clear           bool
	}{
		{"", "defaultContext", false}, {"65.0", "explicit65Context", false}, {"67.0", "explicitContext", false}, {"", "defaultContext", false},
		{"67.0", "explicitContext", true}, {"", "defaultContext", false},
	} {
		if step.clear {
			InvalidateRuntimeCaches()
			if _, ok := tryLoadDiskRuntime(index); !ok {
				t.Fatal("disk restore prerequisite not established")
			}
		}
		run := Run(index, Options{RuntimeRESTAPIVersion: step.version, SelectedMethod: step.method, Parallelism: 1, PerfCounters: step.clear})
		if step.clear && SnapshotPerfCounters().Phases.DiskCacheHits != 1 {
			t.Fatalf("expected actual disk restore: %#v", SnapshotPerfCounters().Phases)
		}
		expected := step.version
		if expected == "" {
			expected = "68.0"
		}
		if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 || run.RuntimeRESTAPIVersion != expected {
			body, _ := json.Marshal(run)
			t.Fatalf("version %q method %s: %s", step.version, step.method, body)
		}
		if got := RuntimeContentKey(index, nil); got != key {
			t.Fatal("request context changed source compilation identity")
		}
		_, entry := runtimeFromIndex(index, newSourceCache())
		if got := entry.restored.CloneOrg().APIVersion; got != storage.DefaultRESTAPIVersion {
			t.Fatalf("cached template contaminated: %q", got)
		}
	}
	run := Run(index, Options{RuntimeRESTAPIVersion: "999.0", SelectedMethod: "explicitContext"})
	if summary := run.Summary(); summary.Total != 1 || summary.CompileErrors != 1 || summary.Passed != 0 {
		t.Fatalf("unsupported option ran methods: %#v", summary)
	}
	if !strings.Contains(run.Suites[0].Cases[0].Problem.Message, "unsupported REST API version") {
		t.Fatalf("wrong rejection: %#v", run)
	}
}

// The native apex-test capture in chunk-05.jsonl, rows 1247–1265, has the
// same parent and child REST references at every source API from 50 to 68.
func TestDefaultTestOrgQueriedSObjectReferences(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app/main/default/classes")
	writeFile(t, filepath.Join(dir, "ReferenceTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>50.0</apiVersion><status>Active</status></ApexClass>`)
	writeFile(t, filepath.Join(dir, "ReferenceTest.cls"), `@IsTest private class ReferenceTest {
 @IsTest static void queriedReferences() {
  Account parent = new Account(Name='ParentCo');
  insert parent;
  Contact child = new Contact(LastName='Kid', AccountId=parent.Id);
  insert child;
  Account queried = [SELECT Id, Name, (SELECT Id, LastName FROM Contacts) FROM Account WHERE Id=:parent.Id];
  String expected = '{"attributes":{"type":"Account","url":"/services/data/v68.0/sobjects/Account/' + parent.Id +
   '"},"Id":"' + parent.Id + '","Name":"ParentCo","Contacts":{"totalSize":1,"done":true,"records":[' +
   '{"attributes":{"type":"Contact","url":"/services/data/v68.0/sobjects/Contact/' + child.Id +
   '"},"AccountId":"' + parent.Id + '","Id":"' + child.Id + '","LastName":"Kid"}]}}';
  System.assertEquals(expected, JSON.serialize(queried));
 }
}`)
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"ReferenceTest"}, NoDiskCache: true, Parallelism: 1})
	if summary := run.Summary(); summary.Total != 1 || summary.Passed != 1 {
		body, _ := json.Marshal(run)
		t.Fatalf("queried reference assertion failed: %s", body)
	}
}
