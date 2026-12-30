package gladecli

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func delayedProject(t *testing.T, body, source string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	cls := filepath.Join(root, "force-app/main/default/classes/Work.cls")
	writeTestFile(t, cls, "public class Work implements Queueable {"+body+"}")
	writeTestFile(t, cls+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	if err := runExec(t.Context(), []string{"--project", root, "--db", filepath.Join(root, "state.sqlite"), source}, io.Discard); err != nil {
		t.Fatal(err)
	}
	return root
}

// jobAccounts returns the sorted names of the Accounts that the jobs saved.
func jobAccounts(org storage.OrgState) []string {
	var names []string
	for _, row := range org.Objects["Account"].Records {
		names = append(names, row.Fields["Name"].String)
	}
	slices.Sort(names)
	return names
}

// A key that changed after it was added keeps its place, and no entry is lost.
// The expectation is v0.5.4's queueable, no Salesforce row. The delayed job is
// held to the immediate one. Only the set of tokens differs from v0.5.4, whose
// copy of it did not find its own member.
func TestDelayedJobRebuildsCollections(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			root := delayedProject(t, `
 public class Token {public Boolean equals(Object other){return this===other;}}
 public class Bucket {
   Integer n;
   public Bucket(Integer i){n=i;}
   public Integer hashCode(){return n/2;}
   public Boolean equals(Object other){return other instanceof Bucket && ((Bucket)other).n==n;}
 }
 String name;
 Token token=new Token();
 Set<Token> tokens=new Set<Token>();
 Set<Token> alias;
 Map<Bucket,String> labels=new Map<Bucket,String>();
 Set<Bucket> buckets=new Set<Bucket>();
 Bucket first=new Bucket(2);
 Bucket second=new Bucket(5);
 Bucket third=new Bucket(7);
 public Work(String name){
   this.name=name;
   tokens.add(token);alias=tokens;
   labels.put(first,'a');labels.put(second,'b');labels.put(third,'c');
   buckets.add(first);buckets.add(second);buckets.add(third);
   second.n=3;third.n=2;
 }
 public void execute(QueueableContext c){
   String seen=tokens.contains(token)+' '+alias.contains(token);
   seen+=' '+buckets.size()+' '+buckets.contains(second)+' '+labels.size()+' '+String.join(labels.values(),'');
   seen+=' '+labels.get(first)+' '+labels.get(new Bucket(3))+' '+labels.get(third);
   insert new Account(Name=name+': '+seen);
 }`, "System.enqueueJob(new Work('immediate'));System.enqueueJob(new Work('delayed'),1);")
			h := localJobServer(t, root)
			if ran, err := h.RunDueJob(time.Now().Add(time.Hour)); err != nil || !ran {
				t.Fatalf("tick = %v %v", ran, err)
			}
			org, err := storage.LoadSQLite(filepath.Join(root, "state.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range org.Objects["AsyncApexJob"].Records {
				if row.Fields["Status"].String != "Completed" {
					t.Errorf("collection check: %s", row.Fields["ExtendedStatus"].String)
				}
			}
			const seen = ": true true 3 false 3 abc a null a"
			if got, want := jobAccounts(org), []string{"delayed" + seen, "immediate" + seen}; !slices.Equal(got, want) {
				t.Errorf("jobs saw %q, want %q", got, want)
			}
		})
	}
}

