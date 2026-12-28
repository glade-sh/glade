package gladecli

import (
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

// NATIVE g2p_events/org.tsv:210 anonymous 68.0. Full saves and restarts are local.
func TestToolingSubscriberAfterServerSave(t *testing.T) {
	root := ownedOverloadSourceProject(t, `public class SubscriberWork implements Database.Batchable<SObject> {
        Id owner=UserInfo.getUserId();
        public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Contact()};}
        public void execute(Database.BatchableContext c,List<SObject> scope){
            System.assertEquals(owner,UserInfo.getUserId());
            insert new Account(Name=UserInfo.getUserType());
        }
        public void finish(Database.BatchableContext c){}
    }`, "SubscriberWork", "68.0")
	writeJobEvent(t, root, "PublishAfterCommit", "System.scheduleBatch(new SubscriberWork(),'subscriber',1);")
	db := filepath.Join(root, "state.sqlite")
	initial := (&foreignCommitServer{t: t, root: root, db: db}).beside()
	initial.mustInsert("Contact", `{"LastName":"Earlier"}`)
	initial.handler.Close()
	h := initial.beside()
	publish := "/services/data/v68.0/tooling/executeAnonymous/?anonymousBody=" + url.QueryEscape("EventBus.publish(new Tick__e());")
	res := h.call(h.handler, http.MethodGet, publish, "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"success":true`) {
		t.Fatalf("Tooling publish failed, status %d", res.Code)
	}
	h.handler.Close()
	deliverClockWork(t, root, db)
	requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='AutomatedProcess']);")
}

// NATIVE apex_release_gates/org.tsv:767-772 anonymous 62.0. Check the saved
// state before the next tick and let an unrelated job follow it.
func TestPageChangesSavedSchedule(t *testing.T) {
	for _, tc := range []struct{ kind, submit string }{
		{"batch", "System.scheduleBatch(new ClockWork(),'hold',1);"},
		{"schedule", "System.schedule('hold','0 0 * * * ?',new ClockWork());"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := ownedOverloadSourceProject(t, clockWork, "ClockWork", "68.0")
			dir := filepath.Join(root, "force-app/main/default")
			writeTestFile(t, filepath.Join(dir, "classes/ChangeClock.cls"), `public class ChangeClock {
                public PageReference pause(){ System.pauseJobByName('hold'); return null; }
                public PageReference resume(){ System.resumeJobByName('hold'); return null; }
            }`)
			writeTestFile(t, filepath.Join(dir, "classes/ChangeClock.cls-meta.xml"), "<ApexClass><apiVersion>67.0</apiVersion></ApexClass>")
			for _, action := range []string{"pause", "resume"} {
				page := filepath.Join(dir, "pages", action+".page")
				writeTestFile(t, page, `<apex:page controller="ChangeClock" action="{!`+action+`}">Changed</apex:page>`)
				writeTestFile(t, page+"-meta.xml", "<ApexPage><apiVersion>67.0</apiVersion><label>Clock</label></ApexPage>")
			}
			db := filepath.Join(root, "state.sqlite")
			requireExecFutureProbe(t, root, db, tc.submit+"System.enqueueJob(new ClockWork.Ready(),2);")
			h := (&foreignCommitServer{t: t, root: root, db: db}).beside()
			change := func(action, state string) {
				t.Helper()
				res := h.call(h.handler, http.MethodGet, "/apex/"+action, "")
				if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Changed") {
					t.Fatalf("page %s failed: HTTP %d", action, res.Code)
				}
				saved := readClockDB(t, db)
				if saved.LocalJobCount() != 2 || len(saved.Objects["CronTrigger"].Records) != 1 {
					t.Fatal("lost saved work")
				}
				for _, row := range saved.Objects["CronTrigger"].Records {
					if got := row.Fields["State"].String; got != state {
						t.Errorf("after %s, disk says %s, want %s", action, got, state)
					}
				}
			}
			change("pause", "PAUSED")
			h.handler.Close()
			// Start from a paused disk row even when the first page lost its edit.
			for _, row := range readClockDB(t, db).Objects["CronTrigger"].Records {
				if row.Fields["State"].String == "WAITING" {
					requireExecFutureProbe(t, root, db, "System.pauseJobByName('hold');")
				}
			}
			h = h.beside()
			change("resume", "WAITING")
			at := time.Now().Add(3 * time.Hour)
			for i := 0; i < 2; i++ {
				if ran, err := h.handler.RunDueJob(at); !ran || err != nil {
					t.Fatalf("tick %d: ran=%v err=%v", i, ran, err)
				}
			}
			h.handler.Close()
			requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='ready']); System.assertEquals(2,[SELECT COUNT() FROM Account]);")
		})
	}
}

func TestStandaloneAnonymousWorker(t *testing.T) {
	for _, tc := range []struct{ kind, source string }{
		{"schedule", `class Tick implements Schedulable {
            public void execute(SchedulableContext c){insert new Account(Name='tick');}
        }
        System.schedule('tick','0 0 * * * ?',new Tick());`},
		{"queue", `class Tick implements Queueable {
            public void execute(QueueableContext c){insert new Account(Name='tick');}
        }
        System.enqueueJob(new Tick(),1);`},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			db := filepath.Join(root, "state.sqlite")
			if err := runExec(t.Context(), []string{"--db", db, tc.source}, io.Discard); err != nil {
				t.Fatal(err)
			}
			saved := readClockDB(t, db)
			due := time.Now().Add(2 * time.Hour)
			if saved.LocalJobCount() != 1 || saved.LocalJob(saved.DueLocalJob(due)).Declarations == "" || len(saved.Objects["Account"].Records) != 0 {
				t.Fatal("expected one waiting inline callback")
			}
			h, err := server.NewRestartingServer(func() (*server.Server, error) {
				return startDBServer(io.Discard, db, ".", func(*server.Server) error { return nil })
			})
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			if n, available := h.LocalJobStatus(); n != 1 || !available {
				t.Errorf("startup reports %d jobs, available=%t", n, available)
			}
			if ran, err := h.RunDueJob(due); !ran || err != nil {
				t.Fatalf("standalone callback: ran=%v err=%v", ran, err)
			}
			if ran, err := h.RunDueJob(due); ran || err != nil {
				t.Fatalf("repeat claim: ran=%v err=%v", ran, err)
			}
			rows := readClockDB(t, db).Objects["Account"].Records
			if len(rows) != 1 {
				t.Fatalf("got %d callback writes", len(rows))
			}
			for _, row := range rows {
				if name := row.Fields["Name"]; name.Kind != storage.ValueString || name.String != "tick" {
					t.Fatal("wrong callback write")
				}
			}
		})
	}
}
