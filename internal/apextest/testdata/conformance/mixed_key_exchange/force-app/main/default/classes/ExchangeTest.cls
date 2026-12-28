@IsTest private class ExchangeTest {
    static List<String> observations = new List<String>();
    static void save(String label, String op, List<SObject> rows, Boolean atomic) {
        RunLog.calls = '';
        List<String> status = new List<String>();
        try {
            if (op == 'upsert') {
                for (Database.UpsertResult r : Database.upsert(rows, atomic)) {
                    status.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()));
                }
            } else {
                List<Database.SaveResult> results;
                if (op == 'insert') results = Database.insert(rows, atomic);
                else results = Database.update(rows, atomic);
                for (Database.SaveResult r : results) {
                    status.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()));
                }
            }
        } catch (DmlException e) {
            for (Integer i = 0; i < e.getNumDml(); i++) {
                status.add(e.getDmlIndex(i) + '/' + e.getDmlStatusCode(i));
            }
        }
        observations.add(label + '=' + String.join(status, ',') + '/' + RunLog.calls);
    }
    static void done() { System.assert(false, String.join(observations, ' ')); }
    static void exercise(String op) {
        RunItem__c x = new RunItem__c(Name = 'one', Code__c = 'A');
        RunItem__c y = new RunItem__c(Name = 'two', Code__c = 'B');
        insert new List<RunItem__c>{x, y};
        Account a = new Account(Name = 'middle'); insert a;
        Contact c = new Contact(LastName = 'middle'); insert c;
        System.Savepoint sp = Database.setSavepoint();
        x.Code__c = 'B'; y.Code__c = 'A';
        save('pair', op, new List<SObject>{x, y}, true); Database.rollback(sp);
        save('joined', op, new List<SObject>{x, y, a}, true); Database.rollback(sp);
        save('split', op, new List<SObject>{x, a, y}, true); Database.rollback(sp);
        save('quiet', op, new List<SObject>{x, c, y}, true); Database.rollback(sp);
        save('partial', op, new List<SObject>{x, a, y}, false); Database.rollback(sp);
        y.Code__c = 'C';
        save('forward', op, new List<SObject>{x, a, y}, true); Database.rollback(sp);
        save('released', op, new List<SObject>{y, a, x}, true); Database.rollback(sp);
        x.Code__c = 'C';
        save('same', op, new List<SObject>{x, y, a}, true);
        done();
    }
    @IsTest static void change() { exercise('update'); }
    @IsTest static void mergeKeys() { exercise('upsert'); }
    @IsTest static void quietPolicy() {
        Schema.SObjectType kind = Schema.getGlobalDescribe().get('ApptBundlePolicy');
        if (kind == null) { observations.add('absent'); done(); }
        SObject x = kind.newSObject(null, true), y = kind.newSObject(null, true);
        x.put('Name', 'one'); x.put('Priority', 1);
        y.put('Name', 'two'); y.put('Priority', 2);
        insert new List<SObject>{x, y};
        Contact c = new Contact(LastName = 'middle'); insert c;
        x.put('Priority', 2); y.put('Priority', 1);
        System.Savepoint sp = Database.setSavepoint();
        save('mixed', 'update', new List<SObject>{x, c, y}, false); Database.rollback(sp);
        save('atomic', 'update', new List<SObject>{x, c, y}, true); Database.rollback(sp);
        save('upsert', 'upsert', new List<SObject>{x, c, y}, false);
        done();
    }
}