func TestLocalJobWorkerRecovery(t *testing.T) {
	due := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if root := os.Getenv("GLADE_CLAIM_ROOT"); root != "" {
		db := filepath.Join(root, "state.sqlite")
		store, err := storage.OpenSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		base, err := store.LoadForSave()
		if err != nil {
			t.Fatal(err)
		}
		id := base.DueLocalJob(due)
		claimed := base.CloneCopyOnWrite()
		claimed.SetLocalJob(id, storage.LocalJob{})
		table, _ := storage.EnsureMutableObjectRecords(&claimed, "AsyncApexJob")
		row := table.Records[id].Clone()
		row.Fields["Status"] = storage.StringValue("Processing")
		table.PutRecord(id, row)
		claimed.Objects["AsyncApexJob"] = *table
		if os.Getenv("GLADE_CRASH_POINT") != "before" {
			if err := store.ClaimLocalJob(base, claimed, id, nil); err != nil {
				t.Fatal(err)
			}
		}
		os.Exit(0)
	}
	for _, mode := range []string{"before", "claimed", "invalid", "empty", "mismatch", "save", "unwritable", "complete"} {
		t.Run(mode, func(t *testing.T) {
			root := delayedProject(t, `String tag; public Work(String s){tag=s;} public void execute(QueueableContext c){insert new Account(Name=tag);}`,
				"System.enqueueJob(new Work('first'),1);System.enqueueJob(new Work('second'),2);")
			db := filepath.Join(root, "state.sqlite")
			load := func() storage.OrgState {
				t.Helper()
				org, err := storage.LoadSQLite(db)
				if err != nil {
					t.Fatal(err)
				}
				return org
			}
			original := load()
			id := original.DueLocalJob(due)
			change := func(query string, args ...any) {
				t.Helper()
				conn, err := sql.Open("sqlite", db)
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				r, err := conn.Exec(query, args...)
				if err != nil {
					t.Fatal(err)
				}
				if n, _ := r.RowsAffected(); strings.HasPrefix(query, "update") && n != 1 {
					t.Fatalf("changed %d rows", n)
				}
			}
			h := localJobServer(t, root)
			tick := func(want bool) {
				t.Helper()
				ran, err := h.RunDueJob(due)
				if ran != want || err != nil {
					t.Fatalf("ran=%v err=%v want=%v", ran, err, want)
				}
			}
			switch mode {
			case "before", "claimed":
				cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLocalJobWorkerRecovery$")
				cmd.Env = append(os.Environ(), "GLADE_CLAIM_ROOT="+root, "GLADE_CRASH_POINT="+mode)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("child: %v %s", err, out)
				}
				if mode == "claimed" {
					tick(false)
					if got := load().Objects["AsyncApexJob"].Records[id].Fields["Status"].String; got != "Processing" {
						t.Fatalf("durable claim=%s", got)
					}
					change(`update org_meta set value=json_set(value,'$.Expires',0) where key='localJobLease.v1'`)
				} else {
					tick(true)
				}
			case "invalid", "empty", "mismatch":
				payload := "bad!"
				if mode == "empty" {
					payload = ""
				}
				if mode == "mismatch" {
					for other := range original.Objects["AsyncApexJob"].Records {
						if other != id {
							payload = original.LocalJob(other).Payload
						}
					}
				}
				change(`update org_meta set value=json_set(value,'$.Payload',?) where key=?`, payload, "localJob.v1."+string(id))
				change(`create trigger reject_claim before insert on records when NEW.object_name='AsyncApexJob' and json_extract(cast(NEW.record_json as text),'$.fields.Status.string')='Processing' begin select raise(abort,'claimed invalid job');end`)
				tick(true)
				change("drop trigger reject_claim")
			case "save", "unwritable":
				if mode == "unwritable" {
					change(`create trigger reject_failure before update on records when NEW.object_name='AsyncApexJob' begin select raise(abort,'cannot save failure');end`)
				}
				change(`create trigger reject_effect before insert on records when NEW.object_name='Account' begin select raise(abort,'rejected effect');end`)
				if ran, err := h.RunDueJob(due); !ran || err == nil {
					t.Fatalf("save rejection: %v %v", ran, err)
				}
				change("drop trigger reject_effect")
				if mode == "unwritable" {
					change("drop trigger reject_failure")
					if got := load().Objects["AsyncApexJob"].Records[id].Fields["Status"].String; got != "Processing" {
						t.Fatalf("interrupted failure changed status to %q", got)
					}
					tick(false)
					change(`update org_meta set value=json_set(value,'$.Expires',0) where key='localJobLease.v1'`)
				}
			case "complete":
				tick(true)
				h = localJobServer(t, root)
			}
			tick(true)
			tick(false)
			saved := load()
			first := saved.Objects["AsyncApexJob"].Records[id]
			want := "Failed"
			names := map[string]bool{"second": true}
			if mode == "before" || mode == "complete" {
				want = "Completed"
				names["first"] = true
			}
			if first.Fields["Status"].String != want || want == "Failed" && (first.Fields["ExtendedStatus"].String == "" || first.Fields["NumberOfErrors"].Integer != 1) {
				t.Errorf("first status %q detail %q", first.Fields["Status"].String, first.Fields["ExtendedStatus"].String)
			}
			if saved.LocalJobCount() != 0 || len(saved.Objects["Account"].Records) != len(names) {
				t.Fatalf("pending %d records %d", saved.LocalJobCount(), len(saved.Objects["Account"].Records))
			}
			for _, row := range saved.Objects["Account"].Records {
				delete(names, row.Fields["Name"].String)
			}
			if len(names) != 0 {
				t.Error("lost sibling work")
			}
		})
	}
}

