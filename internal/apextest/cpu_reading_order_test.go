package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/typesys"
)

const cpuReadingClass = `@IsTest private class CpuReading {
	static Integer spin() { Integer n = 0; for (Integer i = 0; i < 3000; i++) { n++; } return Limits.getCpuTime(); }
	static void after(String what, Integer before) {
		Integer now = Limits.getCpuTime();
		System.assert(now > before, what + ' ' + before + ' -> ' + now);
	}
	@IsTest static void dml() {
		Integer at = spin();
		List<Account> rows = new List<Account>();
		for (Integer i = 0; i < 400; i++) { rows.add(new Account(Name = 'a' + i)); }
		insert rows; after('insert', at); at = Limits.getCpuTime();
		update rows; after('large update', at); at = Limits.getCpuTime();
		Database.update(rows, false); after('partial update', at); at = Limits.getCpuTime();
		List<Account> mixed = new List<Account>{ rows[0], new Account() };
		Database.upsert(mixed, false); after('partial upsert', at); at = Limits.getCpuTime();
		Database.merge(rows[0], rows[1]); after('merge', at); at = Limits.getCpuTime();
		delete rows[2]; after('delete', at); at = Limits.getCpuTime();
		undelete rows[2]; after('undelete', at); at = Limits.getCpuTime();
		Savepoint s = Database.setSavepoint();
		update rows[3]; Database.rollback(s); after('rollback', at); at = Limits.getCpuTime();
		Lead l = new Lead(LastName = 'l', Company = 'c'); insert l; at = Limits.getCpuTime();
		Database.LeadConvert c = new Database.LeadConvert(); c.setLeadId(l.Id); c.setConvertedStatus('Closed - Converted'); c.setDoNotCreateOpportunity(true);
		Database.convertLead(c); after('convert', at); at = Limits.getCpuTime();
		try { insert new Account(); } catch (DmlException e) {} after('failed insert', at);
	}
	@IsTest static void boundary() {
		Integer first = spin();
		Test.startTest();
		Integer inside = spin();
		System.enqueueJob(new CpuJob());
		Test.stopTest();
		System.assert(Limits.getCpuTime() >= first, 'after stopTest ' + first);
	}
}`

// A CPU reading counts the work of its own transaction: it moves forward
// through saves of every kind, in triggers and in each job, and a job starts
// its own count.
func TestCPUReadingMovesForward(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	root := t.TempDir()
	meta := `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`
	files := map[string]string{
		"sfdx-project.json":                                      `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`,
		"force-app/main/default/classes/CpuReading.cls":          cpuReadingClass,
		"force-app/main/default/classes/CpuReading.cls-meta.xml": meta,
		"force-app/main/default/classes/CpuJob.cls": `public class CpuJob implements Queueable { public void execute(QueueableContext c) {
			Integer start = Limits.getCpuTime(); System.assert(start < 3, 'job starts at ' + start);
			Integer n = 0; for (Integer i = 0; i < 3000; i++) { n++; }
			System.assert(Limits.getCpuTime() > start, 'job spin ' + start);
			Integer at = Limits.getCpuTime(); insert new Account(Name = 'j');
			System.assert(Limits.getCpuTime() > at, 'job insert ' + at); } }`,
		"force-app/main/default/classes/CpuJob.cls-meta.xml": meta,
		"force-app/main/default/triggers/CpuTrig.trigger": `trigger CpuTrig on Account (before insert, after update) {
			Integer at = Limits.getCpuTime(); Integer n = 0; for (Integer i = 0; i < 2000; i++) { n++; }
			System.assert(Limits.getCpuTime() > at, 'trigger ' + at); }`,
		"force-app/main/default/triggers/CpuTrig.trigger-meta.xml": `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`,
	}
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	report := Run(typesys.Build(p, s), Options{SelectedClasses: []string{"CpuReading"}, NoDiskCache: true, Parallelism: 1})
	cases := 0
	for _, suite := range report.Suites {
		for _, c := range suite.Cases {
			cases++
			if c.Status != testreport.StatusPass {
				t.Errorf("%s: %s", c.MethodName, fmt.Sprintf("%+v", c.Problem))
			}
		}
	}
	if cases != 2 {
		t.Fatalf("ran %d cases", cases)
	}
}
