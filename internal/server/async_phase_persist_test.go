package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const asyncPhasesResource = `@RestResource(urlMapping='/phases/*')
global class AsyncPhases {
    @HttpPost global static String submit() {
        String path = RestContext.request.requestURI;
        if (path.endsWith('/budget')) {
            System.enqueueJob(new Chain(101));
            AsyncCtrl.fut('later');
        } else if (path.endsWith('/finalizer')) {
            System.enqueueJob(new WithFinalizer());
            AsyncCtrl.fut('later');
        } else if (path.endsWith('/subscriber')) {
            AsyncCtrl.pubEvent('event');
            AsyncCtrl.fut('later');
        } else if (path.endsWith('/timer')) {
            System.schedule('Timer', '0 0 0 * * ?', new Timer());
        } else {
            if (path.endsWith('/startfail')) scheduleStartFailure(); else schedule(path.endsWith('/error'));
        }
        return 'submitted';
    }
    @future static void schedule(Boolean fail) {
        System.scheduleBatch(new Work(fail), 'Work', 0, 1);
    }
    @future static void scheduleStartFailure() {
        Work w = new Work(false);
        w.failStart = true;
        System.scheduleBatch(w, 'Work', 0, 1);
    }
    class Timer implements Schedulable {
        public void execute(SchedulableContext c) { insert new Account(Name='Timer'); }
    }
    class Work implements Database.Batchable<Account>, Database.RaisesPlatformEvents {
        Boolean fail;
        Boolean failStart = false;
        Work(Boolean fail) { this.fail = fail; }
        public List<Account> start(Database.BatchableContext c) {
            insert new Account(Name='Start');
            if (failStart) throw new IllegalArgumentException('start failed');
            return new List<Account>{new Account(Name='A'), new Account(Name='B')};
        }
        public void execute(Database.BatchableContext c, List<Account> scope) { insert scope; }
        public void finish(Database.BatchableContext c) {
            insert new Account(Name='Finish');
            if (fail) throw new IllegalArgumentException('finish failed');
        }
    }
    class Chain implements Queueable {
        Integer remaining;
        Chain(Integer n) { remaining = n; }
        public void execute(QueueableContext c) {
            if (remaining > 1) System.enqueueJob(new Chain(remaining - 1));
        }
    }
    class WithFinalizer implements Queueable, Finalizer {
        public void execute(QueueableContext c) {
            System.attachFinalizer(this);
            insert new Account(Name='Body');
        }
        public void execute(FinalizerContext c) { insert new Account(Name='Finalizer'); }
    }
}`

func newPhaseHost(t *testing.T) asyncDrainHost {
	t.Helper()
	return newPhaseHostAt(t, "68.0")
}

func newPhaseHostAt(t *testing.T, api string) asyncDrainHost {
	t.Helper()
	return newAsyncDrainHostWithFiles(t, api, map[string]string{
		"classes/AsyncPhases.cls":          asyncPhasesResource,
		"classes/AsyncPhases.cls-meta.xml": "<ApexClass><apiVersion>" + api + "</apiVersion><status>Active</status></ApexClass>",
		"triggers/BatchFault.trigger": `trigger BatchFault on BatchApexErrorEvent (after insert) {
			insert new Account(Name='Error', Description=Trigger.new[0].Phase);
		}`,
		"triggers/BatchFault.trigger-meta.xml": "<ApexTrigger><apiVersion>" + api + "</apiVersion><status>Active</status></ApexTrigger>",
	})
}

func submitPhase(t *testing.T, host asyncDrainHost, route string) {
	t.Helper()
	rec := httptest.NewRecorder()
	host.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/apexrest/phases/"+route, nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `"submitted"` {
		t.Fatalf("response = %d %s", rec.Code, rec.Body.String())
	}
}

// Below 50.0 a failed finish keeps the answer of v0.5.4.
func TestApexRestFailedFinishBelowTheFloor(t *testing.T) {
	host := newPhaseHostAt(t, "49.0")
	host.checkRequestAfterRestart(t, func() { submitPhase(t, host, "error") }, func(t *testing.T, s *Server) {
		var jobs []string
		for _, row := range s.Org.Objects["AsyncApexJob"].Records {
			jobs = append(jobs, row.Fields["JobType"].String+":"+row.Fields["Status"].String)
		}
		slices.Sort(jobs)
		if !slices.Equal(jobs, []string{"BatchApex:Failed", "Future:Completed"}) {
			t.Errorf("jobs = %v", jobs)
		}
	})
}

