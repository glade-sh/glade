package apextest

import (
	"strings"
	"testing"
)

func criteriaWriteFiles(field string) map[string]string {
	const base = "force-app/main/default/"
	files := map[string]string{
		base + "objects/Account/Account.object-meta.xml": `<CustomObject><sharingModel>Private</sharingModel></CustomObject>`,
		base + "triggers/Observe.trigger": `trigger Observe on Account (before update, before delete) {
            for (Account a : Trigger.isDelete ? Trigger.old : Trigger.new) {
                Observed.ids.add(a.Id);
                if (Observed.reject) a.addError('rejected');
            }
        }`,
		base + "triggers/Observe.trigger-meta.xml": `<ApexTrigger><apiVersion>62.0</apiVersion><status>Active</status></ApexTrigger>`,
	}
	for _, op := range []string{"Update", "Delete"} {
		set := ""
		if op == "Update" {
			set = `<inputAssignments><field>Description</field><value><stringValue>changed</stringValue></value></inputAssignments>`
		}
		files[base+"flows/By"+field+op+".flow-meta.xml"] = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>68.0</apiVersion><label>Write rows</label><processType>AutoLaunchedFlow</processType><runInMode>UserMode</runInMode>
        <record` + op + `s><name>WriteRows</name><label>Write rows</label><filterLogic>and</filterLogic>
        <filters><field>` + field + `</field><operator>EqualTo</operator><value><elementReference>needle</elementReference></value></filters>` + set + `
        <object>Account</object></record` + op + `s>
        <start><connector><targetReference>WriteRows</targetReference></connector></start><status>Active</status>
        <variables><name>needle</name><dataType>String</dataType><isInput>true</isInput></variables></Flow>`
	}
	return files
}

const observedWrites = `public class Observed {
    public static List<Id> ids = new List<Id>();
    public static Boolean reject = false;
}`

func TestFlowIdCriteriaRunTriggers(t *testing.T) {
	for _, op := range []string{"Update", "Delete"} {
		t.Run(op, func(t *testing.T) {
			checkApexStatements(t, "62.0", map[string]string{"Observed": observedWrites}, criteriaWriteFiles("Id"), `
                Account a = new Account(Name='hit');
                insert a;
                Map<String,Object> input = new Map<String,Object>{'needle'=>String.valueOf(a.Id)};
                Integer stmts = Limits.getDmlStatements();
                Integer rows = Limits.getDmlRows();
                Flow.Interview.createInterview('ById`+op+`',input).start();
                System.assertEquals(new List<Id>{a.Id}, Observed.ids);
                System.assertEquals(stmts+1, Limits.getDmlStatements());
                System.assertEquals(rows+1, Limits.getDmlRows());
            `)
		})
	}
}

func TestFlowUserModeCriteriaOnlyWriteVisibleRecords(t *testing.T) {
	for _, op := range []string{"Update", "Delete"} {
		t.Run(op, func(t *testing.T) {
			body := `@IsTest private class VisibilityTest {
                @IsTest static void checkVisible() {
                    Account hidden = new Account(Name='hit');
                    insert hidden;
                    User u = new User(ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1].Id,LastName='Reader');
                    Account own = new Account(Name='hit');
                    System.runAs(u) {
                        insert own;
                        System.assertEquals(1, [SELECT count() FROM Account WHERE Name='hit' WITH USER_MODE]);
                        Integer rows = Limits.getDmlRows();
                        Flow.Interview.createInterview('ByNameOP', new Map<String,Object>{'needle'=>'hit'}).start();
                        System.assertEquals(new List<Id>{own.Id}, Observed.ids);
                        System.assertEquals(rows+1, Limits.getDmlRows());
                    }
                    System.assertEquals(null,[SELECT Description FROM Account WHERE Id=:hidden.Id].Description);
                    CHECK
                }
            }`
			check := "System.assertEquals(0,[SELECT count() FROM Account WHERE Id=:own.Id]);"
			if op == "Update" {
				check = "System.assertEquals('changed',[SELECT Description FROM Account WHERE Id=:own.Id].Description);"
			}
			classes := map[string]string{"Observed": observedWrites, "VisibilityTest": strings.NewReplacer("OP", op, "CHECK", check).Replace(body)}
			index := flowRefsIndex(t, "62.0", classes, criteriaWriteFiles("Name"))
			inBothTiers(t, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{"VisibilityTest"}, NoDiskCache: true, Parallelism: 1})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					t.Fatalf("%+v %s", s, firstRunProblem(run))
				}
			})
		})
	}
}

func TestFlowIdCriteriaRespectTriggerRejection(t *testing.T) {
	for _, op := range []string{"Update", "Delete"} {
		t.Run(op, func(t *testing.T) {
			files := criteriaWriteFiles("Id")
			path := "force-app/main/default/flows/ById" + op + ".flow-meta.xml"
			files[path] = strings.NewReplacer(
				"<filterLogic>", "<faultConnector><targetReference>Refused</targetReference></faultConnector><filterLogic>",
				"</Flow>", `<assignments><name>Refused</name><label>Refused</label>
				<assignmentItems><assignToReference>failed</assignToReference><operator>Assign</operator>
				<value><booleanValue>true</booleanValue></value></assignmentItems></assignments>
				<variables><name>failed</name><dataType>Boolean</dataType><isOutput>true</isOutput></variables></Flow>`,
			).Replace(files[path])
			checkApexStatements(t, "62.0", map[string]string{"Observed": observedWrites}, files, `
                Account a = new Account(Name='hit');
                insert a;
                Observed.reject = true;
                Flow.Interview i = Flow.Interview.createInterview('ById`+op+`', new Map<String,Object>{'needle'=>String.valueOf(a.Id)});
                i.start();
                Boolean failed = (Boolean)i.getVariableValue('failed');
                System.assert(failed, 'trigger must reject the write');
                System.assertEquals(null,[SELECT Description FROM Account WHERE Id=:a.Id].Description);
            `)
		})
	}
}

func TestFlowCriteriaNestedSave(t *testing.T) {
	const base = "force-app/main/default/flows/"
	files := criteriaWriteFiles("Id")
	files[base+"WriteParent.flow-meta.xml"] = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>62.0</apiVersion><label>Write parent</label><processType>AutoLaunchedFlow</processType>
        <recordUpdates><name>WriteRows</name><label>Write rows</label><filterLogic>and</filterLogic>
        <filters><field>Id</field><operator>EqualTo</operator><value><elementReference>$Record.ParentId</elementReference></value></filters>
        <inputAssignments><field>Description</field><value><stringValue>changed</stringValue></value></inputAssignments>
        <object>Account</object></recordUpdates>
        <start><connector><targetReference>WriteRows</targetReference></connector>
        <object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start>
        <status>Active</status></Flow>`
	t.Run("refusal belongs to the source", func(t *testing.T) {
		checkApexStatements(t, "62.0", map[string]string{"Observed": observedWrites}, files, `
            Account parent = new Account(Name='target');
            insert parent;
            Observed.reject = true;
            Database.SaveResult[] saved = Database.insert(new List<Account>{
                new Account(Name='other'), new Account(Name='source',ParentId=parent.Id)
            }, false);
            System.assert(saved[0].isSuccess());
            System.assert(!saved[1].isSuccess());
            System.assertEquals(null, saved[1].getId());
            System.assert(saved[1].getErrors()[0].getMessage().contains('rejected'));
            System.assertEquals(null, [SELECT Description FROM Account WHERE Id=:parent.Id].Description);
            System.assertEquals(1, [SELECT count() FROM Account WHERE Name='other']);
            System.assertEquals(0, [SELECT count() FROM Account WHERE Name='source']);
        `)
	})
	t.Run("bulk nested update keeps the before-save behavior", func(t *testing.T) {
		files[base+"WriteParent.flow-meta.xml"] = strings.NewReplacer(
			"<field>Id</field>", "<field>Name</field>",
			"$Record.ParentId", "$Record.Description",
		).Replace(files[base+"WriteParent.flow-meta.xml"])
		files[base+"BeforeWrite.flow-meta.xml"] = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata">
        <apiVersion>62.0</apiVersion><label>Fill phone</label><processType>AutoLaunchedFlow</processType>
        <assignments><name>Fill</name><label>Fill</label><assignmentItems><assignToReference>$Record.Phone</assignToReference>
        <operator>Assign</operator><value><stringValue>filled</stringValue></value></assignmentItems></assignments>
        <start><connector><targetReference>Fill</targetReference></connector>
        <object>Account</object><recordTriggerType>Update</recordTriggerType><triggerType>RecordBeforeSave</triggerType></start>
        <status>Active</status></Flow>`
		// Keep the existing nested bulk behavior pinned by TestNestedFlowWorkflowEmailRollback.
		checkApexStatements(t, "62.0", map[string]string{"Observed": observedWrites}, files, `
            insert new List<Account>{new Account(Name='target'),new Account(Name='target')};
            Integer statements = Limits.getDmlStatements();
            insert new Account(Name='source',Description='target');
            System.assertEquals(statements+2, Limits.getDmlStatements());
            System.assertEquals(2, Observed.ids.size());
            List<Account> targets = [SELECT Description, Phone FROM Account WHERE Name='target'];
            System.assertEquals(2, targets.size());
            for (Account row : targets) {
                System.assertEquals('changed', row.Description);
                System.assertEquals(null, row.Phone);
            }
            Id first = Observed.ids[0];
            update new Account(Id=first, Description='direct');
            System.assertEquals('filled', [SELECT Phone FROM Account WHERE Id=:first].Phone);
        `)
	})
}
