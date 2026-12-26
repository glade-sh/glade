package apextest

import "testing"

const clearedListTest = `@IsTest
private class ClearedListTest {
    private static String told(String how, String name, Boolean clear) {
        List<Account> rows = new List<Account>{ new Account(Name = 'good'), new Account(Name = name) };
        ClearedList.saved = clear ? rows : null;
        String said = 'saved';
        try {
            if (how == 'statement') { insert rows; }
            if (how == 'as user') { insert as user rows; }
            if (how == 'upsert') { upsert rows; }
            if (how == 'database') { Database.insert(rows, true); }
            if (how == 'database options') {
                Database.DMLOptions options = new Database.DMLOptions();
                options.optAllOrNone = true;
                Database.insert(rows, options);
            }
        } catch (DmlException e) {
            said = e.getMessage();
            for (Integer i = 0; i < e.getNumDml(); i++) {
                said += '|' + e.getDmlIndex(i) + (e.getDmlFields(i)[0] == Account.Name ? ' names the field' : ' ' + e.getDmlFields(i));
            }
        }
        System.assertEquals(clear ? 0 : 2, rows.size(), how);
        return said;
    }
    private static void same(String name, List<String> ways) {
        for (String how : ways) {
            String want = told(how, name, false);
            System.assert(want.contains('names the field'), how + ': ' + want);
            System.assertEquals(want, told(how, name, true), how);
        }
    }
    @IsTest static void refusedByATrigger() { same('refused', new List<String>{ 'statement', 'as user', 'upsert', 'database', 'database options' }); }
    @IsTest static void refusedByAFlow() { same('FLOW_REJECT', new List<String>{ 'statement', 'as user' }); }

    // A merge takes its duplicates the same way.
    private static String merged(Boolean clear) {
        List<Account> rows = new List<Account>{ new Account(Name = 'keep'), new Account(Name = 'good'), new Account(Name = 'kept') };
        insert rows;
        Account keep = rows.remove(0);
        ClearedList.saved = clear ? rows : null;
        String said = 'merged';
        try { merge keep rows; }
        catch (DmlException e) { said = e.getMessage().substringBefore(' with id') + e.getMessage().substringAfter(';') + '|' + e.getNumDml() + '|' + e.getDmlFields(0); }
        System.assertEquals(clear ? 0 : 2, rows.size());
        return said;
    }
    @IsTest static void refusedMerge() {
        String want = merged(false);
        System.assertNotEquals('merged', want);
        System.assertEquals(want, merged(true));
    }

    // A partial upsert looks for the stored record of each refused row.
    @IsTest static void partialUpsert() {
        for (Boolean clear : new List<Boolean>{ false, true }) {
            Account stored = new Account(Name = 'stored');
            insert stored;
            List<Account> rows = new List<Account>{ new Account(Name = 'good'), new Account(Id = stored.Id, Name = 'refused') };
            ClearedList.saved = clear ? rows : null;
            List<Database.UpsertResult> results = Database.upsert(rows, false);
            System.assertEquals(2, results.size());
            System.assert(results[0].isSuccess());
            System.assert(!results[1].isSuccess());
            System.assertEquals(stored.Id, results[1].getId());
            System.assertEquals(clear ? 0 : 2, rows.size());
        }
    }
}`

const clearedListFlow = `<Flow xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>67.0</apiVersion><environments>Default</environments><processType>AutoLaunchedFlow</processType><status>Active</status><label>Late Reject</label><customErrors><name>Reject</name><label>Reject</label><locationX>0</locationX><locationY>0</locationY><customErrorMessages><errorMessage>flow rejected row</errorMessage><fieldSelection>Name</fieldSelection><isFieldError>true</isFieldError></customErrorMessages></customErrors><start><locationX>0</locationX><locationY>0</locationY><connector><targetReference>Reject</targetReference></connector><filters><field>Name</field><operator>EqualTo</operator><value><stringValue>FLOW_REJECT</stringValue></value></filters><object>Account</object><recordTriggerType>Create</recordTriggerType><triggerType>RecordAfterSave</triggerType></start></Flow>`

// A trigger can empty the very list that is being saved. The save goes on with
// the rows it was given, and so do its results and its exception: they say the
// same as when the trigger leaves the list alone.
func TestAFailedSaveTellsOfTheRowsItWasGiven(t *testing.T) {
	const api = "67.0"
	const trigger = "force-app/main/default/triggers/ClearedListTrigger.trigger"
	index := flowRefsIndex(t, api, map[string]string{
		"ClearedList":     `public class ClearedList { public static List<Account> saved; }`,
		"ClearedListTest": clearedListTest,
	}, map[string]string{
		trigger: `trigger ClearedListTrigger on Account (before insert, before update, before delete) {
    if (ClearedList.saved != null) { ClearedList.saved.clear(); }
    if (Trigger.isDelete) { for (Account a : Trigger.old) { if (a.Name == 'kept') { a.Name.addError('no'); } } return; }
    for (Account a : Trigger.new) { if (a.Name == 'refused') { a.Name.addError('no'); } }
}`,
		trigger + "-meta.xml": "<ApexTrigger><apiVersion>" + api + "</apiVersion></ApexTrigger>",
		"force-app/main/default/flows/Late_Reject.flow-meta.xml": clearedListFlow,
	})
	ran := 0
	for _, suite := range Run(index, Options{SelectedClasses: []string{"ClearedListTest"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			ran++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
			}
		}
	}
	if ran != 4 {
		t.Errorf("%d methods ran, want 4", ran)
	}
}
