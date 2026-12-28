package server

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

func TestDelayedRemotingJobUsesSubmitterAfterRestart(t *testing.T) {
	host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
		"classes/DelayedRemote.cls": `public class DelayedRemote implements Queueable {
   private Id actor;
   public DelayedRemote(){actor=UserInfo.getUserId();}
   @RemoteAction public static Id later(){
     Savepoint mark=Database.setSavepoint();
     System.enqueueJob(new DelayedRemote(),1);
     Database.rollback(mark);
     return System.enqueueJob(new DelayedRemote(),2);
   }
   public void execute(QueueableContext context){
     System.assertEquals(actor,UserInfo.getUserId());
     insert new Account(Name='resumed',Description=String.valueOf(UserInfo.getUserId()));
   }
 }`,
		"classes/DelayedRemote.cls-meta.xml": `<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
		"pages/Remote.page":                  `<apex:page controller="DelayedRemote"></apex:page>`,
		"pages/Remote.page-meta.xml":         `<ApexPage><apiVersion>67.0</apiVersion><label>Remote</label></ApexPage>`,
	})
	configureVisualforceTestPrincipal(t, host.handler)
	storage.EnsureDeterministicPlatformData(host.org)
	storage.EnsureStandardObject(host.org, "AsyncApexJob")
	path := filepath.Join(t.TempDir(), "jobs.sqlite")
	store, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.SetProjectBinding(storage.ProjectBinding{ProjectRoot: host.handler.Source.Project.Root}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(*host.org); err != nil {
		t.Fatal(err)
	}
	host.handler.Store = store
	now := time.Date(2030, 1, 1, 10, 0, 0, 0, time.UTC)
	host.org.SetLocalJobClock(func() time.Time { return now })
	responses := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"DelayedRemote","method":"later","data":[],"type":"rpc","tid":1}]`)
	if len(responses) != 1 || !responses[0].Status {
		t.Fatalf("submission: %#v", responses)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	h, err := NewRestartingServer(func() (*Server, error) {
		db, err := storage.OpenSQLite(path)
		if err != nil {
			return nil, err
		}
		org, _, _, err := db.LoadWithProjectBinding()
		if err != nil {
			db.Close()
			return nil, err
		}
		s := NewWithStoreAndSource(&org, db, host.handler.Source)
		s.OnClose = db.Close
		s.SetProjectRuntime(*host.handler.Index, host.handler.runtime, host.handler.runtimeErr)
		return s, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	if n := h.current.Org.LocalJobCount(); n != 1 {
		t.Fatalf("got %d saved jobs, want one", n)
	}
	for _, tick := range []struct {
		delta time.Duration
		want  bool
	}{{2*time.Minute - time.Nanosecond, false}, {2 * time.Minute, true}, {3 * time.Minute, false}} {
		if ran, err := h.RunDueJob(now.Add(tick.delta)); err != nil || ran != tick.want {
			t.Fatalf("at +%v: ran=%t, err=%v", tick.delta, ran, err)
		}
	}
	saved, err := storage.LoadSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.Objects["Account"].Records) != 1 {
		t.Fatal("missing callback write")
	}
	for _, record := range saved.Objects["Account"].Records {
		if !storage.IDsEqual(storage.ID(record.Fields["Description"].String), visualforceTestPrincipalID) {
			t.Fatal("job ran as another user")
		}
	}

	// No request is needed to wake the server for an overdue submission.
	h.current.VisualforceHTMLUserID = visualforceTestPrincipalID
	h.current.Org.SetLocalJobClock(func() time.Time { return time.Now().Add(-time.Hour) })
	responses = postVisualforceRemotingWithViewState(t, h.current, `[{"action":"DelayedRemote","method":"later","data":[],"type":"rpc","tid":2}]`)
	if len(responses) != 1 || !responses[0].Status || h.current.Org.LocalJobCount() != 1 {
		t.Fatalf("second submission: %#v", responses)
	}
	stop := h.StartLocalJobs()
	defer stop()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		s := h.hold()
		s.mu.RLock()
		count := len(s.Org.Objects["Account"].Records)
		s.mu.RUnlock()
		h.release(s)
		if count == 2 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("idle server did not run the overdue job")
}

func TestDelayedJobRetainsRequestAccess(t *testing.T) {
	send, s, user := requestAccessServer(t, "", "Marketing User")
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "work.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.SetProjectBinding(storage.ProjectBinding{ProjectRoot: s.Source.Project.Root}); err != nil {
		t.Fatal(err)
	}
	if err = db.Save(*s.Org); err != nil {
		t.Fatal(err)
	}
	s.Store = db
	now := time.Now().UTC()
	s.Org.SetLocalJobClock(func() time.Time { return now })
	send("GET", "/services/apexrest/rb/x?job=now&later=then", "", user)
	want := requestAccessLog(t, s, "RbLog__c", "now")
	if want != requestAccessRefused {
		t.Fatal("immediate job did not run with restricted access")
	}
	h, err := NewRestartingServer(func() (*Server, error) { return s, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	type result struct {
		ran bool
		err error
	}
	done := make(chan result, 2)
	for range 2 {
		go func() {
			ran, err := h.RunDueJob(now.Add(2 * time.Minute))
			done <- result{ran, err}
		}()
	}
	first, second := <-done, <-done
	if first.err != nil || second.err != nil || first.ran == second.ran {
		t.Fatalf("expected exactly one successful tick, got %+v and %+v", first, second)
	}
	if got := requestAccessLog(t, s, "RbLog__c", "then"); got != want {
		t.Fatalf("delayed %q, immediate %q", got, want)
	}
}
