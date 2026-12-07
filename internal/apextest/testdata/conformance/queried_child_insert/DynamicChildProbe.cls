public class DynamicChildProbe {
    public static List<String> observed = new List<String>();
    private static void row(String op, String value) {
        observed.add(op + '|' + value);
        System.debug(LoggingLevel.ERROR, 'CHILDROW|' + op + '|' + value);
    }
    private static void children(String op, Account record, Id oldParent, Id oldChild) {
        try {
            List<SObject> rows = record.getSObjects('Contacts');
            if (rows == null) {
                row(op, 'null');
            } else {
                row(op, 'count=' + rows.size());
                if (!rows.isEmpty()) {
                    Contact child = (Contact) rows[0];
                    row(op + '.child', child == null ? 'null' : 'lastName=' + child.LastName
                        + ',originalParent=' + (child.AccountId == oldParent)
                        + ',originalId=' + (child.Id == oldChild) + ',nullId=' + (child.Id == null));
                }
            }
        } catch (Exception e) {
            row(op, e.getTypeName() + ' ' + e.getMessage());
        }
    }
    public static void observe(Boolean writeChildren) {
        String stage = 'seed.parent';
        try {
            Account parent = new Account(Name='Example Parent');
            insert parent;
            row(stage, String.valueOf(parent.Id != null));
            stage = 'seed.child';
            Contact original = new Contact(LastName='Example Child', AccountId=parent.Id);
            insert original;
            row(stage, String.valueOf(original.Id != null));
            stage = 'direct.query';
            Account loaded = [SELECT Id, Name, (SELECT Id, LastName, AccountId FROM Contacts) FROM Account WHERE Id=:parent.Id];
            row(stage, String.valueOf(loaded != null));
            stage = 'direct.clone';
            Account cloned = loaded.clone(false,true,false,false);
            row(stage, cloned == null ? 'null' : 'nullId=' + (cloned.Id == null));
            children('direct.loaded', loaded, parent.Id, original.Id);
            children('direct.cloned', cloned, parent.Id, original.Id);
            stage = 'describe.relationships';
            List<Schema.ChildRelationship> relationships = Account.SObjectType.getDescribe().getChildRelationships();
            row(stage, relationships == null ? 'null' : 'present');
            Schema.SObjectField field;
            Integer matches = 0;
            for (Schema.ChildRelationship rel : relationships) {
                stage = 'describe.relationshipName';
                if (rel.getRelationshipName() == 'Contacts') {
                    matches++;
                    stage = 'describe.field';
                    field = rel.getField();
                    row(stage, field == null ? 'null' : field.getDescribe().getName());
                }
            }
            row('describe.matches', String.valueOf(matches));
            stage = 'omitted.query';
            Account omitted = [SELECT Id, Name FROM Account WHERE Id=:parent.Id];
            row(stage, String.valueOf(omitted != null));
            stage = 'omitted.clone';
            Account omittedClone = omitted.clone(false,true,false,false);
            row(stage, String.valueOf(omittedClone != null));
            children('omitted.loaded', omitted, parent.Id, original.Id);
            children('omitted.cloned', omittedClone, parent.Id, original.Id);
            stage = 'empty.query';
            Account emptyParent = new Account(Name='Example Empty');
            insert emptyParent;
            Account empty = [SELECT Id, Name, (SELECT Id, LastName, AccountId FROM Contacts) FROM Account WHERE Id=:emptyParent.Id];
            children('empty.loaded', empty, empty.Id, original.Id);
            children('empty.cloned', empty.clone(false,true,false,false), empty.Id, original.Id);
            if (writeChildren) {
                stage = 'savepoint';
                Savepoint sp = Database.setSavepoint();
                row(stage, String.valueOf(sp != null));
                try {
                    stage = 'insert.parent';
                    insert cloned;
                    row(stage, String.valueOf(cloned.Id != null && cloned.Id != parent.Id));
                    stage = 'copied.child';
                    SObject child = cloned.getSObjects('Contacts')[0];
                    row(stage, String.valueOf(child != null));
                    stage = 'clear.childId';
                    child.put('Id', null);
                    row(stage, String.valueOf(child.Id == null));
                    stage = 'reparent';
                    child.put(field, cloned.Id);
                    row(stage, String.valueOf(child.get(field) == cloned.Id));
                    stage = 'insert.child';
                    insert child;
                    row(stage, String.valueOf(child.Id != null && child.Id != original.Id));
                    stage = 'verify.child';
                    List<Contact> stored = [SELECT Id FROM Contact WHERE AccountId=:cloned.Id];
                    row(stage, 'count=' + stored.size());
                } catch (Exception e) {
                    row(stage, e.getTypeName() + ' ' + e.getMessage());
                }
                stage = 'rollback';
                Database.rollback(sp);
                row(stage, 'ok');
            }
        } catch (Exception e) {
            row(stage, e.getTypeName() + ' ' + e.getMessage());
        }
    }
    public static void modes() {
        Account p = new Account(Name='Example Matrix');
        insert p;
        insert new Contact(LastName='Example Matrix Child', AccountId=p.Id);
        insert new Opportunity(Name='Example Deal',StageName='Prospecting',CloseDate=Date.today(),AccountId=p.Id);
        for (String shape : new List<String>{'populated','empty','omitted','shallow','clearId','second','multiple','reverse'}) {
            Account src;
            if (shape == 'omitted') {
                src = [SELECT Id, Name FROM Account WHERE Id=:p.Id];
            } else if (shape == 'empty') {
                src = [SELECT Id, Name, (SELECT Id FROM Contacts WHERE LastName='Absent') FROM Account WHERE Id=:p.Id];
            } else if (shape == 'second') {
                src = [SELECT Id, Name, (SELECT Id FROM Opportunities) FROM Account WHERE Id=:p.Id];
            } else if (shape == 'reverse') {
                src = [SELECT Id, Name, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id=:p.Id];
            } else if (shape == 'multiple') {
                src = [SELECT Id, Name, (SELECT Id FROM Opportunities), (SELECT Id FROM Contacts) FROM Account WHERE Id=:p.Id];
            } else {
                src = [SELECT Id, Name, (SELECT Id FROM Contacts) FROM Account WHERE Id=:p.Id];
            }
            for (String mode : new List<String>{'user','system','default'}) {
                Account record;
                if (shape == 'clearId') {
                    record = src;
                    record.Id = null;
                } else {
                    record = src.clone(false, shape != 'shallow', false, false);
                }
                Database.SaveResult sr;
                if (mode == 'user') {
                    sr = Database.insert(record, false, AccessLevel.USER_MODE);
                } else if (mode == 'system') {
                    sr = Database.insert(record, false, AccessLevel.SYSTEM_MODE);
                } else {
                    sr = Database.insert(record, false);
                }
                String value = 'ok';
                if (!sr.isSuccess()) {
                    Database.Error err = sr.getErrors()[0];
                    value = String.valueOf(err.getStatusCode()) + ' ' + err.getMessage() + ' fields=' + String.join(err.getFields(), ',');
                }
                row(shape + '.' + mode, value);
            }
        }
        Account populated = [SELECT Id, Name, (SELECT Id FROM Contacts) FROM Account WHERE Id=:p.Id];
        Account rejected = populated.clone(false,true,false,false);
        Account accepted = new Account(Name='Example Sibling');
        List<Database.SaveResult> partial = Database.insert(new List<Account>{accepted,rejected},false,AccessLevel.USER_MODE);
        row('bulk.results', partial[0].isSuccess() + ',' + partial[1].isSuccess());
        row('bulk.ids', (accepted.Id != null) + ',' + (rejected.Id == null));
    }
}
