package gladecli

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func localJobServer(t *testing.T, root string) *server.RestartingServer {
	t.Helper()
	return localJobServerAt(t, root, filepath.Join(root, "state.sqlite"))
}

func localJobServerAt(t *testing.T, root, path string) *server.RestartingServer {
	t.Helper()
	h, err := server.NewRestartingServer(func() (*server.Server, error) {
		return startDBServer(io.Discard, path, root, func(s *server.Server) error {
			idx, err := loadIndex(root)
			if err != nil {
				return err
			}
			return s.SetProjectIndex(idx)
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close() })
	return h
}

// Run a saved schedule once, checking the boundary on both sides of its due time.
func runSavedSchedule(t *testing.T, root, path string) error {
	t.Helper()
	org, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if org.LocalJobCount() != 1 {
		t.Fatalf("saved jobs = %d, want one", org.LocalJobCount())
	}
	id := org.DueLocalJob(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC))
	job := org.LocalJob(id)
	if job.Trigger == "" || job.Due.IsZero() {
		t.Fatal("missing scheduled callback")
	}
	h := localJobServerAt(t, root, path)
	if ran, err := h.RunDueJob(job.Due.Add(-time.Nanosecond)); ran || err != nil {
		t.Fatalf("early tick = %t, %v", ran, err)
	}
	ran, err := h.RunDueJob(job.Due)
	if !ran {
		t.Fatalf("missed scheduled callback: %v", err)
	}
	if again, second := h.RunDueJob(job.Due); again || second != nil {
		t.Fatalf("duplicate tick = %t, %v", again, second)
	}
	return err
}

func requireSavedSchedule(t *testing.T, root, path string) {
	t.Helper()
	if err := runSavedSchedule(t, root, path); err != nil {
		t.Fatal(err)
	}
}

func waitForJobFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("job process did not reach barrier")
}

func TestLocalJobsAcrossServers(t *testing.T) {
	due := time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)
	if root := os.Getenv("GLADE_JOB_TEST_ROOT"); root != "" {
		h := localJobServer(t, root)
		writeTestFile(t, filepath.Join(root, os.Getenv("GLADE_JOB_TEST_READY")), "")
		waitForJobFile(t, filepath.Join(root, "start"))
		ran, err := h.RunDueJob(due)
		if err != nil {
			t.Fatal(err)
		}
		if ran {
			writeTestFile(t, filepath.Join(root, os.Getenv("GLADE_JOB_TEST_READY")+".ran"), "")
		}
		return
	}
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/DelayedWork.cls")
	writeTestFile(t, class, `public class DelayedWork implements Queueable {
 private List<String> names;
 private List<String> same;
 private Id owner;
 public DelayedWork(String tag) { names=new List<String>{tag}; same=names; owner=UserInfo.getUserId(); }
 public void execute(QueueableContext context) {
   names.add('more');
   System.assertEquals(2,same.size());
   System.assertEquals(owner,UserInfo.getUserId());
   insert new Account(Name=names[0]);
   if (names[0]=='fail') {
     System.enqueueJob(new DelayedWork('child'),1);
     throw new IllegalArgumentException('failed job');
   }
 }
 public class Timer implements Schedulable {
   private Boolean fail;
   public Timer(Boolean fail){this.fail=fail;}
   public void execute(SchedulableContext context) {
     insert new Account(Name='scheduled');
     if (fail) {throw new IllegalArgumentException('schedule failed');}
   }
 }
 }`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	db := filepath.Join(root, "state.sqlite")
	run := func(source string) string {
		t.Helper()
		var out bytes.Buffer
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, source}, &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	// Open a server before submission. Its next tick must replace it.
	h := localJobServer(t, root)
	out := run(`System.enqueueJob(new DelayedWork('first'),1);`)
	if !strings.Contains(out, "1 job waiting") || !strings.Contains(out, "glade server --db") {
		t.Fatalf("exec summary: %s", out)
	}
	if ran, err := h.RunDueJob(time.Now().Add(-time.Minute)); ran || err != nil {
		t.Fatalf("early tick = %t, %v", ran, err)
	}
	var cmds []*exec.Cmd
	for _, name := range []string{"one", "two"} {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLocalJobsAcrossServers$")
		cmd.Env = append(os.Environ(), "GLADE_JOB_TEST_ROOT="+root, "GLADE_JOB_TEST_READY="+name)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds = append(cmds, cmd)
		waitForJobFile(t, filepath.Join(root, name))
	}
	writeTestFile(t, filepath.Join(root, "start"), "")
	for _, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	winners, err := filepath.Glob(filepath.Join(root, "*.ran"))
	if err != nil || len(winners) != 1 {
		t.Fatalf("workers that ran = %d, %v", len(winners), err)
	}
	run(`System.assertEquals(1,[SELECT count() FROM Account WHERE Name='first']);
 System.enqueueJob(new DelayedWork('fail'),1);
 System.schedule('later','0 0 0 1 1 ? 2099',new DelayedWork.Timer(false));
 System.schedule('failure','0 0 0 1 1 ? 2099',new DelayedWork.Timer(true));
 System.enqueueJob(new DelayedWork('cancel'),1);
 System.schedule('cancel','0 0 0 1 1 ? 2099',new DelayedWork.Timer(false));`)
	run(`System.abortJob([SELECT Id FROM AsyncApexJob WHERE JobType='Queueable' AND Status='Queued' ORDER BY Id DESC LIMIT 1].Id);
 System.abortJob([SELECT Id FROM CronTrigger WHERE CronJobDetail.Name='cancel' LIMIT 1].Id);`)
	loaded := localJobServer(t, root)
	for _, disabled := range []bool{true, false} {
		var notice bytes.Buffer
		startLocalJobs(&notice, loaded, disabled)()
		want := "3 delayed jobs wait in this database and run here"
		if disabled {
			want = "3 delayed jobs wait in this database. This worker is off (--no-jobs)"
		}
		if !strings.Contains(notice.String(), want) {
			t.Errorf("startup message = %q, want %q", notice.String(), want)
		}
	}
	for i, want := range []bool{true, true, true, false} {
		if ran, err := h.RunDueJob(due); err != nil || ran != want {
			t.Fatalf("due tick %d = %t, %v, want %t", i, ran, err, want)
		}
	}
	saved, err := storage.LoadSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	if saved.LocalJobCount() != 0 {
		t.Fatal("left pending work")
	}
	run(`System.assertEquals(1,[SELECT count() FROM Account WHERE Name='scheduled']);
 System.assertEquals(0,[SELECT count() FROM Account WHERE Name IN ('fail','child','cancel')]);
 System.assertEquals(1,[SELECT count() FROM AsyncApexJob WHERE Status='Failed' AND JobType='Queueable' AND NumberOfErrors=1]);
 System.assertEquals(1,[SELECT count() FROM AsyncApexJob WHERE Status='Failed' AND JobType='ScheduledApex' AND NumberOfErrors=1]);
 System.assertEquals(1,[SELECT count() FROM AsyncApexJob WHERE Status='Completed' AND JobType='ScheduledApex']);
 System.assertEquals(2,[SELECT count() FROM AsyncApexJob WHERE Status='Aborted']);
 System.assertEquals(2,[SELECT count() FROM CronTrigger WHERE State='COMPLETE' AND TimesTriggered=1 AND NextFireTime=null AND PreviousFireTime!=null]);`)
}

