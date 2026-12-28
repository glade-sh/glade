package apextest

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The capture includes the trigger lists, map keys and values, Flow inserts,
// result Ids and exception indexes. Pin the full answer even for open gaps.
func TestTriggerRowOrderNative(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		for _, name := range []string{"dml_row_order", "dml_untyped_delete", "cascade_parent_runs", "mixed_save_runs", "mixed_run_checks", "mixed_key_exchange"} {
			t.Run(name, func(t *testing.T) {
				dir := "testdata/conformance/" + name
				type key struct{ api, method string }
				native, gaps := map[key]string{}, map[key]string{}
				classes := map[key]string{}
				for _, line := range capturedRows(t, dir, "org.tsv") {
					row := strings.SplitN(line, "\t", 4)
					for _, api := range strings.Fields(row[0]) {
						k := key{api, row[2]}
						if _, exists := native[k]; exists {
							t.Fatalf("duplicate native answer %v", k)
						}
						native[k], classes[k] = row[3], row[1]
					}
				}
				if _, err := os.Stat(dir + "/gaps.tsv"); err == nil {
					for _, line := range capturedRows(t, dir, "gaps.tsv") {
						row := strings.SplitN(line, "\t", 3)
						for _, api := range strings.Fields(row[0]) {
							k := key{api, row[1]}
							if native[k] == "" || native[k] == row[2] || gaps[k] != "" {
								t.Fatalf("invalid gap %v", k)
							}
							gaps[k] = row[2]
						}
					}
				} else if !os.IsNotExist(err) {
					t.Fatal(err)
				}
				cache := newConformanceProjectCache(t)
				for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
					t.Run(api, func(t *testing.T) {
						files := capturedProjectFiles(t, dir, api)
						if name == "mixed_key_exchange" {
							files["glade.yml"] = "test:\n  permissionSets: [EditRunItems]\n"
						}
						if name == "mixed_save_runs" {
							files["glade.yml"] = "test:\n  permissionSets: [Bx]\n"
							files["config/project-scratch-def.json"] = `{"edition":"Developer","features":["ContactsToMultipleAccounts"]}`
						}
						index := cache.index(t, api, files)
						// Capture projects can also include diagnostics without native rows.
						opts := Options{NoDiskCache: true, Parallelism: 4}
						var cases []TestCase
						for _, test := range Discover(index, opts) {
							if classes[key{api, test.MethodName}] == test.ClassName {
								cases = append(cases, test)
							}
						}
						if len(cases) == 0 {
							t.Fatal("no captured methods selected")
						}
						for _, suite := range RunCasesContext(t.Context(), index, opts, cases).Suites {
							for _, result := range suite.Cases {
								k := key{api, result.MethodName}
								want, ok := native[k]
								if !ok || classes[k] != result.ClassName || result.Problem == nil {
									t.Errorf("unexpected result for %v", k)
									continue
								}
								delete(native, k)
								got := strings.TrimSpace(strings.TrimPrefix(result.Problem.Message, "Assertion Failed: "))
								if text := strings.ReplaceAll(want, `\n`, "\n"); len(text) > capturedTextLimit && strings.HasPrefix(got, text) {
									got = text
								}
								got = strings.ReplaceAll(got, "\n", `\n`)
								if name == "dml_row_order" && !slices.Equal(dmlStepResults(got), dmlStepResults(want)) {
									t.Errorf("save results or exceptions for %v differ from the capture", k)
								}
								if name == "cascade_parent_runs" && sortedParentRuns(got) != want {
									t.Errorf("parent runs for %v differ from the captured batches", k)
								}
								if gap, ok := gaps[k]; ok {
									want = gap
								}
								if got != want {
									t.Errorf("%s\t%s\t%s\t%s", name, api, k.method, got)
								}
							}
						}
					})
				}
				if len(native) != 0 {
					t.Errorf("missed %d captured methods", len(native))
				}
			})
		}
	})
}

// Compare the native result of every step even when its trigger log has
// an open gap. The full text is checked separately above.
func dmlStepResults(text string) []string {
	steps := strings.Split(text, `\n`)
	for i, step := range steps {
		name, _, _ := strings.Cut(step, ": ")
		steps[i] = name
		for _, sep := range []string{" ! ", " = "} {
			if _, result, ok := strings.Cut(step, sep); ok {
				steps[i] += sep + result
				break
			}
		}
	}
	return steps
}

// The two orgs ran the objects in different orders. The capture sorts
// whole runs per step. Keep the raw comparison above as well.
func sortedParentRuns(text string) string {
	steps := strings.Split(text, `\n`)
	for i, step := range steps {
		name, events, ok := strings.Cut(step, ": ")
		if !ok || !strings.HasSuffix(events, "]") {
			continue
		}
		runs := strings.Split(strings.TrimSuffix(events, "]"), "] ")
		slices.Sort(runs)
		steps[i] = name + ": " + strings.Join(runs, "] ") + "]"
	}
	return strings.Join(steps, `\n`)
}

