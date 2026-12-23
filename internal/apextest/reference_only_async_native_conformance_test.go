package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// reference_only_async/org.tsv: @future, Queueable, Schedulable and Batchable
// jobs of each sharing declaration, drained by a test class of each
// declaration. The answer depends on the classes inside the job alone.
func TestReferenceOnlyAsyncNativeConformance(t *testing.T) {
	rows := readReferenceOnlyNativeTable(t, "testdata/conformance/reference_only_async/org.tsv", 6)[1:]
	if len(rows) != 420 {
		t.Fatalf("native rows=%d", len(rows))
	}
	const (
		observe = "String o = 'tf=' + String.valueOf(Type.forName('FieldServiceMobileExtension') == null) + ';fields='; o += FieldServiceMobileExtension.SObjectType.getDescribe().fields.getMap().size(); try { List<SObject> l = [select Id from FieldServiceMobileExtension]; o += ';q=' + l.size(); } catch (Exception e) { o += ';q=' + e.getTypeName(); } "
		save    = "insert new Account(Name = o); "
	)
	declarations := map[string]string{"with": "with sharing ", "without": "without sharing ", "inherited": "inherited sharing ", "none": ""}
	// CLASS stands for the class name, WORK for the statements of the job.
	jobs := map[string]struct{ body, call, work string }{
		"Future":          {"{ @future public static void go() { WORK} }", "CLASS.go();", observe + save},
		"Queueable":       {"implements Queueable { public void execute(QueueableContext c) { WORK} }", "System.enqueueJob(new CLASS());", observe + save},
		"QueueableHelper": {"implements Queueable { public void execute(QueueableContext c) { WORK} }", "System.enqueueJob(new CLASS());", "String o = Helper.get(); " + save},
		"QueueableVia":    {"implements Queueable { public void execute(QueueableContext c) { WORK} }", "Enqueuer.go(new CLASS());", observe + save},
		"Schedulable":     {"implements Schedulable { public void execute(SchedulableContext c) { WORK} }", "System.schedule('CLASS', '0 0 0 1 1 ? 2099', new CLASS());", observe + save},
		"Batch":           {"implements Database.Batchable<Integer> { public Iterable<Integer> start(Database.BatchableContext c) { return new List<Integer>{1}; } public void execute(Database.BatchableContext c, List<Integer> x) { WORK} public void finish(Database.BatchableContext c) {} }", "Database.executeBatch(new CLASS());", observe + save},
	}
	for _, api := range []string{"58", "62", "66", "67", "68"} {
		t.Run(api, func(t *testing.T) {
			version := api + ".0"
			classes := map[string][2]string{
				"Helper":   {version, "public class Helper { public static String get() { " + observe + "return o; } }"},
				"Enqueuer": {version, "public without sharing class Enqueuer { public static void go(Queueable q) { System.enqueueJob(q); } }"},
			}
			want := make(map[string]string)
			methods := make(map[string]string)
			for _, row := range rows {
				if row[0] != api {
					continue
				}
				entry, kind, declared := row[2], row[3], row[4]
				job, known := jobs[kind]
				declaration, declaredKnown := declarations[declared]
				if _, entryKnown := declarations[entry]; !known || !declaredKnown || !entryKnown || row[1] != api {
					t.Fatalf("invalid native row: %v", row)
				}
				class, method := "Job"+kind+declared, "from_"+entry+"_"+kind+"_"+declared
				if want[method] != "" {
					t.Fatalf("repeated native row: %v", row)
				}
				classes[class] = [2]string{version, "public " + declaration + "class " + class + " " + strings.ReplaceAll(job.body, "WORK", job.work)}
				want[method] = "System.AssertException: Assertion Failed: OBS|" + row[5]
				methods[entry] += fmt.Sprintf("@IsTest static void %s() { Test.startTest(); %s Test.stopTest(); List<Account> a = [select Name from Account]; System.assert(false, 'OBS|' + (a.isEmpty() ? 'NOROW' : a[0].Name)); }\n", method, strings.ReplaceAll(job.call, "CLASS", class))
			}
			var tests []string
			for _, entry := range sortedKeys(methods) {
				class := "AsyncTest" + entry
				tests = append(tests, class)
				classes[class] = [2]string{version, "@IsTest private " + declarations[entry] + "class " + class + " {\n" + methods[entry] + "}"}
			}
			got := referenceOnlyOutcomes(t, referenceOnlySharingIndex(t, version, classes), tests...)
			if len(got) != len(want) || len(want) != 84 {
				t.Fatalf("results=%d want=%d", len(got), len(want))
			}
			for _, method := range sortedKeys(want) {
				if got[method] != want[method] {
					t.Errorf("%s native=%q; Glade=%q", method, want[method], got[method])
				}
			}
		})
	}
}
