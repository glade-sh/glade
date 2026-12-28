package apextest

import (
	"os"
	"path/filepath"
	"testing"
)

// Check stored values separately from trigger counts and statement charges.
// NATIVE flow_save_order/org.tsv mixed, validation, assignment, pairedNotices.
func TestFlowSaveOrderControls(t *testing.T) {
	const root = "testdata/conformance/flow_save_order"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, "force-app/main/default", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	files := map[string]string{}
	for _, name := range []string{
		"flows/FollowPeers.flow-meta.xml", "flows/CopyShortText.flow-meta.xml",
		"flows/WriteThenAssign.flow-meta.xml", "flows/AddFromNotice.flow-meta.xml",
		"flows/MarkFromNotice.flow-meta.xml", "objects/Account/fields/ShortText__c.field-meta.xml",
		"objects/SaveNotice__e/SaveNotice__e.object-meta.xml", "objects/SaveNotice__e/fields/Note__c.field-meta.xml",
	} {
		files["force-app/main/default/"+name] = read(name)
	}
	classes := map[string]string{
		"SaveOrder": read("classes/SaveOrder.cls"),
		"SaveControls": `@IsTest private class SaveControls {
            @IsTest static void mixed() {
                String actual = SaveOrder.peers(false);
                System.assert(actual.startsWith('ok ok ') && actual.endsWith('visited 2'), actual);
            }
            @IsTest static void validation() {
                System.assertEquals('ok STRING_TOO_LONG ok/null', SaveOrder.copyText('ok','toolong'));
            }
            @IsTest static void assignment() {
                String actual = SaveOrder.finish(151);
                System.assert(actual.endsWith('marked 151'), actual);
            }
            @IsTest static void subscribers() {
                EventBus.publish(new List<SaveNotice__e>{new SaveNotice__e(Note__c='first'), new SaveNotice__e(Note__c='second')});
                Test.getEventBus().deliver();
                System.assertEquals(2, [SELECT count() FROM Account WHERE Site='visited']);
            }
        }`,
	}
	index := flowRefsIndex(t, "66.0", classes, files)
	inBothTiers(t, func(t *testing.T) {
		for _, method := range []string{"mixed", "validation", "assignment", "subscribers"} {
			t.Run(method, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"SaveControls"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v %s", s, firstRunProblem(run))
				}
			})
		}
	})
}

// NATIVE flow_save_order/org.tsv:2-61, flow_save_grouping/org.tsv:2-41,
// flow_save_scope/org.tsv:2-37, flow_save_equal_values/org.tsv:2-29 and
// flow_save_text/org.tsv:2-33. Anonymous and istest, 50.0 62.0 67.0 68.0.
func TestFlowSaveOrderNativeConformance(t *testing.T) {
	for _, family := range []string{"order", "grouping", "scope", "equal_values", "text"} {
		t.Run(family, func(t *testing.T) {
			inBothTiers(t, func(t *testing.T) { compareCapturedAnswers(t, "flow_save_"+family) })
		})
	}
}

// A save of many records can defer a flow's writes. A failed delete keeps
// the text a single interview gets (platform_event_flow_elements/faults
// R10), and another flow sees the writes of the rows before its own.
func TestFlowSaveMultiRecordAnswers(t *testing.T) {
	flow := func(name, element string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><label>` + name + `</label><processType>AutoLaunchedFlow</processType>` + element + `<start><connector><targetReference>Go</targetReference></connector><filterLogic>and</filterLogic><filters><field>LastName</field><operator>EqualTo</operator><value><stringValue>` + name + `</stringValue></value></filters><object>Contact</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start><status>Active</status></Flow>`
	}
	byTitle := `<filterLogic>and</filterLogic><filters><field>Name</field><operator>EqualTo</operator><value><elementReference>$Record.Title</elementReference></value></filters>`
	files := map[string]string{
		"force-app/main/default/flows/Removes.flow-meta.xml": flow("Removes", `<recordDeletes><name>Go</name><label>Go</label>`+byTitle+`<object>Account</object></recordDeletes>`),
		"force-app/main/default/flows/Marks.flow-meta.xml":   flow("Marks", `<recordUpdates><name>Go</name><label>Go</label><inputAssignments><field>Site</field><value><stringValue>seen</stringValue></value></inputAssignments><inputReference>$Record.Account</inputReference></recordUpdates>`),
		"force-app/main/default/flows/Reads.flow-meta.xml":   flow("Reads", `<recordUpdates><name>Go</name><label>Go</label>`+byTitle+`<filters><field>Site</field><operator>EqualTo</operator><value><stringValue>seen</stringValue></value></filters><inputAssignments><field>Description</field><value><stringValue>saw</stringValue></value></inputAssignments><object>Account</object></recordUpdates>`),
	}
	classes := map[string]string{"SaveMany": `@IsTest private class SaveMany {
        static List<Contact> removes(Integer extra) {
            insert new List<Account>{new Account(Name='kid'), new Account(Name='bare')};
            insert new Case(AccountId=[SELECT Id FROM Account WHERE Name='kid'].Id, Subject='x');
            List<Contact> rows = new List<Contact>{new Contact(LastName='Removes', Title='kid')};
            for (Integer i = 0; i < extra; i++) rows.add(new Contact(LastName='Removes', Title='bare'));
            return rows;
        }
        static void wrapped(String message) {
            System.assert(message.contains('We can\'t save this record because the “Removes” process failed.'), message);
            System.assert(message.contains('CANNOT_EXECUTE_FLOW_TRIGGER: The flow tried to delete these records: '), message);
        }
        static void failsAll(Integer extra) {
            try {
                insert removes(extra);
                System.assert(false, 'saved');
            } catch (DmlException e) {
                System.assertEquals('DELETE_FAILED', String.valueOf(e.getDmlStatusCode(0)));
                wrapped(e.getMessage());
            }
        }
        @IsTest static void singleDelete() { failsAll(0); }
        @IsTest static void manyDelete() { failsAll(1); }
        @IsTest static void partialDelete() {
            List<Database.SaveResult> saved = Database.insert(removes(1), false);
            System.assert(saved[1].isSuccess());
            System.assertEquals('DELETE_FAILED', String.valueOf(saved[0].getErrors()[0].getStatusCode()));
            wrapped(saved[0].getErrors()[0].getMessage());
        }
        @IsTest static void laterFlowReads() {
            Account a = new Account(Name='read');
            insert a;
            insert new List<Contact>{new Contact(LastName='Marks', AccountId=a.Id), new Contact(LastName='Reads', Title='read')};
            System.assertEquals('saw', [SELECT Description FROM Account WHERE Id=:a.Id].Description);
        }
    }`}
	index := flowRefsIndex(t, "67.0", classes, files)
	inBothTiers(t, func(t *testing.T) {
		for _, method := range []string{"singleDelete", "manyDelete", "partialDelete", "laterFlowReads"} {
			t.Run(method, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"SaveMany"}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v %s", s, firstRunProblem(run))
				}
			})
		}
	})
}
