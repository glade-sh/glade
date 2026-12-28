package gladecli

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

const clockWork = `public virtual class ClockWork implements Schedulable, Database.Batchable<SObject> {
    public void execute(SchedulableContext c) { insert new Account(Name='alarm'); }
    public class Ready implements Queueable {
        public void execute(QueueableContext c) { insert new Account(Name='ready'); }
    }
    public Iterable<SObject> start(Database.BatchableContext c) {
        return new List<SObject>{new Account(Name='batch')};
    }
    public void execute(Database.BatchableContext c, List<SObject> rows) { insert rows; }
    public virtual void finish(Database.BatchableContext c) {}
}`

func readClockDB(t *testing.T, path string) storage.OrgState {
	t.Helper()
	org, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	return org
}

// NATIVE apex_release_gates/org.tsv:767-772 anonymous 62.0. Restart is local.
func TestPausedJobSurvivesRestart(t *testing.T) {
	for _, tc := range []struct{ kind, submit, resume, marker string }{
		{"hourly", "System.schedule('hold','0 0 * * * ?',new ClockWork())", "System.resumeJobByName('hold');", "alarm"},
		{"batch", "System.scheduleBatch(new ClockWork(),'hold',1)", "System.resumeJobById([SELECT Id FROM CronTrigger WHERE State='PAUSED' LIMIT 1].Id);", "batch"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, clockWork, "ClockWork", "68.0")
			path := filepath.Join(root, "state.sqlite")
			run := func(source string) { t.Helper(); requireExecFutureProbe(t, root, path, source) }
			run("Id hold=" + tc.submit + "; System.pauseJobById(hold); System.enqueueJob(new ClockWork.Ready(),2);")
			org := readClockDB(t, path)
			if org.LocalJobCount() != 2 {
				t.Errorf("saved %d jobs, want both", org.LocalJobCount())
			}
			late := time.Now().Add(3 * time.Hour)
			h := localJobServer(t, root)
			if ran, err := h.RunDueJob(late); !ran || err != nil {
				t.Fatalf("ready callback: %t %v", ran, err)
			}
			if ran, err := h.RunDueJob(late); ran || err != nil {
				t.Fatalf("paused callback: %t %v", ran, err)
			}
			h.Close()
			run("System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='ready']);" + tc.resume)
			requireSavedSchedule(t, root, path)
			run("System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='" + tc.marker + "']);")
		})
	}
}

func TestDelayedEventSubmitter(t *testing.T) {
	for _, tc := range []struct{ kind, submit string }{
		{"batch", "System.scheduleBatch(new EventWork(),'event',1);"},
		{"batchAfterSave", "System.scheduleBatch(new EventWork(),'event',1);"},
		{"schedule", "System.schedule('event','0 0 * * * ?',new EventWork());"},
		{"queue", "System.enqueueJob(new EventWork.Ready(),1);"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, `public class EventWork implements Database.Batchable<SObject>, Schedulable {
                Id owner=UserInfo.getUserId();
                private void done(){
                    System.assertEquals(owner,UserInfo.getUserId());
                    insert new Account(Name=UserInfo.getUserType());
                }
                public void execute(SchedulableContext c){done();}
                public class Ready implements Queueable {
                    EventWork work=new EventWork();
                    public void execute(QueueableContext c){work.done();}
                }
                public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Contact()};}
                public void execute(Database.BatchableContext c,List<SObject> scope){done();}
                public void finish(Database.BatchableContext c){}
            }`, "EventWork", "68.0")
			dir := filepath.Join(root, "force-app/main/default")
			writeTestFile(t, filepath.Join(dir, "objects/Tick__e/Tick__e.object-meta.xml"), `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><deploymentStatus>Deployed</deploymentStatus><eventType>HighVolume</eventType><label>Tick</label><pluralLabel>Ticks</pluralLabel><publishBehavior>PublishAfterCommit</publishBehavior></CustomObject>`)
			trigger := filepath.Join(dir, "triggers/OnTick.trigger")
			writeTestFile(t, trigger, "trigger OnTick on Tick__e (after insert) {"+tc.submit+"}")
			writeTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>")
			path := filepath.Join(root, "state.sqlite")
			requireExecFutureProbe(t, root, path, "EventBus.publish(new Tick__e());")
			if tc.kind == "batchAfterSave" {
				// An unrelated REST write saves the whole database before restart.
				writer := (&foreignCommitServer{t: t, root: root, db: path}).beside()
				writer.mustInsert("Contact", `{"LastName":"Other"}`)
				writer.handler.Close()
			}
			deliverClockWork(t, root, path)
			requireExecFutureProbe(t, root, path, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='AutomatedProcess']);")
		})
	}
}

