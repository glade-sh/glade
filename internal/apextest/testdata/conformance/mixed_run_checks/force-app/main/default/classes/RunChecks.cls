@IsTest private class RunChecks {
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
    @IsTest static void validation() {
        Contact c = new Contact(LastName = 'good'); insert c;
        Account a = new Account(Name = 'first'); insert a;
        a.Name = 'second';
        c.LastName = 'refuse';
        save('update', 'update', new List<SObject>{c, a}, true);
        observations.add([SELECT Name FROM Account WHERE Id = :a.Id].Name);
        save('upsert', 'upsert', new List<SObject>{c, a}, true);
        save('insert', 'insert', new List<SObject>{new Contact(LastName = 'refuse'), new Account(Name = 'later')}, true);
        Contact d = new Contact(LastName = 'other'); insert d;
        d.LastName = 'refuse';
        save('both', 'update', new List<SObject>{c, a, d}, true);
        save('partial', 'update', new List<SObject>{c, a}, false);
        c.LastName = 'ok';
        save('valid', 'update', new List<SObject>{c, a}, true);
        done();
    }
    @IsTest static void keys() {
        RunItem__c x = new RunItem__c(Name = 'A'), y = new RunItem__c(Name = 'B');
        insert new List<RunItem__c>{x, y};
        Account a = new Account(Name = 'mid'); insert a;
        x.Name = 'C'; y.Name = 'C';
        save('joined', 'update', new List<SObject>{x, y}, true);
        save('mixed', 'update', new List<SObject>{x, y, a}, true);
        save('upsert', 'upsert', new List<SObject>{x, y, a}, true);
        save('split', 'update', new List<SObject>{x, a, y}, true);
        observations.add('stored=' + [SELECT COUNT() FROM RunItem__c WHERE Name = 'C']);
        x.Name = 'D';
        save('distinct', 'update', new List<SObject>{x, y, a}, true);
        done();
    }
    @IsTest static void policies() {
        Schema.SObjectType kind = Schema.getGlobalDescribe().get('ApptBundlePolicy');
        if (kind == null) { observations.add('absent'); done(); }
        SObject x = kind.newSObject(null, true), y = kind.newSObject(null, true);
        x.put('Name', 'one'); x.put('Priority', 1);
        y.put('Name', 'two'); y.put('Priority', 2);
        insert new List<SObject>{x, y};
        Account a = new Account(Name = 'mid'); insert a;
        x.put('Priority', 2); y.put('Priority', 1);
        System.Savepoint sp = Database.setSavepoint();
        save('joined', 'update', new List<SObject>{x, y}, false); Database.rollback(sp);
        save('mixed', 'update', new List<SObject>{x, a, y}, false); Database.rollback(sp);
        save('atomic', 'update', new List<SObject>{x, a, y}, true); Database.rollback(sp);
        save('upsert', 'upsert', new List<SObject>{x, a, y}, false); Database.rollback(sp);
        y.put('Priority', 2);
        save('occupied', 'update', new List<SObject>{x, a, y}, false);
        done();
    }
    @IsTest static void configs() {
        Schema.SObjectType kind = Schema.getGlobalDescribe().get('ApptBundleConfig');
        if (kind == null) { observations.add('absent'); done(); }
        SObject x = kind.newSObject(null, true), y = kind.newSObject(null, true);
        x.put('Name', 'one'); y.put('Name', 'two');
        save('mixed', 'insert', new List<SObject>{x, new Account(Name = 'mid'), y}, false);
        done();
    }
}