// The scheduling clock runs at VM setup and again when execute submits a
// child. The second call lets a peer inspect a real, unfinished transaction.
func TestLocalJobWorkerOverlap(t *testing.T) {
	due := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if root := os.Getenv("GLADE_OVERLAP_ROOT"); root != "" {
		mode := os.Getenv("GLADE_OVERLAP_MODE")
		pauses := 0
		h, err := server.NewRestartingServer(func() (*server.Server, error) {
			return startDBServer(io.Discard, filepath.Join(root, "state.sqlite"), root, func(s *server.Server) error {
				idx, err := loadIndex(root)
				if err != nil {
					return err
				}
				s.Org.SetLocalJobClock(func() time.Time {
					processing := false
					for _, row := range s.Org.Objects["AsyncApexJob"].Records {
						if row.Fields["Status"].String == "Processing" {
							processing = true
						}
					}
					if processing != (mode == "stale") && pauses == 0 {
						pauses++
						writeTestFile(t, filepath.Join(root, "paused"), "")
						waitForJobFile(t, filepath.Join(root, "resume"))
						if mode == "crash" {
							os.Exit(0)
						}
					}
					return due
				})
				return s.SetProjectIndex(idx)
			})
		})
		if err != nil {
			t.Fatal(err)
		}
		ran, err := h.RunDueJob(due)
		if !ran || pauses != 1 {
			t.Fatalf("ran %v pauses %d: %v", ran, pauses, err)
		}
		switch mode {
		case "conflict":
			if !errors.Is(err, storage.ErrSQLiteWriteConflict) {
				t.Fatalf("expected conflicting insert, got %v", err)
			}
		case "expired":
			if !errors.Is(err, storage.ErrSQLiteSnapshotStale) {
				t.Fatalf("expected expired lease, got %v", err)
			}
		default:
			if err != nil {
				t.Fatal(err)
			}
		}
		os.Exit(0)
	}
	for _, mode := range []string{"stale", "renew", "crash", "expired", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			root := delayedProject(t, `
  String tag;
  public Work(String name){tag=name;}
  public void execute(QueueableContext c){
    insert new Account(Name=tag);
    if(tag=='first')System.enqueueJob(new Work('third'),1);
  }`, "System.enqueueJob(new Work('first'),1);System.enqueueJob(new Work('second'),2);")
			db := filepath.Join(root, "state.sqlite")
			peer := (&foreignCommitServer{t: t, root: root, db: db}).beside()
			h := peer.handler
			// This observer can read during a renewal. Wait for the writer as the server does.
			conn, err := sql.Open("sqlite", db+"?_pragma=busy_timeout(5000)")
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLocalJobWorkerOverlap$")
			cmd.Env = append(os.Environ(), "GLADE_OVERLAP_ROOT="+root, "GLADE_OVERLAP_MODE="+mode)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			waitForJobFile(t, filepath.Join(root, "paused"))
			tick := func(now time.Time, want bool) {
				t.Helper()
				if ran, err := h.RunDueJob(now); ran != want || err != nil {
					t.Fatalf("tick %t %v, want %t", ran, err, want)
				}
			}
			expire := func() {
				t.Helper()
				r, err := conn.Exec(`update org_meta set value=json_set(value,'$.Expires',0) where key='localJobLease.v1'`)
				if err != nil {
					t.Fatal(err)
				}
				if n, _ := r.RowsAffected(); n != 1 {
					t.Fatal("no lease to expire")
				}
			}
			if mode != "stale" {
				tick(due, false)
			}
			want := map[string]bool{"second": true}
			switch mode {
			case "renew":
				expiry := func() int64 {
					t.Helper()
					var stamp int64
					if err := conn.QueryRow(`select json_extract(value,'$.Expires') from org_meta where key='localJobLease.v1'`).Scan(&stamp); err != nil {
						t.Fatal(err)
					}
					data, err := os.ReadFile(db + ".job-lease")
					if errors.Is(err, os.ErrNotExist) {
						return stamp
					}
					if err != nil {
						t.Fatal(err)
					}
					var renewal struct{ Expires int64 }
					if err := json.Unmarshal(data, &renewal); err != nil {
						t.Fatal(err)
					}
					return max(stamp, renewal.Expires)
				}
				t.Setenv("GLADE_SERVER_CAPABILITY", "")
				session := httptest.NewRecorder()
				h.ServeHTTP(session, httptest.NewRequest("POST", "/services/oauth2/token", strings.NewReader("grant_type=password")))
				var credentials struct {
					Token string `json:"access_token"`
				}
				if err := json.Unmarshal(session.Body.Bytes(), &credentials); err != nil || credentials.Token == "" {
					t.Fatalf("token request returned HTTP %d", session.Code)
				}
				guard := server.GuardHTTPAuthority(h, "127.0.0.1:1789")
				starts := peer.starts
				for renewal := 1; renewal <= 3; renewal++ {
					initial := expiry()
					for end := time.Now().Add(25 * time.Second); expiry() <= initial; {
						if time.Now().After(end) {
							t.Fatal("lease did not renew")
						}
						time.Sleep(100 * time.Millisecond)
					}
					tick(due, false)
					request := httptest.NewRequest("GET", "http://localhost:1789/services/oauth2/userinfo", nil)
					request.Header.Set("Authorization", "Bearer "+credentials.Token)
					response := httptest.NewRecorder()
					guard.ServeHTTP(response, request)
					if response.Code != 200 || peer.starts != starts {
						t.Errorf("renewal %d: HTTP %d, restarts %d", renewal, response.Code, peer.starts-starts)
					}
				}
			case "stale", "conflict":
				if err := runExec(t.Context(), []string{"--project", root, "--db", db, "insert new Account(Name='peer');"}, io.Discard); err != nil {
					t.Fatal(err)
				}
				want["peer"] = true
			case "expired":
				expire()
				tick(due, true)
			}
			writeTestFile(t, filepath.Join(root, "resume"), "")
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
			if mode == "crash" {
				tick(due, false)
				expire()
			}
			if mode != "expired" {
				tick(due, true)
			}
			if mode == "stale" || mode == "renew" {
				want["first"], want["third"] = true, true
				tick(due.Add(time.Minute), true)
			}
			tick(due.Add(time.Hour), false)
			org, err := storage.LoadSQLite(db)
			if err != nil {
				t.Fatal(err)
			}
			if len(org.Objects["Account"].Records) != len(want) {
				t.Errorf("got %d accounts, want %d", len(org.Objects["Account"].Records), len(want))
			}
			for _, row := range org.Objects["Account"].Records {
				delete(want, row.Fields["Name"].String)
			}
			if len(want) != 0 {
				t.Errorf("missing %v", want)
			}
			failures := 0
			for _, row := range org.Objects["AsyncApexJob"].Records {
				switch row.Fields["Status"].String {
				case "Failed":
					failures++
					if mode == "expired" && !strings.Contains(row.Fields["ExtendedStatus"].String, "interrupted") {
						t.Error("lost lease did not report interruption")
					}
					if row.Fields["ExtendedStatus"].String == "" || row.Fields["NumberOfErrors"].Integer != 1 {
						t.Error("missing failure detail")
					}
				case "Completed":
				default:
					t.Error("unfinished work")
				}
			}
			if mode == "stale" || mode == "renew" {
				if failures != 0 {
					t.Error("unexpected failure")
				}
			} else if failures != 1 {
				t.Errorf("%d failed jobs", failures)
			}
		})
	}
}

