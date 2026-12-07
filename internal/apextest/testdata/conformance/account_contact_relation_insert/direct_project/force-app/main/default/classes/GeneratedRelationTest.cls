@IsTest
private class GeneratedRelationTest {
    @IsTest
    static void observe() {
        System.assertEquals('UNKNOWN_EXCEPTION:none:', observe('Rewrite'));
        System.assertEquals('UNKNOWN_EXCEPTION:none:', observe('Reparent'));
        System.assertEquals('success:Initial:Initial:true', observe('Control'));
    }

    private static String observe(String name) {
        Savepoint sp = Database.setSavepoint();
        Account initial = new Account(Name = 'Initial');
        insert new List<Account>{initial, new Account(Name = 'Destination')};
        Contact parent = new Contact(LastName = name, AccountId = initial.Id);
        Database.SaveResult saved = Database.insert(parent, false);
        String status = saved.isSuccess() ? 'success' : String.valueOf(saved.getErrors()[0].getStatusCode());
        List<Contact> contacts = [SELECT Account.Name FROM Contact WHERE LastName = :name];
        List<String> pairs = new List<String>();
        for (AccountContactRelation row : [SELECT Account.Name, IsDirect FROM AccountContactRelation WHERE Contact.LastName = :name ORDER BY Account.Name]) {
            pairs.add(row.Account.Name + ':' + row.IsDirect);
        }
        String observation = status + ':' + (contacts.isEmpty() ? 'none' : contacts[0].Account.Name)
            + ':' + String.join(pairs, ',');
        Database.rollback(sp);
        return observation;
    }
}
