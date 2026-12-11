package server

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testutil"
)

// Salesforce capture: invoke submit through Visualforce.remoting.Manager on
// the page at each row's API version. After the returned job reaches a final
// status, query it by ID and query the Accounts for that submission's tag.
const remotingDrainController = `public with sharing class RemoteDrain {
    @RemoteAction
    public static Id submit(String tag, Boolean fail) {
        insert new Account(Name = 'D-' + tag, Description = 'action');
        return System.enqueueJob(new Work(tag, fail));
    }
    public class Work implements Queueable {
        String tag;
        Boolean fail;
        public Work(String tag, Boolean fail) {
            this.tag = tag;
            this.fail = fail;
        }
        public void execute(QueueableContext context) {
            Integer seen = [SELECT count() FROM Account WHERE Name = :('D-' + tag)];
            insert new Account(Name = 'Q-' + tag, Description = 'seesAction=' + seen);
            if (fail) {
                throw new IllegalArgumentException('queueable-fail');
            }
        }
    }
}`

func TestVisualforceRemotingAsyncWritesSurviveRestart(t *testing.T) {
	rows := testutil.ReadCaptureTSV(t, "testdata/visualforce_remoting_async_drain/org.tsv")
	if len(rows) != 7 {
		t.Fatalf("expected header and six native observations, got %d rows", len(rows))
	}
	for _, row := range rows[1:] {
		api, scenario, success, jobType, status, accounts := row[0], row[1], row[2], row[3], row[4], row[5]
		t.Run(api+"/"+scenario, func(t *testing.T) {
			host := newAsyncDrainHostWithFiles(t, api, map[string]string{
				"classes/RemoteDrain.cls":          remotingDrainController,
				"classes/RemoteDrain.cls-meta.xml": `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></ApexClass>`,
				"pages/Remote.page":                `<apex:page controller="RemoteDrain"></apex:page>`,
				"pages/Remote.page-meta.xml":       `<ApexPage xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><label>Remote</label></ApexPage>`,
			})
			configureVisualforceTestPrincipal(t, host.handler)
			want := strings.Split(strings.NewReplacer("D-", "D-remoting:", "Q-", "Q-remoting:").Replace(accounts), ",")
			host.checkAsyncRestart(t, want, jobType+":"+status, func(_ *storage.SQLiteStore) string {
				responses := postVisualforceRemotingWithViewState(t, host.handler,
					fmt.Sprintf(`[{"action":"RemoteDrain","method":"submit","data":["remoting",%t],"type":"rpc","tid":1}]`, scenario == "failure"))
				if len(responses) != 1 || strconv.FormatBool(responses[0].Status) != success {
					t.Fatalf("responses = %#v, want remoting success %s", responses, success)
				}
				jobID, ok := responses[0].Result.(string)
				if !ok || len(jobID) != 18 {
					t.Fatalf("submit returned %v, want an 18-character job ID", responses[0].Result)
				}
				return jobID
			})
		})
	}
}

func TestVisualforceRemotingCallbackSaveFailures(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	const accounts = "D-first:action D-last:action D-rejected:action Q-first:seesAction=1 Q-last:seesAction=1"
	const jobs = "Queueable:Completed Queueable:Failed Queueable:Completed"
	host.checkAsyncRestart(t, strings.Fields(accounts), jobs, func(store *storage.SQLiteStore) string {
		var lostReply, rejected bool
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			for _, account := range org.Objects["Account"].Records {
				switch account.Fields["Name"].String {
				case "Q-rejected":
					rejected = true
					return errors.New("callback write rejected")
				case "Q-first":
					if !lostReply {
						if err := store.Save(org); err != nil {
							return err
						}
						lostReply = true
						return errors.New("reply lost after callback commit")
					}
				}
			}
			return store.Save(org)
		})
		responses := postVisualforceRemotingWithViewState(t, host.handler,
			`[{"action":"AsyncRemote","method":"siblings","data":[],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
			t.Fatalf("submit response = %#v", responses)
		}
		if !lostReply || !rejected {
			t.Errorf("lost callback commit reply = %t, rejected sibling save = %t", lostReply, rejected)
		}
		return ""
	})
}

func TestVisualforceRemotingRejectedSubmissionInBatch(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	host.checkAsyncRestart(t, []string{"D-kept:action", "D-sync:action", "Q-kept:seesAction=1"}, "Queueable:Completed", func(store *storage.SQLiteStore) string {
		const failure = "submission write rejected"
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			for _, account := range org.Objects["Account"].Records {
				if account.Fields["Name"].String == "D-rejected" {
					return errors.New(failure)
				}
			}
			return store.Save(org)
		})
		responses := postVisualforceRemotingWithViewState(t, host.handler, `[
			{"action":"AsyncRemote","method":"enqueue","data":["rejected"],"type":"rpc","tid":1},
			{"action":"AsyncRemote","method":"enqueue","data":["kept"],"type":"rpc","tid":2},
			{"action":"AsyncRemote","method":"write","data":["sync"],"type":"rpc","tid":3}
		]`)
		if len(responses) != 3 || responses[0].Status || responses[0].Message != failure ||
			!responses[1].Status || responses[1].Result != "ret" || !responses[2].Status || responses[2].Result != "ret" {
			t.Fatalf("batch responses = %#v", responses)
		}
		return ""
	})
}

// A future queued by a remoting action runs and persists after the action's
// commit, as the Apex REST future row does. The runtime defers futures to the
// post-commit drain, so the job sits in the queue when the action returns.
func TestVisualforceRemotingQueuedFutureSurvivesRestart(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	host.handler.runtime.EnableDeferredFutures()
	host.checkAsyncRestart(t, []string{"D-r:action", "F-r:seesAction=1"}, "Future:Completed", func(_ *storage.SQLiteStore) string {
		responses := postVisualforceRemotingWithViewState(t, host.handler,
			`[{"action":"AsyncRemote","method":"enqueueFuture","data":["r"],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
			t.Fatalf("submit response = %#v", responses)
		}
		return ""
	})
}

