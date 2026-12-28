package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
)

func subscriberSaveProject(t *testing.T, body string) string {
	t.Helper()
	root := ownedOverloadSourceProject(t, `public class Publisher {
  public class Worker implements Queueable {
   public void execute(QueueableContext c) { insert new Account(Name='Child'); }
  }
  public class Failing implements Queueable {
   public void execute(QueueableContext c) { throw new IllegalArgumentException('worker failure'); }
  }
  @future public static void later() {
   insert new Account(Name='Publisher');
   EventBus.publish(new Signal__e());
  }
 }`, "Publisher", "68.0")
	dir := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(dir, "objects/Signal__e/Signal__e.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Signal</label><pluralLabel>Signals</pluralLabel><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`)
	writeTestFile(t, filepath.Join(dir, "objects/Signal__e/fields/Target__c.field-meta.xml"), `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Target__c</fullName><label>Target</label><length>18</length><type>Text</type></CustomField>`)
	if body == "" {
		return root
	}
	trigger := filepath.Join(dir, "triggers/Receive.trigger")
	writeTestFile(t, trigger, `trigger Receive on Signal__e (after insert) { `+body+` }`)
	writeTestFile(t, trigger+"-meta.xml", `<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>`)
	return root
}

const subscriberWithChild = `insert new Account(Name='Subscriber'); System.enqueueJob(new Publisher.Worker());`

func TestExecSubscriberSnapshotRollback(t *testing.T) {
	root := subscriberSaveProject(t, subscriberWithChild)
	path := filepath.Join(t.TempDir(), "org.sqlite")
	requireExecFutureProbe(t, root, path, "insert new Account(Name='Earlier');")
	requireExecFutureProbe(t, root, path, `Savepoint s = Database.setSavepoint();
 EventBus.publish(new Signal__e()); Database.rollback(s);
 insert new Account(Name='Later');`)
	requireExecFutureProbe(t, root, path, `System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='Subscriber']);
 System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='Child']);
 System.assertEquals(2,[SELECT COUNT() FROM Account]);`)
}

func TestExecSubscriberLookupCommit(t *testing.T) {
	root := subscriberSaveProject(t, `insert new Contact(LastName='Dependent',AccountId=Trigger.new[0].Target__c);`)
	const publish = `Account parent = new Account(Name='Publisher'); insert parent;
 EventBus.publish(new Signal__e(Target__c=parent.Id));`
	for _, mode := range []string{"accepted", "rejected", "existing"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "org.sqlite")
			requireExecFutureProbe(t, root, path, "insert new Account(Name='Earlier');")
			if mode == "accepted" {
				requireExecFutureProbe(t, root, path, publish)
				requireExecFutureProbe(t, root, path, `Account a = [SELECT Id FROM Account WHERE Name='Publisher']; System.assertEquals(a.Id,[SELECT AccountId FROM Contact WHERE LastName='Dependent'].AccountId);`)
				return
			}
			db := rejectAsyncRecordInsert(t, path, `NEW.object_name='Account' AND NEW.record_json ->> '$.fields.Name.string'='Publisher'`)
			source := publish
			if mode == "existing" {
				source = `insert new Account(Name='Publisher'); Account a = [SELECT Id FROM Account WHERE Name='Earlier']; EventBus.publish(new Signal__e(Target__c=a.Id));`
			}
			code, out := runExecFutureProbe(t, root, path, source)
			if code == 0 || !strings.Contains(out, "injected async save failure") {
				t.Fatalf("expected rejected publisher, exit %d: %s", code, out)
			}
			var rows int
			if err := db.QueryRow("SELECT COUNT(*) FROM records WHERE object_name='Contact'").Scan(&rows); err != nil {
				t.Fatal(err)
			}
			want := 0
			if mode == "existing" {
				want = 1
			}
			if rows != want {
				t.Errorf("committed contacts = %d, want %d", rows, want)
			}
		})
	}
}

func TestExecSubscriberRejectedChild(t *testing.T) {
	root := subscriberSaveProject(t, subscriberWithChild)
	path := filepath.Join(t.TempDir(), "org.sqlite")
	requireExecFutureProbe(t, root, path, "insert new Account(Name='Earlier');")
	db := rejectAsyncRecordInsert(t, path, `NEW.object_name='Account' AND NEW.record_json ->> '$.fields.Name.string'='Child'`)
	code, out := runExecFutureProbe(t, root, path, "Publisher.later();")
	if code == 0 || !strings.Contains(out, "injected async save failure") {
		t.Fatalf("expected rejected child, exit %d: %s", code, out)
	}
	var active int
	if err := db.QueryRow(`SELECT count(*) FROM records WHERE object_name='AsyncApexJob'
 AND record_json ->> '$.fields.Status.string' IN ('Queued','Processing')`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Errorf("found %d stranded jobs", active)
	}
}

func TestExecImmediateFlowSaveFailure(t *testing.T) {
	root := subscriberSaveProject(t, "")
	writeTestFile(t, filepath.Join(root, "force-app/main/default/flows/Receive.flow-meta.xml"), `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
 <apiVersion>68.0</apiVersion><label>Receive</label><processType>AutoLaunchedFlow</processType>
 <recordCreates><name>Write</name><label>Write</label><inputAssignments><field>Name</field><value><elementReference>$Record.Target__c</elementReference></value></inputAssignments><object>Account</object></recordCreates>
 <start><connector><targetReference>Write</targetReference></connector><object>Signal__e</object><triggerType>PlatformEvent</triggerType></start>
 <status>Active</status></Flow>`)
	path := filepath.Join(t.TempDir(), "org.sqlite")
	requireExecFutureProbe(t, root, path, "insert new Account(Name='Earlier');")
	rejectAsyncRecordInsert(t, path, `NEW.object_name='Account' AND NEW.record_json ->> '$.fields.Name.string'='Publisher'`)
	code, out := runExecFutureProbe(t, root, path, `insert new Account(Name='Publisher'); EventBus.publish(new Signal__e(Target__c='Flow subscriber'));`)
	if code == 0 || !strings.Contains(out, "injected async save failure") {
		t.Fatalf("expected rejected publisher, exit %d: %s", code, out)
	}
	requireExecFutureProbe(t, root, path, `System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='Flow subscriber']);
 System.assertEquals(0,[SELECT COUNT() FROM Account WHERE Name='Publisher']);`)
}

func TestExecSubscriberChildException(t *testing.T) {
	root := subscriberSaveProject(t, `System.enqueueJob(new Publisher.Failing());`)
	path := filepath.Join(t.TempDir(), "org.sqlite")
	requireExecFutureProbe(t, root, path, "Publisher.later();")
	requireExecFutureProbe(t, root, path, `System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Publisher']);
 System.assertEquals(1, [SELECT COUNT() FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Failed']);`)
}
