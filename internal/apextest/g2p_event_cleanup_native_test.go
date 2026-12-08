package apextest

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The cleanup client commits after the future selects its target and before its update.
func TestG2PLiveFutureAfterCleanup(t *testing.T) {
	const topic = "g2p_event_cleanup"
	rows := g2pTopicRows(t, topic)
	if len(rows) != 6 {
		t.Fatalf("want six native cleanup observations, got %d", len(rows))
	}
	g2pCheckFutureCleanup(t, topic, rows)
}

func TestG2PLiveFutureOverlappingCleanup(t *testing.T) {
	const topic = "g2p_event_overlap"
	rows := g2pTopicRows(t, topic)
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		for _, mode := range []string{"retained", "deleted", "purge", "rollback"} {
			if !slices.ContainsFunc(rows, func(row map[string]string) bool {
				return row["api"] == api && row["cleanup"] == mode &&
					(row["boundary"] == "overlap" || mode == "retained" && row["boundary"] == "retained")
			}) {
				t.Fatalf("missing native %s control at API %s", mode, api)
			}
		}
	}
	g2pCheckFutureCleanup(t, topic, rows)
}

func TestG2PLiveFutureOverlapJobStatus(t *testing.T) {
	const topic = "g2p_event_overlap_job"
	rows := g2pTopicRows(t, topic)
	if len(rows) != 19 {
		t.Fatalf("want one future job outcome per source version, got %d", len(rows))
	}
	for i, row := range rows {
		if api := strconv.Itoa(50+i) + ".0"; row["api"] != api {
			t.Fatalf("missing native job outcome at API %s", api)
		}
	}
	g2pCheckFutureCleanup(t, topic, rows)
}

// This read-only before-update trigger provides a breakpoint after the write
// has read the old row, before it rechecks the target in storage.
func g2pWriteUpdateBarrier(t *testing.T, root, api string) {
	t.Helper()
	const source = `trigger UpdateBarrier on Probe__c (before update) {
    if (System.isFuture() && Trigger.new[0].Name == 'n2') {
        String cleanupTarget = String.valueOf(Trigger.old[0].Id);
        System.debug(cleanupTarget);
    }
}`
	path := filepath.Join(root, "main", "default", "triggers", "UpdateBarrier.trigger")
	writeFile(t, path, source)
	writeFile(t, path+"-meta.xml", "<ApexTrigger xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexTrigger>")
}