// Exercise the same non-involutive permutation in saved and anonymous Apex.
// The outer and nested statements each have their own trigger positions.
func TestTriggerRowOrderWriteBack(t *testing.T) {
	const trigger = `trigger OrderEdits on Account (before update) {
		for (Integer i = 0; i < Trigger.size; i++) {
			Account a = Trigger.new[i];
			System.assertEquals(a.Id, Trigger.old[i].Id);
			a.Description = Trigger.old[i].Name + '/' + i;
			if (a.Name == 'bad') a.addError('refused ' + Trigger.old[i].Name);
		}
		if (Trigger.new[0].Name == 'outer') {
			update [SELECT Id, Name FROM Account WHERE Name LIKE 'inner%' ORDER BY Id DESC];
		}
	}`
	const body = `
		List<Account> a = new List<Account>();
		for (String n : new List<String>{'outer','second','third','fourth','innerA','innerB'}) a.add(new Account(Name=n));
		insert a;
		a[1].Name = 'bad';
		List<Account> batch = new List<Account>{a[2], a[0], a[1], a[3]};
		Database.SaveResult[] saved = Database.update(batch, false);
		for (Integer i = 0; i < 4; i++) {
			System.assertEquals(batch[i].Id, saved[i].getId());
			System.assertEquals(i != 2, saved[i].isSuccess());
		}
		System.assertEquals('refused second', saved[2].getErrors()[0].getMessage());
		List<Account> rows = [SELECT Id, Description FROM Account ORDER BY Id];
		System.assertEquals(6, rows.size());
		List<String> want = new List<String>{'outer/0',null,'third/1','fourth/2','innerA/0','innerB/1'};
		for (Integer i = 0; i < rows.size(); i++) System.assertEquals(want[i], rows[i].Description);
		try {
			update batch;
			System.assert(false);
		} catch (DmlException e) {
			System.assertEquals(2, e.getDmlIndex(0));
			System.assertEquals(a[1].Id, e.getDmlId(0));
		}
	`
	inBothTiers(t, func(t *testing.T) {
		const api = "68.0"
		index := newConformanceProjectCache(t).index(t, api, map[string]string{
			"force-app/main/default/triggers/OrderEdits.trigger": trigger,
			"force-app/main/default/classes/OrderRelay.cls":      "public with sharing class OrderRelay { public static void save() {" + body + "} }",
			"force-app/main/default/classes/OrderTest.cls":       "@IsTest private class OrderTest { @IsTest static void relay() { OrderRelay.save(); } }",
		})
		run := Run(index, Options{NoDiskCache: true})
		if run.Summary().Passed != 1 {
			t.Errorf("saved Apex %v, %s", run.Summary(), firstRunProblem(run))
		}
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := requestRunner(t, index, api).execute(program); err != nil {
			t.Fatal(err)
		}
	})
}

// A detail splits a key exchange but must still delete before its master.
// NATIVE mixed_key_exchange/org.tsv:2, update at 50.0, 62.0, 67.0 and 68.0.
func TestTriggerRowOrderMixedWrites(t *testing.T) {
	inBothTiers(t, func(t *testing.T) {
		const api = "67.0"
		files := capturedProjectFiles(t, "testdata/conformance/dml_row_order", api)
		const root = "force-app/main/default/"
		delete(files, root+"classes/L2OrTest.cls")
		delete(files, root+"classes/L2OrTest.cls-meta.xml")
		const field = root + "objects/L2OrP__c/fields/Note__c.field-meta.xml"
		files[field] = strings.Replace(files[field], "</CustomField>", "<unique>true</unique></CustomField>", 1)
		files[root+"classes/MixedWrites.cls"] = `@IsTest private class MixedWrites {
			@IsTest static void save() {
				L2Or.grant();
				System.runAs(new User(Id=UserInfo.getUserId())) { change(); }
			}
			static void change() {
				L2OrP__c a = new L2OrP__c(Name='a', Note__c='A');
				L2OrP__c b = new L2OrP__c(Name='b', Note__c='B');
				insert new List<L2OrP__c>{a,b};
				L2OrC__c d = new L2OrC__c(Name='d', P__c=b.Id);
				insert as system d;
				d = new L2OrC__c(Id=d.Id);
				b.Note__c = 'A';
				a.Note__c = 'B';
				try {
					update new List<SObject>{b,d,a};
					System.assert(false, 'a later group cannot release a key');
				} catch (DmlException e) {
					System.assertEquals(2, e.getNumDml());
					System.assertEquals(0, e.getDmlIndex(0));
					System.assertEquals(2, e.getDmlIndex(1));
					System.assertEquals('DUPLICATE_VALUE', String.valueOf(e.getDmlStatusCode(0)));
					System.assertEquals('DUPLICATE_VALUE', String.valueOf(e.getDmlStatusCode(1)));
				}
				System.assertEquals(a.Id, [SELECT Id FROM L2OrP__c WHERE Note__c = 'A'].Id);
				update new List<SObject>{b,a,d};
				System.assertEquals(b.Id, [SELECT Id FROM L2OrP__c WHERE Note__c = 'A'].Id);
				delete new List<SObject>{a,d,b};
				System.assertEquals(0, [SELECT count() FROM L2OrP__c]);
				System.assertEquals(0, [SELECT count() FROM L2OrC__c]);
			}
		}`
		run := Run(newConformanceProjectCache(t).index(t, api, files), Options{NoDiskCache: true})
		if run.Summary().Passed != 1 {
			t.Fatalf("%v, %s", run.Summary(), firstRunProblem(run))
		}
	})
}
