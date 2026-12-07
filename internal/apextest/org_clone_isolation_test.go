package apextest

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestTestOrgCloneMethodIsolation(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "force-app/main/classes/CloneIsolationTest.cls"), `
@isTest
private class CloneIsolationTest {
  @TestSetup static void setup() {
    insert new Account(Name = 'Fixture');
  }
  private class Mock implements HttpCalloutMock {
    public HttpResponse respond(HttpRequest request) {
      return new HttpResponse();
    }
  }
  private static Account fixture() {
    System.assertEquals(true, Schema.SObjectType.Account.fields.getMap().containsKey('Name'));
    System.assertEquals(1, [SELECT count() FROM Account]);
    System.assertEquals(0, [SELECT count() FROM Contact]);
    Account row = [SELECT Id, Name FROM Account LIMIT 1];
    System.assertEquals('Fixture', row.Name);
    return row;
  }
  @isTest static void mutate() {
    Test.setMock(HttpCalloutMock.class, new Mock());
    Test.startTest();
    System.assertEquals(0, Limits.getQueries());
    System.assertEquals(0, Limits.getDmlStatements());
    Account row = fixture();
    Savepoint point = Database.setSavepoint();
    row.Name = 'Temporary';
    update row;
    Contact temporary = new Contact(LastName = 'Temporary', AccountId = row.Id);
    insert temporary;
    System.debug('clone-marker=' + temporary.Id);
    Database.rollback(point);
    row = fixture();
    row.Name = 'Changed';
    update row;
    insert new Contact(LastName = 'First', AccountId = row.Id);
    System.assertEquals(1, [SELECT count() FROM Contact]);
    Test.stopTest();
  }
  @isTest static void verifyClean() {
    Test.startTest();
    System.assertEquals(0, Limits.getQueries());
    System.assertEquals(0, Limits.getDmlStatements());
    Account row = fixture();
    Contact inserted = new Contact(LastName = 'Second', AccountId = row.Id);
    insert inserted;
    System.debug('clone-marker=' + inserted.Id);
    System.assertEquals(1, Limits.getDmlStatements());
    Test.stopTest();
  }
}
`)
	index := loadTestIndex(t, root)
	for _, mode := range []struct {
		name  string
		width int
	}{{"serial", 1}, {"parallel", 2}} {
		t.Run(mode.name, func(t *testing.T) {
			var mu sync.Mutex
			ids := make(map[string]string)
			run := Run(index, Options{
				NoDiskCache: true, Parallelism: mode.width, ParallelMethods: true, PerfCounters: true,
				debugSink: func(_, method string, lines []string) {
					for _, line := range lines {
						if _, id, ok := strings.Cut(line, "clone-marker="); ok {
							mu.Lock()
							ids[method] = id
							mu.Unlock()
						}
					}
				},
			})
			if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
				t.Fatalf("summary = %+v, cases = %+v", summary, run.Suites[0].Cases)
			}
			var methods []string
			for _, testCase := range run.Suites[0].Cases {
				methods = append(methods, testCase.MethodName)
			}
			if !slices.Equal(methods, []string{"mutate", "verifyClean"}) {
				t.Fatalf("method order = %v", methods)
			}
			if stats := SnapshotPerfCounters(); stats.CloneRuntimeOrgCalls < 3 || stats.JournalRollbacks != 0 {
				t.Fatalf("org clones = %d, journal rollbacks = %d", stats.CloneRuntimeOrgCalls, stats.JournalRollbacks)
			}
			if ids["mutate"] == "" || ids["mutate"] != ids["verifyClean"] {
				t.Fatal("methods allocated different first contact IDs")
			}
		})
	}

	t.Run("empty-index-reuse", func(t *testing.T) {
		emptyIndexes := map[string]storage.IndexSet{}
		seed := storage.NewOrgState()
		seed.Objects["Account"] = storage.ObjectState{
			Definition: storage.ObjectDefinition{APIName: "Account"},
			Indexes:    emptyIndexes,
		}
		clone := cloneRuntimeOrgForClass(seed, "CloneIsolationTest", "test", newRunPerfCounters(false))
		if reflect.ValueOf(clone.Objects["Account"].Indexes).UnsafePointer() != reflect.ValueOf(emptyIndexes).UnsafePointer() {
			t.Fatal("runner clone did not reuse the seed's empty Account index map")
		}
	})
}