func g2pCheckFutureCleanup(t *testing.T, topic string, rows []map[string]string) {
	t.Helper()
	const future = `public without sharing class G2Cleanup {
    @future public static void run() {
        Probe__c target = [SELECT Id FROM Probe__c WHERE Name = 'cleanup-target'];
        String outcome;
        try {
            Database.update(new Probe__c(Id = target.Id, Name = 'n2'), AccessLevel.USER_MODE);
            outcome = 'success';
        } catch (DmlException e) {
            outcome = e.getTypeName() + '|' + e.getMessage();
        }
        insert new Account(Name='cleanup-observation', Description=String.valueOf(target.Id) + '|' + UserInfo.getUserType() + '|' + String.valueOf(System.isFuture()) + '|' + outcome);
    }
}`
	beforeUpdate, _, _ := strings.Cut(future, "Database.update(")
	updateLine := strings.Count(beforeUpdate, "\n") + 1
	for line, row := range rows {
		api, cleanup := row["api"], row["cleanup"]
		t.Run(api+"/"+cleanup, func(t *testing.T) {
			t.Logf("NATIVE future USER_MODE update with %s cleanup testdata/conformance/%s/org.tsv:%d %s %s", cleanup, topic, line+2, row["route"], api)
			root := g2pWideEventProject(t, api, "")
			concurrentDelete := row["boundary"] == "overlap"
			completedBeforeCleanup := false
			if row["boundary"] == "before-delete" {
				// The native update began before delete returned. Its completion
				// time distinguishes the write that waited from one that ran first.
				complete, err := strconv.Atoi(row["update_finish_ms"])
				if err != nil {
					t.Fatal(err)
				}
				cleanupFinish, err := strconv.Atoi(row["cleanup_finish_ms"])
				if err != nil {
					t.Fatal(err)
				}
				concurrentDelete = complete >= cleanupFinish
				completedBeforeCleanup = !concurrentDelete
			}
			if concurrentDelete {
				g2pWriteUpdateBarrier(t, root, api)
			}
			source := filepath.Join(root, "main", "default")
			class := filepath.Join(source, "classes", "G2Cleanup.cls")
			futureSource := future
			if topic == "g2p_event_overlap" && api < "65.0" {
				futureSource = strings.Replace(futureSource, "catch (DmlException e)", "catch (Exception e)", 1)
			}
			writeFile(t, class, futureSource)
			meta, err := os.ReadFile(filepath.Join(source, "classes", "EvProbe.cls-meta.xml"))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, class+"-meta.xml", string(meta))
			writeFile(t, filepath.Join(source, "triggers", "EvTrig.trigger"), "trigger EvTrig on Evt__e (after insert) { G2Cleanup.run(); }")
			index := loadTestIndex(t, root)
			m := g2pLiveEventMachine(t, index, api)
			other := g2pLiveEventMachine(t, index, api)
			other.SetOrg(m.Org)
			seed := g2pRunEventScript(t, m, api, `Probe__c target = new Probe__c(Name='cleanup-target'); insert target; System.debug('OBS|' + target.Id);`)
			targetID := g2pEventDebug(t, seed)
			if targetID == "" {
				t.Fatal("missing inserted target ID")
			}
			pauseAt := vm.DebugBreakpoint{File: "G2Cleanup.cls", Line: updateLine}
			if concurrentDelete {
				pauseAt = vm.DebugBreakpoint{File: "UpdateBarrier.trigger", Line: 4}
			} else if completedBeforeCleanup {
				// Stop after Database.update returns, before persisting its result.
				pauseAt.Line++
			}
			pauses := 0
			m.SetDebugHooks(vm.DebugHooks{
				Breakpoints: []vm.DebugBreakpoint{pauseAt},
				OnPause: func(pause vm.DebugPause) vm.DebugAction {
					if concurrentDelete && pause.Vars["cleanupTarget"].Text != targetID {
						t.Fatalf("update reached a different target at %s:%d (local type %s, ID length %d, wanted %d)", filepath.Base(pause.Location.File), pause.Location.Line, pause.Vars["cleanupTarget"].Kind, len(pause.Vars["cleanupTarget"].Text), len(targetID))
					}
					pauses++
					switch cleanup {
					case "retained":
					case "deleted", "purged", "purge", "rollback":
						body := `Probe__c row = [SELECT Id FROM Probe__c WHERE Name='cleanup-target']; delete row;`
						if cleanup == "purged" || cleanup == "purge" {
							body += "System.assert(Database.emptyRecycleBin(row).isSuccess());"
						}
						if cleanup == "rollback" {
							body = "Savepoint sp = Database.setSavepoint();" + body + "Database.rollback(sp);"
						}
						g2pRunEventScript(t, other, api, body)
					default:
						t.Fatalf("unknown cleanup %q", cleanup)
					}
					return vm.DebugActionContinue
				},
			})
			published := g2pRunEventScript(t, m, api, "System.assert(EventBus.publish(new Evt__e(Note__c='cleanup')).isSuccess());")
			g2pDrainPublished(t, m, &published)
			if pauses != 1 {
				t.Fatalf("expected one update after target selection, observed %d", pauses)
			}
			if cleanup == "purged" {
				if len(m.Org.Objects["Probe__c"].Records) != 0 {
					t.Fatal("purged payload remains in the object record map")
				}
				fresh := g2pLiveEventMachine(t, index, api)
				fresh.SetOrg(m.Org)
				g2pRunEventScript(t, fresh, api, `Id target = '`+targetID+`';
Id missing = Probe__c.SObjectType.getDescribe().getKeyPrefix() + '000000000009';
System.assertEquals(0, [SELECT Id FROM Probe__c WHERE Id=:target OR Id=:missing OR Name='cleanup-target' ALL ROWS].size());
for (Id idToUpdate : new List<Id>{target, missing}) {
    try {
        Database.update(new Probe__c(Id=idToUpdate, Name='n2'), AccessLevel.USER_MODE);
        System.assert(false, 'Updated absent target');
    } catch (DmlException e) {
        System.assertEquals(idToUpdate == target ? StatusCode.ENTITY_IS_DELETED : StatusCode.INVALID_CROSS_REFERENCE_KEY, e.getDmlType(0));
    }
}`)
			}
			if status := row["status"]; status != "" {
				result := g2pRunEventScript(t, m, api, `AsyncApexJob job = [SELECT Status, ExtendedStatus FROM AsyncApexJob WHERE JobType='Future']; System.debug('OBS|' + job.Status + '|' + job.ExtendedStatus);`)
				want := status + "|" + strings.ReplaceAll(row["outcome"], "<recordId>", targetID)
				if got := g2pEventDebug(t, result); got != want {
					t.Errorf("Glade %q\nnative %q", got, want)
				}
				return
			}
			read := g2pRunEventScript(t, m, api, `Account a = [SELECT Description FROM Account WHERE Name='cleanup-observation']; System.debug('OBS|' + a.Description);`)
			want := targetID + "|AutomatedProcess|true|" + strings.ReplaceAll(row["outcome"], "<recordId>", targetID)
			if got := g2pEventDebug(t, read); got != want {
				t.Errorf("Glade %q\nnative %q", got, want)
			}
		})
	}
}