func TestLocalJobProcessHandoff(t *testing.T) {
	due := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if db := os.Getenv("GLADE_JOB_HANDOFF_DB"); db != "" {
		mode := os.Getenv("GLADE_JOB_HANDOFF_MODE")
		h, err := server.NewRestartingServer(func() (*server.Server, error) {
			return startDBServer(io.Discard, db, ".", func(s *server.Server) error {
				if index, err := loadIndex("."); err == nil {
					return s.SetProjectIndex(index)
				}
				return nil
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		defer h.Close()
		ran, err := h.RunDueJob(due)
		switch mode {
		case "missing":
			if err == nil || !strings.Contains(err.Error(), "project") || ran {
				t.Fatal("missing project was not reported")
			}
		case "failure":
			if err == nil {
				t.Fatal("expected a rejected callback save")
			}
		case "empty":
			if err != nil || ran {
				t.Fatalf("unexpected work %t %v", ran, err)
			}
		default:
			if err != nil || !ran {
				t.Fatalf("tick %t %v", ran, err)
			}
			if mode == "paced" {
				if ran, err := h.RunDueJob(due); err != nil || !ran {
					t.Fatal("sibling missed its turn")
				}
				for minute := 1; minute <= 101; minute++ {
					ran, err := h.RunDueJob(due.Add(time.Duration(minute) * time.Minute))
					if err != nil || ran != (minute <= 100) {
						t.Fatalf("minute %d, ran %t: %v", minute, ran, err)
					}
				}
			}
			if mode == "chain" {
				if ran, err = h.RunDueJob(due); err != nil || !ran {
					t.Fatal("sibling did not get the next turn")
				}
				if ran, err = h.RunDueJob(due.Add(time.Minute - time.Nanosecond)); err != nil || ran {
					t.Fatal("early successor")
				}
				if ran, err = h.RunDueJob(due.Add(time.Minute)); err != nil || !ran {
					t.Fatal("missing successor")
				}
			}
		}
		return
	}
	folder := t.TempDir()
	writeTestFile(t, filepath.Join(folder, "ParcelWork.cls"), `public class ParcelWork implements Queueable {
  public void execute(QueueableContext c){insert new Account(Name='wrong');}
 }`)
	for _, mode := range []string{"project", "refresh", "missing", "replaced", "reset", "import", "load", "failure", "chain", "runaway", "paced"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			db := filepath.Join(t.TempDir(), "state.sqlite")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			cls := filepath.Join(root, "force-app/main/default/classes/ParcelWork.cls")
			writeTestFile(t, cls, `public class ParcelWork implements Queueable {
    String tag;
    Blob bytesValue;
    transient String discarded;
    public ParcelWork(String name){
     tag=name;
     discarded='temporary-marker';
     bytesValue=EncodingUtil.convertFromHex('ff0080');
    }
    public void execute(QueueableContext c){
     if(tag=='paced'){System.enqueueJob(new ParcelWork(tag),1);return;}
     if(tag=='runaway'){System.enqueueJob(new ParcelWork(tag));return;}
     System.assertEquals(null,discarded);
     System.assertEquals('ff0080',EncodingUtil.convertToHex(bytesValue).toLowerCase());
     insert new Account(Name=tag);
     if(tag=='chain')System.enqueueJob(new ParcelWork('child'),1);
    }
   }`)
			writeTestFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
			source := "System.enqueueJob(new ParcelWork('" + mode + "'),1);"
			if mode == "chain" || mode == "runaway" || mode == "paced" {
				source += "System.enqueueJob(new ParcelWork('sibling'),1);"
			}
			if err := runExec(context.Background(), []string{"--project", root, "--db", db, source}, io.Discard); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(db)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(raw, []byte("temporary-marker")) {
				t.Error("transient state on disk")
			}
			change := func(query string) {
				conn, err := sql.Open("sqlite", db)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				if _, err = conn.Exec(query); err != nil {
					t.Fatal(err)
				}
			}
			legacy := mode == "replaced"
			child := func(mode string) {
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLocalJobProcessHandoff$")
				cmd.Dir = folder
				cmd.Env = append(os.Environ(), "GLADE_JOB_HANDOFF_DB="+db, "GLADE_JOB_HANDOFF_MODE="+mode)
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("child %s: %v %s", mode, err, out)
				}
				if legacy && !bytes.Contains(out, []byte("saved rows no longer match")) {
					t.Error("missing notice about a discarded payload")
				}
			}
			switch mode {
			case "refresh":
				writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/fields/Parcel__c.field-meta.xml"),
					`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Parcel__c</fullName><label>Parcel</label><type>Text</type><length>20</length></CustomField>`)
				child(mode)
			case "missing":
				if err := os.Rename(root, root+".away"); err != nil {
					t.Fatal(err)
				}
				defer os.Rename(root+".away", root)
				child(mode)
			case "reset", "import", "load":
				stored, err := storage.LoadSQLite(db)
				if err != nil {
					t.Fatal(err)
				}
				var fixture bytes.Buffer
				block := storage.FixtureObject{Name: "AsyncApexJob"}
				for id, row := range stored.Objects[block.Name].Records {
					block.Records = append(block.Records, storage.FixtureRecord{ID: id, Fields: row.Fields})
				}
				if err := storage.WriteFixture(&fixture, storage.Fixture{Version: storage.FixtureVersion, Objects: []storage.FixtureObject{block}}); err != nil {
					t.Fatal(err)
				}
				if mode == "load" {
					h := (&foreignCommitServer{t: t, root: root, db: db}).beside()
					if response := h.call(h.handler, "POST", foreignCommitREST+"glade/fixture?mode=replace", fixture.String()); response.Code != 200 {
						t.Fatalf("fixture load: HTTP %d", response.Code)
					}
				} else {
					if mode == "reset" {
						if err := runDB(t.Context(), []string{"reset", "--db", db, "--project", root}, io.Discard, io.Discard); err != nil {
							t.Fatal(err)
						}
					}
					path := filepath.Join(t.TempDir(), "data.json")
					writeTestFile(t, path, fixture.String())
					if err := runDB(t.Context(), []string{"seed", "--db", db, "--project", root, path}, io.Discard, io.Discard); err != nil {
						t.Fatal(err)
					}
				}
				child("empty")
			case "replaced":
				// A legacy writer round-trips the public row and loses the private identity.
				change(`update records set record_json=json_remove(cast(record_json as text),'$.localJobKey') where object_name='AsyncApexJob'`)
				child("empty")
			case "failure":
				change(`create table claims(status text)`)
				change(`create trigger track_claim after insert on records when NEW.object_name='AsyncApexJob'
					begin insert into claims values(json_extract(cast(NEW.record_json as text),'$.fields.Status.string')); end`)
				change(`create trigger reject_effect before insert on records when NEW.object_name='Account' begin select raise(abort,'rejected effect'); end`)
				child(mode)
				change("drop trigger reject_effect")
				child("empty")
			case "runaway":
				child(mode)
				child("sibling")
				child("empty")
			default:
				child(mode)
			}
			saved, err := storage.LoadSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			if mode == "missing" {
				want = 1
			}
			if saved.LocalJobCount() != want {
				t.Fatalf("waiting %d want %d", saved.LocalJobCount(), want)
			}
			names := map[string]bool{}
			for _, r := range saved.Objects["Account"].Records {
				names[r.Fields["Name"].String] = true
			}
			rows := saved.Objects["AsyncApexJob"].Records
			switch mode {
			case "failure":
				conn, err := sql.Open("sqlite", db)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				var status string
				if err := conn.QueryRow("select status from claims order by rowid limit 1").Scan(&status); err != nil || status != "Processing" {
					t.Fatalf("claim was not durable: %q, %v", status, err)
				}
				for _, r := range rows {
					if r.Fields["Status"].String != "Failed" || r.Fields["ExtendedStatus"].String == "" {
						t.Error("save failure was not recorded")
					}
				}
				fallthrough
			case "missing", "replaced", "reset", "import", "load":
				if len(names) != 0 {
					t.Error("unexpected callback")
				}
			case "chain":
				if !names["chain"] || !names["sibling"] || !names["child"] {
					t.Error("wrong chain")
				}
			case "runaway", "paced":
				failures := 0
				for _, r := range rows {
					if r.Fields["Status"].String == "Failed" && strings.Contains(r.Fields["ExtendedStatus"].String, "100") {
						failures++
					}
				}
				if failures != 1 || !names["sibling"] {
					t.Errorf("failures %d, sibling %t", failures, names["sibling"])
				}
			default:
				if !names[mode] || len(names) != 1 {
					t.Error("wrong project or payload")
				}
			}
		})
	}
}

