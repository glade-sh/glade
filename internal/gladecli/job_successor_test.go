package gladecli

import (
	"path/filepath"
	"testing"
)

func TestScheduledNameAtNextCallback(t *testing.T) {
	for _, tc := range []struct{ kind, submit, marker string }{
		{"batch", "System.scheduleBatch(new First(),'nightly',1);", "submitted"},
		{"once", "System.schedule('nightly','0 0 1 1 1 ? 2098',new First());", "submitted"},
		{"repeat", "System.schedule('nightly','0 0 * * * ?',new First());", "reserved"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, `public class First implements Database.Batchable<SObject>, Schedulable {
                public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Contact()};}
                public void execute(Database.BatchableContext c,List<SObject> rows){}
                public void finish(Database.BatchableContext c){System.enqueueJob(new Relay());}
                public void execute(SchedulableContext c){System.enqueueJob(new Relay());}
                public class Relay implements Queueable {
                    public void execute(QueueableContext c){
                        try {
                            System.scheduleBatch(new NextBatch(),'nightly',5);
                            insert new Account(Name='submitted');
                        } catch (AsyncException e) {
                            System.assert(e.getMessage().contains('already scheduled'));
                            insert new Account(Name='reserved');
                        }
                    }
                }
            }`, "First", "68.0")
			class := filepath.Join(root, "force-app/main/default/classes/NextBatch.cls")
			writeTestFile(t, class, `public class NextBatch implements Database.Batchable<SObject> {
                public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Account(Name='next')};}
                public void execute(Database.BatchableContext c,List<SObject> rows){insert rows;}
                public void finish(Database.BatchableContext c){}
            }`)
			writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
			db := filepath.Join(root, "state.sqlite")
			requireExecFutureProbe(t, root, db, tc.submit)
			requireSavedSchedule(t, root, db)
			requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='"+tc.marker+"']);")
			if tc.marker == "submitted" {
				requireSavedSchedule(t, root, db)
				requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='next']);")
			}
		})
	}
}

func writeJobEvent(t *testing.T, root, behavior, body string) {
	t.Helper()
	dir := filepath.Join(root, "force-app/main/default")
	writeTestFile(t, filepath.Join(dir, "objects/Tick__e/Tick__e.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Tick</label><pluralLabel>Ticks</pluralLabel><publishBehavior>`+behavior+`</publishBehavior></CustomObject>`)
	trigger := filepath.Join(dir, "triggers/OnTick.trigger")
	writeTestFile(t, trigger, "trigger OnTick on Tick__e (after insert) {"+body+"}")
	writeTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>")
}

// NATIVE batch_event_async/org.tsv:18,98,1458 istest 62.0,67.0,68.0
// The worker must keep the publisher and subscriber separate.
func TestDelayedPublisherIdentity(t *testing.T) {
	for _, tc := range []struct{ kind, submit, behavior string }{
		{"batch", "System.scheduleBatch(new PublishWork(),'send',1);", "PublishAfterCommit"},
		{"immediate", "System.scheduleBatch(new PublishWork(),'send',1);", "PublishImmediately"},
		{"schedule", "System.schedule('send','0 0 * * * ?',new PublishWork());", "PublishAfterCommit"},
		{"queue", "System.enqueueJob(new PublishWork.Ready(),1);", "PublishAfterCommit"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, `public class PublishWork implements Database.Batchable<SObject>,Schedulable {
                Id owner=UserInfo.getUserId();
                public void send(){
                    System.assertEquals(owner,UserInfo.getUserId());
                    EventBus.publish(new Tick__e());
                    System.assertEquals(owner,UserInfo.getUserId());
                    insert new Account(Name='publisher');
                }
                public class Ready implements Queueable {
                    PublishWork work=new PublishWork();
                    public void execute(QueueableContext c){work.send();}
                }
                public void execute(SchedulableContext c){send();}
                public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Contact()};}
                public void execute(Database.BatchableContext c,List<SObject> scope){send();}
                public void finish(Database.BatchableContext c){}
            }`, "PublishWork", "68.0")
			writeJobEvent(t, root, tc.behavior, "insert new Account(Name=UserInfo.getUserType());")
			db := filepath.Join(root, "state.sqlite")
			requireExecFutureProbe(t, root, db, tc.submit)
			deliverClockWork(t, root, db)
			requireExecFutureProbe(t, root, db, `
                System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='publisher']);
                System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='AutomatedProcess']);
            `)
		})
	}
}