// Check each transaction both before and after reopening the database.
func TestApexRestRejectedCallbackPhase(t *testing.T) {
	for _, tc := range []struct {
		route, reject, accounts, jobs string
	}{
		{"batch", "Start", "", "BatchApex:Failed Future:Completed"},
		{"batch", "A", "Start:", "BatchApex:Failed Future:Completed"},
		{"batch", "B", "A: Start:", "BatchApex:Failed Future:Completed"},
		{"batch", "Finish", "A: B: Start:", "BatchApex:Failed Future:Completed"},
		// A finish that throws leaves the job Completed outside a test
		// (job_log_kinds jobs.tsv batch_fail_finish 62.0, 68.0).
		{"error", "none", "A: B: Error:FINISH Start:", "BatchApex:Completed Future:Completed"},
		// The rejected save of a Failed status: a start that throws.
		{"startfail", "status", "Error:START", "BatchApex:Failed Future:Completed"},
		{"timer", "Timer", "", "ScheduledApex:Failed"},
		{"subscriber", "E-event", "D-event:action F-later:seesAction=0", "Future:Completed"},
		{"finalizer", "Finalizer", "Body: F-later:seesAction=0", "Future:Completed Queueable:Completed"},
		{"finalizer", "Body", "F-later:seesAction=0", "Future:Completed Queueable:Failed"},
	} {
		t.Run(tc.route+"/"+tc.reject, func(t *testing.T) {
			host := newPhaseHost(t)
			rejected := 0
			host.checkRequestAfterRestart(t, func() {
				store := host.handler.Store
				host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
					for _, record := range org.Objects["Account"].Records {
						if record.Fields["Name"].String == tc.reject {
							rejected++
							return errors.New("rejected callback record")
						}
					}
					for _, job := range org.Objects["AsyncApexJob"].Records {
						if tc.reject == "status" && job.Fields["Status"].String == "Failed" && rejected < 2 {
							rejected++
							return errors.New("rejected finish status")
						}
					}
					return store.Save(org)
				})
				submitPhase(t, host, tc.route)
				if rejected != 2 && tc.reject != "none" {
					t.Errorf("rejected %d saves, want first attempt and retry", rejected)
				}
			}, func(t *testing.T, s *Server) {
				if got := (asyncDrainHost{org: s.Org}).accounts(); !slices.Equal(got, strings.Fields(tc.accounts)) {
					t.Errorf("accounts = %v, want %s", got, tc.accounts)
				}
				var jobs []string
				for _, row := range s.Org.Objects["AsyncApexJob"].Records {
					jobs = append(jobs, row.Fields["JobType"].String+":"+row.Fields["Status"].String)
				}
				slices.Sort(jobs)
				if !slices.Equal(jobs, strings.Fields(tc.jobs)) {
					t.Errorf("jobs = %v, want %s", jobs, tc.jobs)
				}
				for _, row := range s.Org.Objects["CronTrigger"].Records {
					if row.Fields["State"].String == "WAITING" {
						t.Error("consumed schedule still holds its name")
					}
				}
			})
			if tc.route == "batch" || tc.route == "timer" {
				// The restart helper has closed the database. Check name reuse
				// against the live org in a separate request.
				host.handler.Store = host.store
				submitPhase(t, host, tc.route)
				if got := host.accounts(); !slices.Contains(got, tc.reject+":") {
					t.Errorf("second submission did not write %s: %v", tc.reject, got)
				}
			}
		})
	}
}

func TestApexRestRejectedBudgetStatusKeepsFuture(t *testing.T) {
	host := newPhaseHost(t)
	host.checkRequestAfterRestart(t, func() {
		store := host.handler.Store
		rejected := 0
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			for _, job := range org.Objects["AsyncApexJob"].Records {
				if job.Fields["Status"].String == "Failed" && rejected < 2 {
					rejected++
					return errors.New("budget status unavailable")
				}
			}
			return store.Save(org)
		})
		submitPhase(t, host, "budget")
		if rejected != 2 {
			t.Errorf("budget status rejections = %d, want 2", rejected)
		}
	}, func(t *testing.T, s *Server) {
		counts := map[string]int{}
		for _, job := range s.Org.Objects["AsyncApexJob"].Records {
			counts[job.Fields["JobType"].String+":"+job.Fields["Status"].String]++
			if job.Fields["Status"].String == "Failed" && !strings.Contains(job.Fields["ExtendedStatus"].String, "100 callbacks") {
				t.Error("lost the callback limit error")
			}
		}
		if len(counts) != 3 || counts["Queueable:Completed"] != 100 || counts["Queueable:Failed"] != 1 || counts["Future:Completed"] != 1 {
			t.Errorf("job counts = %v", counts)
		}
		if got := (asyncDrainHost{org: s.Org}).accounts(); !equalRows(got, "F-later:seesAction=0") {
			t.Errorf("future writes = %v", got)
		}
	})
}
