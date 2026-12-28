package server

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/storage"
)

// The database clock controls the worker. Reopen SQLite before every tick,
// including a second delivery at the same instant.
func TestScheduledWorkAcrossRestarts(t *testing.T) {
	for _, tc := range []struct {
		method      string
		delay       time.Duration
		first, next int
	}{
		{"hourly", 12 * time.Minute, 1, 2},
		{"withYear", 12 * time.Minute, 1, 2},
		{"batch", 5 * time.Minute, 2, 2},
		{"cancel", 5 * time.Minute, 0, 0},
	} {
		t.Run(tc.method, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, "67.0", map[string]string{
				"classes/TimedWork.cls": `public class TimedWork implements Schedulable, Database.Batchable<SObject> {
                    @RemoteAction public static String hourly(){ return System.schedule('hourly','0 12 * * * ?',new TimedWork()); }
                    @RemoteAction public static String withYear(){ return System.schedule('year','0 12 * * * ? *',new TimedWork()); }
                    @RemoteAction public static String batch(){ return System.scheduleBatch(new TimedWork(),'batch',5,1); }
                    @RemoteAction public static String cancel(){ System.abortJob(batch()); System.abortJob(hourly()); return 'ok'; }
                    public void execute(SchedulableContext c){ insert new Account(Name='timer'); }
                    public Iterable<SObject> start(Database.BatchableContext c){
                        return new List<SObject>{new Contact(LastName='a'),new Contact(LastName='b')};
                    }
                    public void execute(Database.BatchableContext c, List<SObject> rows){
                        insert new Account(Name='scope ' + rows.size());
                    }
                    public void finish(Database.BatchableContext c){}
                }`,
				"classes/TimedWork.cls-meta.xml": `<ApexClass><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`,
				"pages/Remote.page":              `<apex:page controller="TimedWork"></apex:page>`,
				"pages/Remote.page-meta.xml":     `<ApexPage><apiVersion>67.0</apiVersion><label>Remote</label></ApexPage>`,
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
			now := time.Date(2030, 1, 2, 10, 0, 0, 0, time.UTC)
			host.org.SetLocalJobClock(func() time.Time { return now })
			responses := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"TimedWork","method":"`+tc.method+`","data":[],"type":"rpc","tid":1}]`)
			if len(responses) != 1 || !responses[0].Status {
				t.Fatalf("submission: %#v", responses)
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			tick := func(at time.Time, run bool, count int) {
				t.Helper()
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
				if got, err := h.RunDueJob(at); err != nil || got != run {
					t.Errorf("tick %v ran=%v, want %v, err=%v", at, got, run, err)
				}
				org, err := storage.LoadSQLite(path)
				if err != nil {
					t.Fatal(err)
				}
				if got := len(org.Objects["Account"].Records); got != count {
					t.Fatalf("at %v: got %d callback writes, want %d", at, got, count)
				}
				if tc.method == "batch" {
					for _, row := range org.Objects["Account"].Records {
						if row.Fields["Name"].String != "scope 1" {
							t.Error("batch size changed across restart")
						}
					}
				}
				if tc.next > tc.first {
					for _, row := range org.Objects["CronTrigger"].Records {
						if row.Fields["State"].String != "WAITING" || row.Fields["TimesTriggered"].Kind != storage.ValueInteger || row.Fields["TimesTriggered"].Integer != int64(count) {
							t.Errorf("at %v trigger state %s count %v", at, row.Fields["State"].String, row.Fields["TimesTriggered"])
						}
					}
				}
			}
			first := now.Add(tc.delay)
			tick(first.Add(-time.Nanosecond), false, 0)
			tick(first, tc.first > 0, tc.first)
			tick(first, false, tc.first)
			tick(first.Add(time.Hour), tc.next > tc.first, tc.next)
			tick(first.Add(time.Hour), false, tc.next)
		})
	}
}

func TestToolingScheduleKeepsDeclarations(t *testing.T) {
	for _, route := range []string{"tooling-rest", "tooling-soap"} {
		t.Run(route, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, "68.0", nil)
			storage.EnsureDeterministicPlatformData(host.org)
			storage.EnsureStandardObject(host.org, "AsyncApexJob")
			db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "clock.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if err := db.SetProjectBinding(storage.ProjectBinding{ProjectRoot: host.handler.Source.Project.Root}); err != nil {
				t.Fatal(err)
			}
			if err := db.Save(*host.org); err != nil {
				t.Fatal(err)
			}
			host.handler.Store = db
			now := time.Date(2030, 1, 2, 10, 0, 0, 0, time.UTC)
			host.org.SetLocalJobClock(func() time.Time { return now })
			got := toolingDeclarationResponse(t, host.handler, route, "68.0", []byte(`
                String labelForTick(){ return 'callback'; }
                class Timer implements Schedulable {
                    public void execute(SchedulableContext c){insert new Account(Name=labelForTick());}
                }
                System.schedule('hourly','0 12 * * * ?',new Timer());
            `))
			if got["success"] != "true" {
				t.Fatalf("submission: %v", got)
			}
			h, err := NewRestartingServer(func() (*Server, error) { return host.handler, nil })
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			for i := 1; i <= 2; i++ {
				at := now.Add(time.Duration(i-1)*time.Hour + 12*time.Minute)
				if ran, err := h.RunDueJob(at); !ran || err != nil {
					t.Fatalf("tick %d: %v, %v", i, ran, err)
				}
				saved, err := db.Load()
				if err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, row := range saved.Objects["Account"].Records {
					if row.Fields["Name"].String == "callback" {
						count++
					}
				}
				if count != i || saved.LocalJobCount() != 1 {
					t.Fatalf("tick %d: %d writes, %d jobs", i, count, saved.LocalJobCount())
				}
			}
		})
	}
}
