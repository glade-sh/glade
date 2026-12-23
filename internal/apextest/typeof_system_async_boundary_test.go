package apextest

import (
	"os"
	"path/filepath"
	"testing"
)

// The native order rows cover a Queueable and an @future method:
// NATIVE queueable-map query_projection_typeof_maps/org.tsv:10 istest 68.0
// NATIVE future-keys query_projection_typeof_probes/org.tsv:19 istest 68.0
// No row shows Batch Apex or a Schedulable, so both keep the merge-base
// key order Id,What,WhatId. Each job records its keys on the Task so the
// test also proves that the job ran.
func TestSystemTypeofBatchAndScheduledKeepMergeBaseOrder(t *testing.T) {
	const source = `@IsTest(SeeAllData=false)
private without sharing class TaskKeysInJobs implements Database.Batchable<Id>, Schedulable {
    private Id tid;
    private TaskKeysInJobs(Id tid) { this.tid = tid; }
    public Iterable<Id> start(Database.BatchableContext c) { return new List<Id>{tid}; }
    public void execute(Database.BatchableContext c, List<Id> ids) { record(ids[0], 'batch'); }
    public void finish(Database.BatchableContext c) {}
    public void execute(SchedulableContext c) { record(tid, 'scheduled'); }
    private static void record(Id tid, String kind) {
        SObject row = Database.query('SELECT Id, TYPEOF What WHEN Account THEN Phone END FROM Task WHERE Id = :tid WITH SYSTEM_MODE')[0];
        String keys = String.join(new List<String>(row.getPopulatedFieldsAsMap().keySet()), ',');
        update as system new Task(Id = tid, Subject = kind + '=' + keys);
    }
    private static Id seed() {
        Account a = new Account(Name = 'Sample', Phone = '555-0100');
        insert as system a;
        Task t = new Task(Subject = 'Sample', WhatId = a.Id);
        insert as system t;
        return t.Id;
    }
    @IsTest static void inBatch() {
        Id tid = seed();
        Test.startTest();
        Database.executeBatch(new TaskKeysInJobs(tid));
        Test.stopTest();
        System.assertEquals('batch=Id,What,WhatId', [SELECT Subject FROM Task WHERE Id = :tid WITH SYSTEM_MODE].Subject);
    }
    @IsTest static void inSchedule() {
        Id tid = seed();
        Test.startTest();
        System.schedule('TaskKeysInJobs', '0 0 0 1 1 ? 2099', new TaskKeysInJobs(tid));
        Test.stopTest();
        System.assertEquals('scheduled=Id,What,WhatId', [SELECT Subject FROM Task WHERE Id = :tid WITH SYSTEM_MODE].Subject);
    }
}
`
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			dir := t.TempDir()
			classes := filepath.Join(dir, "project", "force-app", "main", "default", "classes")
			if err := os.MkdirAll(classes, 0o755); err != nil {
				t.Fatal(err)
			}
			write := func(path, body string) {
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(filepath.Join(dir, "project", "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			write(filepath.Join(classes, "TaskKeysInJobs.cls"), source)
			write(filepath.Join(classes, "TaskKeysInJobs.cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			f := newRouteRowsFixture(t, dir, api)
			if errs := f.projectErrors(); len(errs) > 0 {
				t.Fatalf("project errors: %v", errs)
			}
			got := f.istest("TaskKeysInJobs")
			for _, method := range []string{"inBatch", "inSchedule"} {
				if got[method] != "Pass" {
					t.Errorf("%s: want merge-base order, got %q", method, got[method])
				}
			}
		})
	}
}