// NATIVE inner_batchable_change_event_header/org.tsv:97,103 anonymous 62.0, 67.0
// A transient class cannot directly implement Database.Batchable. Inherit it.
func TestDelayedAnonymousDeclarations(t *testing.T) {
	for _, tc := range []struct{ kind, declaration, submit string }{
		{"schedule", "implements Schedulable { public void execute(SchedulableContext c){insert new Account(Name=new Marker().text());} }", "System.schedule('tick','0 0 * * * ?',new Tick());"},
		{"batch", "extends ClockWork { public override void finish(Database.BatchableContext c){insert new Account(Name=new Marker().text());} }", "System.scheduleBatch(new Tick(),'tick',1);"},
		{"queue", "implements Queueable { public void execute(QueueableContext c){insert new Account(Name=new Marker().text());} }", "System.enqueueJob(new Tick(),1);"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, clockWork, "ClockWork", "68.0")
			path := filepath.Join(root, "state.sqlite")
			requireExecFutureProbe(t, root, path, `
                class Marker {public String text(){return 'tick';}}
                class Tick `+tc.declaration+`
                insert new Account(Name='caller');
            `+tc.submit)
			deliverClockWork(t, root, path)
			requireExecFutureProbe(t, root, path, `
                System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='caller']);
                System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='tick']);
            `)
		})
	}
}

func deliverClockWork(t *testing.T, root, path string) {
	t.Helper()
	org := readClockDB(t, path)
	id := org.DueLocalJob(time.Now().Add(3 * time.Hour))
	job := org.LocalJob(id)
	if strings.Contains(job.Declarations, "caller") || strings.Contains(job.Declarations, "System.schedule(") {
		t.Fatal("stored anonymous statements outside the declarations")
	}
	if job.Key == "" || len(org.Objects["Account"].Records) > 1 {
		t.Fatal("expected pending work")
	}
	h := localJobServer(t, root)
	if ran, err := h.RunDueJob(job.Due); !ran || err != nil {
		t.Fatalf("due: %t %v", ran, err)
	}
	if ran, err := h.RunDueJob(job.Due); ran || err != nil {
		t.Fatalf("duplicate: %t %v", ran, err)
	}
	h.Close()
	org = readClockDB(t, path)
	if row := org.Objects["AsyncApexJob"].Records[id]; row.Fields["Status"].String == "Failed" {
		t.Fatalf("delivery failed: %s", row.Fields["ExtendedStatus"].String)
	}
}

func TestPendingBatchAbort(t *testing.T) {
	root := ownedOverloadSourceProject(t, clockWork, "ClockWork", "68.0")
	path := filepath.Join(root, "state.sqlite")
	requireExecFutureProbe(t, root, path, `System.scheduleBatch(new ClockWork(),'later',20);`)
	org := readClockDB(t, path)
	if org.LocalJobCount() != 1 || len(org.Objects["AsyncApexJob"].Records) != 0 {
		t.Error("expected one private pending batch")
	}
	requireExecFutureProbe(t, root, path, `
        Id pending=[SELECT Id FROM CronTrigger WHERE State='WAITING' LIMIT 1].Id;
        System.abortJob(pending);
        System.assertEquals(0,[SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex']);
    `)
	org = readClockDB(t, path)
	if org.LocalJobCount() != 0 {
		t.Error("abort retained the batch")
	}
}

func TestSelfPausedSchedule(t *testing.T) {
	root := delayedProject(t, `
        public void execute(QueueableContext c){}
        public class Timer implements Schedulable {
            public void execute(SchedulableContext c){
                System.pauseJobByName('hold');
                insert new Account(Name='paused');
            }
        }`, "System.schedule('hold','0 0 * * * ?',new Work.Timer());")
	path := filepath.Join(root, "state.sqlite")
	requireSavedSchedule(t, root, path)
	saved := readClockDB(t, path)
	if saved.LocalJobCount() != 1 || saved.DueLocalJob(time.Now().Add(24*time.Hour)) != "" {
		t.Fatal("self-pause lost on recurrence")
	}
	requireExecFutureProbe(t, root, path, `
        System.assertEquals(1,[SELECT COUNT() FROM CronTrigger WHERE State='PAUSED']);
        System.resumeJobByName('hold');
    `)
	requireSavedSchedule(t, root, path)
	requireExecFutureProbe(t, root, path, "System.assertEquals(2,[SELECT COUNT() FROM Account WHERE Name='paused']);")
}
