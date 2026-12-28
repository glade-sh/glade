package gladecli

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/server"
)

func TestStandaloneToolingSchedule(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	db := filepath.Join(root, "state.sqlite")
	open := func() *server.RestartingServer {
		t.Helper()
		h, err := server.NewRestartingServer(func() (*server.Server, error) {
			return startDBServer(io.Discard, db, ".", func(*server.Server) error { return nil })
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { h.Close() })
		return h
	}
	h := open()
	client := &foreignCommitServer{t: t}
	const tooling = "/services/data/v68.0/tooling/"
	res := client.call(h, http.MethodPost, tooling+"sobjects/ApexClass", `{"Body":"public class Tick implements Schedulable { public void execute(SchedulableContext c){insert new Account(Name='tick');} }"}`)
	if res.Code != http.StatusCreated {
		t.Fatalf("save class: HTTP %d", res.Code)
	}
	submit := "System.schedule('tick','0 0 * * * ?',new Tick());"
	res = client.call(h, http.MethodGet, tooling+"executeAnonymous/?anonymousBody="+url.QueryEscape(submit), "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"success":true`) {
		t.Fatalf("schedule class: HTTP %d", res.Code)
	}
	for firing := 1; firing <= 2; firing++ {
		if firing == 2 {
			h.Close()
			h = open()
		}
		org := readClockDB(t, db)
		job := org.LocalJob(org.DueLocalJob(time.Now().Add(4 * time.Hour)))
		if job.Due.IsZero() || job.Declarations != "" || len(org.Objects["Account"].Records) != firing-1 {
			t.Fatal("expected a waiting saved class")
		}
		if ran, err := h.RunDueJob(job.Due); !ran || err != nil {
			t.Fatalf("firing %d: ran=%t err=%v", firing, ran, err)
		}
		if got := len(readClockDB(t, db).Objects["Account"].Records); got != firing {
			t.Fatalf("firing %d: got %d writes", firing, got)
		}
	}
}

// NATIVE admin_optional_field_api_matrix/org.tsv:20-21. Treating a deployed
// field grant as assigned is specific to exec.
func TestScheduledBatchFieldGrants(t *testing.T) {
	const metadata = "force-app/main/default"
	const fixture = "../apextest/testdata/conformance/admin_optional_field_api_matrix/project"
	root := ownedOverloadSourceProject(t, `public class FieldCheck implements Database.Batchable<SObject> {
        public Iterable<SObject> start(Database.BatchableContext c){return new List<SObject>{new Contact()};}
        public void execute(Database.BatchableContext c,List<SObject> rows){
            Boolean allowed = CapObj__c.Optional__c.getDescribe().isAccessible();
            insert new Account(Name=String.valueOf(allowed));
        }
        public void finish(Database.BatchableContext c){}
    }`, "FieldCheck", "67.0")
	for _, dir := range []string{"objects", "permissionsets"} {
		if err := os.CopyFS(filepath.Join(root, metadata, dir), os.DirFS(filepath.Join(fixture, metadata, dir))); err != nil {
			t.Fatal(err)
		}
	}
	const submit = "System.scheduleBatch(new FieldCheck(),'check',1);"
	db := filepath.Join(root, "state.sqlite")
	requireExecFutureProbe(t, root, db, "System.assert(CapObj__c.Optional__c.getDescribe().isAccessible());"+submit)
	requireSavedSchedule(t, root, db)
	requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='true']);")

	h := (&foreignCommitServer{t: t, root: root, db: db}).beside()
	res := h.call(h.handler, http.MethodGet, "/services/data/v67.0/tooling/executeAnonymous/?anonymousBody="+url.QueryEscape(submit), "")
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"success":true`) {
		t.Fatalf("Tooling schedule: HTTP %d", res.Code)
	}
	h.handler.Close()
	requireSavedSchedule(t, root, db)
	requireExecFutureProbe(t, root, db, "System.assertEquals(1,[SELECT COUNT() FROM Account WHERE Name='false']);")
}

func TestExecMemorySchedule(t *testing.T) {
	t.Chdir(t.TempDir())
	const source = `class Tick implements Schedulable {
        public void execute(SchedulableContext c){System.debug('clock'+' fired');}
    }
    System.schedule('tick','0 0 * * * ?',new Tick());`
	for _, db := range []string{":memory:", "file:clock?mode=memory&cache=shared"} {
		t.Run(db, func(t *testing.T) {
			var out bytes.Buffer
			if err := runExec(t.Context(), []string{"--db", db, "--json", source}, &out); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "waitingJobs") || strings.Contains(out.String(), "glade server --db") {
				t.Error("offered a worker for a temporary database")
			}
			if !strings.Contains(out.String(), "clock fired") {
				t.Error("callback did not run before exit")
			}
		})
	}
}