func TestLocalJobInvalidSchedule(t *testing.T) {
	root := delayedProject(t, `
 public void execute(QueueableContext c){}
 public class Timer implements Schedulable {
    public void execute(SchedulableContext c) {insert new Account(Name='unexpected');}
 }`, "System.schedule('once','0 0 0 1 1 ? 2099',new Work.Timer());")
	db := filepath.Join(root, "state.sqlite")
	conn, err := sql.Open("sqlite", db)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Exec(`update org_meta set value=json_set(value,'$.Payload','') where key like 'localJob.v1.%'`); err != nil {
		t.Fatal(err)
	}
	h := localJobServer(t, root)
	if ran, err := h.RunDueJob(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)); !ran || err != nil {
		t.Fatalf("tick %v %v", ran, err)
	}
	org, err := storage.LoadSQLite(db)
	if err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["Account"].Records) != 0 || len(org.Objects["AsyncApexJob"].Records) != 1 || org.LocalJobCount() != 0 {
		t.Fatal("invalid schedule consumed incorrectly")
	}
	for _, row := range org.Objects["AsyncApexJob"].Records {
		if row.Fields["Status"].String != "Failed" || !strings.Contains(row.Fields["ExtendedStatus"].String, "invalid delayed job state") {
			t.Error("missing decode diagnostic")
		}
		trigger := org.Objects["CronTrigger"].Records[row.Fields["CronTriggerId"].ID]
		if trigger.Fields["State"].String != "ERROR" || trigger.Fields["NextFireTime"].String != "" || trigger.Fields["TimesTriggered"].Integer != 0 {
			t.Error("invalid schedule still waiting or fired")
		}
	}
}

