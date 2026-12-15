package apextest

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// NATIVE rows: testdata/conformance/flow_after_save_self_update/org.tsv.
// A record-triggered after-save Flow whose Update Records element writes the
// triggering record does not run any record-triggered Flow again for that
// write, whether or not the write changes a field, at APIs 50.0, 62.0, 67.0
// and 68.0. Glade ran the Flow again for each such write until it hit its
// recursion limit.
func TestFlowAfterSaveSelfUpdateNativeConformance(t *testing.T) {
	runFlowSelfUpdateNative(t, "testdata/conformance/flow_after_save_self_update")
}

// NATIVE rows: testdata/conformance/flow_after_save_self_update_triggers/org.tsv.
// The same write also runs the object's before and after update Apex triggers,
// once per batch (the A and B tags): A1=1,B1=1 for one record and A3=3,B3=3 for
// a three-record insert, whose three interviews write through one update.
func TestFlowAfterSaveSelfUpdateTriggersNativeConformance(t *testing.T) {
	runFlowSelfUpdateNative(t, "testdata/conformance/flow_after_save_self_update_triggers")
}

func runFlowSelfUpdateNative(t *testing.T, fixture string) {
	read := func(path string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join(fixture, path))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	type native struct{ id, api, outcome string }
	var rows []native
	for line, row := range strings.Split(strings.TrimSpace(read("org.tsv")), "\n")[1:] {
		cols := strings.Split(row, "\t")
		if len(cols) < 9 || cols[2] != "anonymous" || cols[3] != "True" || cols[4] != "True" || !strings.HasPrefix(cols[8], "cleaned") {
			t.Fatalf("invalid native row %d: %s", line+2, row)
		}
		rows = append(rows, native{cols[0], cols[1], strings.ReplaceAll(cols[5], "&#124;", "|")})
	}
	if len(rows) == 0 {
		t.Fatal("no native rows")
	}
	debug := regexp.MustCompile(`System\.debug\((?s:(.*))\);\s*$`)
	for i, row := range rows {
		t.Run(row.id+"/"+row.api, func(t *testing.T) {
			line := i + 2
			apex := read(row.id + ".apex")
			if !debug.MatchString(apex) {
				t.Fatal("fixture apex changed")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, row.api))
			writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [RE]\n")
			err := filepath.WalkDir(filepath.Join(fixture, "project/force-app"), func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				name, err := filepath.Rel(filepath.Join(fixture, "project"), path)
				if err != nil {
					return err
				}
				body := read(filepath.Join("project", name))
				if strings.HasSuffix(name, "trigger-meta.xml") {
					// The capture ran each trigger at the case's API; Flows stay at 62.0.
					body = strings.Replace(body, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+row.api+"</apiVersion>", 1)
				}
				writeFile(t, filepath.Join(root, name), body)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			org := capturedFixtureOrg(t, index, row.api)
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			observed, err := runAnonymousObservation(t, runner, index, apex, row.api)
			if err != nil || len(observed.Debug) != 1 || observed.Debug[0] != row.outcome {
				t.Fatalf("NATIVE %s/org.tsv:%d anonymous %s: want %q, got %q, error %v", filepath.Base(fixture), line, row.api, row.outcome, observed.Debug, err)
			}
			// Retain the saved-class route as a separate local control.
			probe := "@IsTest private class SelfUpdateProbe { @IsTest static void observe() {\n" +
				debug.ReplaceAllString(apex, "System.assert(false, $1);") + "\n} }"
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/SelfUpdateProbe.cls"), probe)
			index = loadTestIndex(t, root)
			run := Run(index, Options{SelectedClasses: []string{"SelfUpdateProbe"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if run.Summary().Total != 1 || len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("unexpected test selection: %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil {
				t.Fatal("probe did not report")
			}
			got, want := problem.Message, row.outcome
			if !strings.Contains(got, want) {
				t.Fatalf("NATIVE %s/org.tsv:%d saved control %s: want %q; Glade %q", filepath.Base(fixture), line, row.api, want, got)
			}
		})
	}
}

// NATIVE flow_after_save_self_update_triggers/org.tsv:4,8 establishes the
// update trigger boundary at API 67. NATIVE trigger_dml_failure/org.tsv:12,36
// shows after-update row rollback and a surviving sibling. These local
// controls combine those boundaries without assuming a Flow error envelope.
// The before-partial and after-exception-partial controls follow the
// documented order of execution: a row rejected in before update is not
// saved, so the survivors' after-update triggers cannot see its Flow write,
// and an after-update exception fails only the rows that reached it.
func TestFlowSelfUpdateTriggerWrites(t *testing.T) {
	const fixture = "testdata/conformance/flow_after_save_self_update_triggers/project/force-app"
	for _, tc := range []struct{ name, trigger, source string }{
		{"reject", `trigger TT on Account (after update) {
            for(Account a: Trigger.new) a.addError('rejected self update');
        }`, `try { insert new Account(Name='RA'); System.assert(false, 'accepted rejected save'); }
           catch (DmlException e) { System.assert(e.getMessage().contains('rejected self update'),e.getMessage()); }
           System.assertEquals(0,[SELECT count() FROM Account WHERE Name='RA']);
           System.assertEquals(0,[SELECT count() FROM LG__c]);`},
		{"partial", `trigger TT on Account (after update) {
            for (Account a : Trigger.new) {
                if (Trigger.oldMap.get(a.Id).Note__c == 'reject') a.addError('rejected self update');
            }
        }`, `List<Database.SaveResult> rows = Database.insert(new List<Account>{
               new Account(Name='RA'),new Account(Name='RA',Note__c='reject')}, false);
           System.assertEquals(true,rows[0].isSuccess());
           System.assertEquals(false,rows[1].isSuccess());
           System.assertEquals('rejected self update',rows[1].getErrors()[0].getMessage());
           System.assertEquals(1,[SELECT count() FROM Account WHERE Name='RA']);
           System.assertEquals(1,[SELECT count() FROM LG__c]);`},
		{"before-partial", `trigger TT on Account (before update, after update) {
            if (Trigger.isBefore) {
                for (Account a : Trigger.new) {
                    if (Trigger.oldMap.get(a.Id).Note__c == 'reject') a.addError('rejected before update');
                }
            } else {
                Integer seen = [SELECT count() FROM Account WHERE Note__c = 'x' AND Id NOT IN :Trigger.newMap.keySet()];
                for (Account a : Trigger.new) { if (seen > 0) a.addError('survivor saw rejected write'); }
            }
        }`, `List<Database.SaveResult> rows = Database.insert(new List<Account>{
               new Account(Name='RA'),new Account(Name='RA',Note__c='reject')}, false);
           System.assertEquals(true,rows[0].isSuccess());
           System.assertEquals(false,rows[1].isSuccess());
           System.assertEquals('rejected before update',rows[1].getErrors()[0].getMessage());
           System.assertEquals(1,[SELECT count() FROM Account WHERE Name='RA']);
           System.assertEquals('x',[SELECT Note__c FROM Account WHERE Name='RA'].Note__c);
           System.assertEquals(1,[SELECT count() FROM LG__c]);`},
		{"after-exception-partial", `trigger TT on Account (before update, after update) {
            if (Trigger.isBefore) {
                for (Account a : Trigger.new) {
                    if (Trigger.oldMap.get(a.Id).Note__c == 'reject') a.addError('rejected before update');
                }
            } else {
                throw new IllegalArgumentException('after update failed');
            }
        }`, `List<Database.SaveResult> rows = Database.insert(new List<Account>{
               new Account(Name='RA'),new Account(Name='RA',Note__c='reject')}, false);
           System.assertEquals(false,rows[0].isSuccess());
           System.assert(rows[0].getErrors()[0].getMessage().contains('after update failed'),rows[0].getErrors()[0].getMessage());
           System.assertEquals('rejected before update',rows[1].getErrors()[0].getMessage());
           System.assertEquals(0,[SELECT count() FROM Account WHERE Name='RA']);
           System.assertEquals(0,[SELECT count() FROM LG__c]);`},
		{"successive", `trigger TT on Account (before update, after update) {
            for(Account a: Trigger.new) {
                System.debug((Trigger.isBefore?'before ':'after ')+Trigger.oldMap.get(a.Id).Note__c+'>'+a.Note__c);
            }
        }`, `Account a = new Account(Name='RA',Note__c='A'); insert a;
           System.assertEquals('C',[SELECT Note__c FROM Account WHERE Id=:a.Id].Note__c);`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
			writeCapturedAssignments(t, root, "RE")
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(fixture)); err != nil {
				t.Fatal(err)
			}
			base := filepath.Join(root, "force-app/main/default")
			writeFile(t, filepath.Join(base, "triggers/TT.trigger"), tc.trigger)
			writeFile(t, filepath.Join(base, "triggers/TT.trigger-meta.xml"), `<ApexTrigger><apiVersion>67.0</apiVersion><status>Active</status></ApexTrigger>`)
			if tc.name == "successive" {
				path := filepath.Join(base, "flows/RA.flow-meta.xml")
				body := readTestFile(t, path)
				body = strings.Replace(body, "<stringValue>x</stringValue>", "<stringValue>B</stringValue>", 1)
				start, end := strings.Index(body, "<assignments>"), strings.Index(body, "<recordCreates>")
				second := strings.NewReplacer("Asg", "AsgNext", "Upd<", "UpdNext<", "<stringValue>B</stringValue>", "<stringValue>C</stringValue>").Replace(body[start:end])
				first := strings.Replace(body[start:end], "<inputReference>", "<connector><targetReference>AsgNext</targetReference></connector><inputReference>", 1)
				writeFile(t, path, body[:start]+first+second+body[end:])
			}
			index := loadTestIndex(t, root)
			org := capturedFixtureOrg(t, index, "67.0")
			runtime := CompileProjectRuntimeForRequest(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			observed, err := runAnonymousObservation(t, runner, index, tc.source, "67.0")
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "successive" && strings.Join(observed.Debug, ",") != "before A>B,after A>B,before B>C,after B>C" {
				t.Fatalf("trigger images: %q", observed.Debug)
			}
		})
	}
}