func TestLocalJobWorkerFlags(t *testing.T) {
	if _, err := parseDevLWCOptions([]string{"--no-jobs"}); err != nil {
		t.Error(err)
	}
	var out bytes.Buffer
	for _, args := range [][]string{{"server", "--help"}, {"dev", "lwc", "--help"}} {
		out.Reset()
		if code := Run(context.Background(), args, &out, io.Discard); code != 0 || !strings.Contains(out.String(), "--no-jobs") {
			t.Errorf("%s needs worker help", args[0])
		}
	}
}

// An overdue schedule delivers once, with a new claim for the first future
// firing. Mutations of the callback receiver stay in that invocation.
func TestOverdueScheduleKeepsSubmittedState(t *testing.T) {
	root := delayedProject(t, `
 public void execute(QueueableContext c){}
 public class Timer implements Schedulable {
   Map<String,String> names=new Map<String,String>{'first'=>'original'};
   public void execute(SchedulableContext c){
     insert new Account(Name=names.get('first'));
     names.put('first','changed');
     if ([SELECT COUNT() FROM Account] == 2) {
       System.abortJob([SELECT Id FROM CronTrigger WHERE State='WAITING' LIMIT 1].Id);
     }
   }
 }`, "System.schedule('timer','0 0 * * * ?',new Work.Timer());")
	load := func() storage.OrgState {
		t.Helper()
		org, err := storage.LoadSQLite(filepath.Join(root, "state.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		return org
	}
	org := load()
	id := org.DueLocalJob(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC))
	first := org.LocalJob(id)
	if first.Key == "" || len(org.Objects["Account"].Records) != 0 {
		t.Fatal("schedule did not wait for its deadline")
	}
	h := localJobServer(t, root)
	tick := func(at time.Time, want bool) {
		t.Helper()
		if ran, err := h.RunDueJob(at); ran != want || err != nil {
			t.Fatalf("worker at %v ran=%t, want %t, err=%v", at, ran, want, err)
		}
	}
	late := first.Due.Add(3*time.Hour + time.Minute)
	tick(late, true)
	tick(late, false)
	org = load()
	second := org.LocalJob(id)
	if second.Key == "" || second.Key == first.Key || second.Trigger != first.Trigger || !second.Due.Equal(first.Due.Add(4*time.Hour)) {
		t.Fatal("next occurrence did not retain the schedule with a fresh claim")
	}
	tick(second.Due, true)
	tick(second.Due.Add(time.Hour), false)
	org = load()
	if org.LocalJobCount() != 0 || org.Objects["AsyncApexJob"].Records[id].Fields["Status"].String != "Aborted" {
		t.Fatal("callback cancellation did not end the schedule")
	}
	if len(org.Objects["Account"].Records) != 2 {
		t.Fatal("missed or repeated callback")
	}
	for _, row := range org.Objects["Account"].Records {
		if row.Fields["Name"].String != "original" {
			t.Error("callback receiver changed between occurrences")
		}
	}
}
