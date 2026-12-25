package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A test must not see how many events the tests before it on the same worker
// published.
func TestEventIDsDoNotDependOnEarlierTests(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	event := filepath.Join(root, "force-app/main/default/objects/Note__e")
	writeFile(t, filepath.Join(event, "Note__e.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Note</label><pluralLabel>Notes</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`)
	writeFile(t, filepath.Join(event, "fields/Text__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Text__c</fullName><label>Text</label><length>20</length><type>Text</type></CustomField>`)
	classes := filepath.Join(root, "force-app/main/default/classes")
	const publish = `
	static void publish() {
		System.debug(EventBus.publish(new Note__e(Text__c = 'a')).getId());
	}
	@IsTest static void first() { publish(); }
	@IsTest static void second() { publish(); }
	@IsTest static void third() { publish(); }
}`
	writeFile(t, filepath.Join(classes, "PlainNoteTest.cls"), "@IsTest private class PlainNoteTest {"+publish)
	writeFile(t, filepath.Join(classes, "SetupNoteTest.cls"), "@IsTest private class SetupNoteTest {\n\t@TestSetup static void setup() { insert new Account(Name = 'a'); }"+publish)
	seen := map[string][]string{}
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, lines []string) {
		if len(lines) != 1 {
			t.Errorf("%s.%s logged %q", class, method, lines)
			return
		}
		seen[lines[0]] = append(seen[lines[0]], class+"."+method)
	}})
	if got := run.Summary(); got.Passed != 6 {
		t.Fatalf("%+v %+v", got, run.Suites)
	}
	if len(seen) != 1 {
		t.Fatalf("the Id of the first event depends on the test: %v", seen)
	}
}

func TestRollbackRestoresEveryIDSequence(t *testing.T) {
	org := storage.NewOrgState()
	org.IDSequences = map[string]uint64{"Account": 4}
	journal := storage.NewIsolationJournal(&org)
	mark := markTestJournal(journal)
	org.IDSequences["Account"] = 9
	org.IDSequences["Note__e"] = 2
	if err := rollbackJournal(journal, mark, nil); err != nil {
		t.Fatal(err)
	}
	if len(org.IDSequences) != 1 || org.IDSequences["Account"] != 4 {
		t.Fatalf("sequences after the rollback: %v", org.IDSequences)
	}
}
