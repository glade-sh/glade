package gladecli

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// A SQLite fault in either transaction must leave the other on disk.
func TestExecImmediateEventSaveFailure(t *testing.T) {
	const publish = `insert new Account(Name='Publisher'); EventBus.publish(new Notice__e());`
	root := ownedOverloadSourceProject(t, `public class Sender implements Queueable {
		public class Child implements Queueable {
			public void execute(QueueableContext c) { insert new Account(Name='Child'); }
		}
		public void execute(QueueableContext c) { send(); }
		@future public static void later() { send(); }
		public static void send() { `+publish+` }
	}`, "Sender", "68.0")
	dir := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(dir, "objects/Notice__e/Notice__e.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Notice</label><pluralLabel>Notices</pluralLabel><publishBehavior>PublishImmediately</publishBehavior></CustomObject>`)
	trigger := filepath.Join(dir, "triggers/Receive.trigger")
	writeTestFile(t, trigger, `trigger Receive on Notice__e (after insert) {
		insert new Account(Name='Subscriber');
		System.enqueueJob(new Sender.Child());
	}`)
	writeTestFile(t, trigger+"-meta.xml", `<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>`)
	for _, route := range []struct{ name, source string }{
		{"direct", publish},
		{"queueable", "System.enqueueJob(new Sender());"},
		{"future", "Sender.later();"},
	} {
		for _, fault := range []struct{ reject, keep string }{
			{"Publisher", "Subscriber"}, {"Subscriber", "Publisher"}, {"Child", "Subscriber"},
		} {
			t.Run(route.name+"/"+fault.reject, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "org.sqlite")
				requireExecFutureProbe(t, root, path, "insert new Account(Name='Earlier');")
				db := rejectAsyncRecordInsert(t, path, fmt.Sprintf(`NEW.object_name = 'Account' AND NEW.record_json ->> '$.fields.Name.string' = '%s'`, fault.reject))
				code, out := runExecFutureProbe(t, root, path, route.source)
				if code == 0 || !strings.Contains(out, "injected async save failure") {
					t.Errorf("expected SQLite failure, got exit %d: %s", code, out)
				}
				// Some routes have no committed job and never install the object.
				var queued int
				if err := db.QueryRow(`SELECT count(*) FROM records WHERE object_name='AsyncApexJob'
					AND record_json ->> '$.fields.Status.string'='Queued'`).Scan(&queued); err != nil {
					t.Fatal(err)
				}
				if queued != 0 {
					t.Errorf("found %d stranded jobs", queued)
				}
				if fault.keep == "Subscriber" {
					var linked int
					if err := db.QueryRow(`SELECT count(*) FROM records job JOIN records class
						ON class.object_name='ApexClass' AND class.record_json ->> '$.id' = job.record_json ->> '$.fields.ApexClassId.id'
						WHERE job.object_name='AsyncApexJob' AND job.record_json ->> '$.fields.JobType.string'='Queueable'`).Scan(&linked); err != nil {
						t.Fatal(err)
					}
					want := 1
					if route.name == "queueable" {
						want++
					}
					if linked != want {
						t.Errorf("jobs linked to a saved class = %d, want %d", linked, want)
					}
				}
				children := 0
				if fault.reject == "Child" {
					var failed int
					if err := db.QueryRow(`SELECT count(*) FROM records WHERE object_name='AsyncApexJob'
						AND record_json ->> '$.fields.JobType.string'='Queueable'
						AND record_json ->> '$.fields.Status.string'='Failed'
						AND record_json ->> '$.fields.ExtendedStatus.string' LIKE '%injected async save failure%'`).Scan(&failed); err != nil {
						t.Fatal(err)
					}
					if failed != 1 {
						t.Errorf("failed child jobs = %d, want 1", failed)
					}
					requireExecFutureProbe(t, root, path, `System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='Publisher']);`)
				} else if fault.keep == "Subscriber" {
					children = 1
				}
				requireExecFutureProbe(t, root, path, fmt.Sprintf(`
					System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Earlier']);
					System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='%s']);
					System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='%s']);
					System.assertEquals(%d, [SELECT COUNT() FROM Account WHERE Name='Child']);
					insert new Account(Name='Next');
				`, fault.reject, fault.keep, children))
			})
		}
	}
}