func TestVisualforceRemotingResultWritesSurviveRestart(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	host.checkAsyncRestart(t, []string{"Receipt:getter"}, "", func(_ *storage.SQLiteStore) string {
		responses := postVisualforceRemotingWithViewState(t, host.handler,
			`[{"action":"AsyncRemote","method":"receipt","data":[],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status {
			t.Fatalf("receipt response = %#v", responses)
		}
		result, _ := responses[0].Result.(map[string]any)
		if result["value"] != "saved" {
			t.Fatalf("returned receipt = %v", result)
		}
		return ""
	})
}

func TestVisualforceRemotingReturnsJobAtSubmission(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	host.checkAsyncRestart(t, []string{"Q-snapshot:seesAction=0"}, "Queueable:Completed", func(_ *storage.SQLiteStore) string {
		responses := postVisualforceRemotingWithViewState(t, host.handler,
			`[{"action":"AsyncRemote","method":"jobAtSubmission","data":[],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status {
			t.Fatalf("submit response = %#v", responses)
		}
		rows, _ := responses[0].Result.([]any)
		if len(rows) != 1 {
			t.Fatalf("returned jobs = %v, want one job", rows)
		}
		job, _ := rows[0].(map[string]any)
		attributes, _ := job["attributes"].(map[string]any)
		if attributes["type"] != "AsyncApexJob" || job["Status"] != "Queued" {
			t.Errorf("returned job = %v, want a queued AsyncApexJob", job)
		}
		return ""
	})
}

func TestVisualforceRemotingSubscriberWritesSurviveRestart(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			host := newApexCallAsyncHost(t, api)
			host.checkRequestAfterRestart(t, func() {
				responses := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"AsyncRemote","method":"publish","data":["r"],"type":"rpc","tid":1}]`)
				if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" {
					t.Fatalf("remoting publish = %#v", responses)
				}
			}, func(t *testing.T, handler *Server) {
				if got := (asyncDrainHost{org: handler.Org}).accounts(); !equalRows(got, "D-r:action", "E-r:seesAction=1") {
					t.Errorf("subscriber accounts = %v", got)
				}
			})
		})
	}
}

func TestVisualforceRemotingCallbackSaveRetries(t *testing.T) {
	host := newApexCallAsyncHost(t, "67.0")
	host.checkRequestAfterRestart(t, func() {
		store := host.handler.Store
		rejected := false
		host.handler.Store = asyncSaveFunc(func(org storage.OrgState) error {
			if !rejected {
				for _, job := range org.Objects["AsyncApexJob"].Records {
					if job.Fields["Status"].String == "Completed" {
						rejected = true
						return fmt.Errorf("transient callback save failure")
					}
				}
			}
			return store.Save(org)
		})
		responses := postVisualforceRemotingWithViewState(t, host.handler, `[{"action":"AsyncRemote","method":"enqueue","data":["r"],"type":"rpc","tid":1}]`)
		if len(responses) != 1 || !responses[0].Status || responses[0].Result != "ret" || !rejected {
			t.Fatalf("remoting submission = %#v, callback save rejected = %t", responses, rejected)
		}
	}, func(t *testing.T, handler *Server) {
		if got := (asyncDrainHost{org: handler.Org}).accounts(); !equalRows(got, "D-r:action", "Q-r:seesAction=1") {
			t.Errorf("Accounts after retry = %v", got)
		}
		jobs := neighborRESTQueryRows(t, handler, serverTestDataPath, "query", "SELECT JobType, Status FROM AsyncApexJob")
		if len(jobs) != 1 || jobs[0]["JobType"] != "Queueable" || jobs[0]["Status"] != "Completed" {
			t.Errorf("jobs after retry = %v", jobs)
		}
	})
}

func (host asyncDrainHost) checkRequestAfterRestart(t *testing.T, submit func(), check func(*testing.T, *Server)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "glade.db")
	open := func() *storage.SQLiteStore {
		t.Helper()
		store, err := storage.OpenSQLite(path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = store.Close() })
		return store
	}
	store := open()
	storage.EnsureStandardObject(host.org, "AsyncApexJob")
	if err := store.Save(*host.org); err != nil {
		t.Fatal(err)
	}
	host.handler.Store = store
	submit()
	t.Run("later_request", func(t *testing.T) { check(t, host.handler) })
	checkStored := func(t *testing.T) {
		t.Helper()
		org, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		check(t, NewWithStore(&org, store))
	}
	t.Run("before_close", checkStored)
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = open()
	t.Run("after_restart", checkStored)
}