// Starting a job calls the hashCode of each key twice (job_map_keys/org.tsv).
// That it writes in the transaction of the job, as a call by the job does, has
// no Salesforce row. The delayed job is held to the immediate one.
func TestDelayedJobKeyWritesFollowCallback(t *testing.T) {
	for _, bound := range []bool{false, true} {
		t.Run(fmt.Sprintf("bound=%v", bound), func(t *testing.T) {
			defer vm.SetBoundTier(bound)()
			root := delayedProject(t, `
 public class Bucket {
   String label;
   public Integer hashCode(){
     if(label!=null)insert new Account(Name=label);
     return 1;
   }
   public Boolean equals(Object other){return this===other;}
 }
 Map<Bucket,String> labels=new Map<Bucket,String>();
 Bucket bucket=new Bucket();
 String name;
 public Work(String name){
   this.name=name;
   labels.put(bucket,'value');
   bucket.label=name+' key';
 }
 public void execute(QueueableContext c){
   Integer onLoad=[SELECT COUNT() FROM Account WHERE Name=:bucket.label];
   Boolean found=labels.containsKey(bucket);
   if(name=='failed')throw new IllegalArgumentException('callback failed');
   insert new Account(Name=name+' '+onLoad+' '+found);
 }`, "System.enqueueJob(new Work('immediate'));System.enqueueJob(new Work('failed'),1);System.enqueueJob(new Work('delayed'),2);")
			h := localJobServer(t, root)
			for range 2 {
				if ran, err := h.RunDueJob(time.Now().Add(time.Hour)); !ran || err != nil {
					t.Fatalf("tick = %v %v", ran, err)
				}
			}
			org, err := storage.LoadSQLite(filepath.Join(root, "state.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			counts := map[string]int{}
			for _, row := range org.Objects["AsyncApexJob"].Records {
				counts[row.Fields["Status"].String]++
			}
			if counts["Failed"] != 1 || counts["Completed"] != 2 {
				t.Fatalf("job states = %v", counts)
			}
			want := []string{"delayed 2 true", "delayed key", "delayed key", "delayed key", "immediate 2 true", "immediate key", "immediate key", "immediate key"}
			if got := jobAccounts(org); !slices.Equal(got, want) {
				t.Errorf("jobs saved %q, want %q", got, want)
			}
		})
	}
}
