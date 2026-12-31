package gladecli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The AsyncApexJob of a batch outside a test after a failed start, execute or
// finish, and of one that scheduleBatch queued.
//
// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/jobs.tsv batch,batch_fail_start,batch_fail_execute,batch_fail_finish,schedule_batch 62.0,68.0
func TestExecBatchFailureJobsNativeConformance(t *testing.T) {
	const dir = "../server/testdata/job_log_kinds/"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	ran := 0
	for _, line := range strings.Split(strings.TrimSpace(read("jobs.tsv")), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if len(cells) != 11 {
			t.Fatalf("invalid jobs.tsv row %q", line)
		}
		org, name, api := cells[0], cells[1], cells[2]
		if org != "A" {
			continue
		}
		extended := strings.Replace(cells[10], "None", "null", 1)
		want := strings.Join([]string{cells[6], cells[7], cells[8], cells[9], extended}, "|")
		ran++
		t.Run(api+"/"+name, func(t *testing.T) {
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			class := filepath.Join(root, "force-app/main/default/classes/LgBatch.cls")
			writeTestFile(t, class, read("classes/LgBatch.cls"))
			writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			db := filepath.Join(root, "state.sqlite")
			run := func(source string) []string {
				t.Helper()
				var out bytes.Buffer
				if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &out); err != nil {
					t.Fatal(err)
				}
				var result struct{ Debug []string }
				decodeCLIEnvelopeData(t, out.Bytes(), "exec", &result)
				return result.Debug
			}
			// The captured schedule waited a minute; glade exec runs only what
			// is due, so this one is due at once.
			run(strings.Replace(read("cases/"+name+".apex"), "), 1, 200)", "), 0, 200)", 1))
			got := run(`AsyncApexJob j = [SELECT Status, TotalJobItems, JobItemsProcessed, NumberOfErrors, ExtendedStatus FROM AsyncApexJob WHERE JobType = 'BatchApex'];
				System.debug(j.Status + '|' + j.TotalJobItems + '|' + j.JobItemsProcessed + '|' + j.NumberOfErrors + '|' + j.ExtendedStatus);`)
			if !slices.Equal(got, []string{want}) {
				t.Errorf("AsyncApexJob %q, Salesforce %q", got, want)
			}
		})
	}
	if ran != 10 {
		t.Fatalf("ran %d rows", ran)
	}
}

// A failed scope takes back its own records and events; the scopes around it
// and finish keep theirs.
func TestExecBatchExecuteFailureRollsBackItsScopeOnly(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	class := filepath.Join(root, "force-app/main/default/classes/ScopeBatch.cls")
	writeTestFile(t, class, `public class ScopeBatch implements Database.Batchable<SObject> {
		public Iterable<SObject> start(Database.BatchableContext c) {
			return new List<SObject>{ new Account(Name='one'), new Account(Name='two'), new Account(Name='three') };
		}
		public void execute(Database.BatchableContext c, List<SObject> rows) {
			insert rows;
			System.assert(rows[0].get('Name') != 'two', 'second scope');
		}
		public void finish(Database.BatchableContext c) { insert new Account(Name='finish'); }
	}`)
	writeTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	db := filepath.Join(root, "state.sqlite")
	run := func(source string) {
		t.Helper()
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &bytes.Buffer{}); err != nil {
			t.Fatal(err)
		}
	}
	run("Database.executeBatch(new ScopeBatch(), 1);")
	run(`List<String> names = new List<String>();
		for (Account a : [SELECT Name FROM Account ORDER BY Name]) { names.add(a.Name); }
		System.assertEquals('finish,one,three', String.join(names, ','));
		AsyncApexJob j = [SELECT Status, TotalJobItems, JobItemsProcessed, NumberOfErrors, ExtendedStatus FROM AsyncApexJob WHERE JobType = 'BatchApex'];
		System.assertEquals('Completed', j.Status);
		System.assertEquals(3, j.JobItemsProcessed);
		System.assertEquals(1, j.NumberOfErrors);
		System.assertEquals('First error: Assertion Failed: second scope', j.ExtendedStatus);`)
}
