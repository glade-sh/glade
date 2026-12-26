@IsTest
private class PikQueryTextOtherT {
    @IsTest
    static void queryText() {
        Account acc = new Account(Name = 'p', NumberOfEmployees = 5, AnnualRevenue = 2);
        insert acc;
        acc = [SELECT Id, Name, NumberOfEmployees, AnnualRevenue, CreatedDate, ParentId, Parent.Name, (SELECT Id FROM Contacts) FROM Account WHERE Id = :acc.Id];
        SObject sob = acc;
        Object obj = acc;
        Id k = acc.Id;
        List<Account> accs = new List<Account>{ acc };
        List<SObject> sobs = new List<SObject>{ acc };
        List<Object> objs = new List<Object>{ acc };
        Map<Id, Account> accById = new Map<Id, Account>(accs);
        Map<Id, SObject> sobById = new Map<Id, SObject>(accs);
        Map<String, Object> objByName = new Map<String, Object>{ 'a' => acc };
        Map<String, Account> accByName = new Map<String, Account>{ 'a' => acc };
        String text = JSON.serialize(new Account(Name = 'p'));
        Boolean yes = true;
        Account none1;
        String none2;
        List<Account> none3;
        String rows = 'ROWS';
        try { rows += '\nother, Database.query(SELECT Id FROM Account): ' + PikOther.f(Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nother, Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Database.query(SELECT COUNT(Id) c FROM Account): ' + PikOther.f(Database.query('SELECT COUNT(Id) c FROM Account')); } catch (Exception e) { rows += '\nother, Database.query(SELECT COUNT(Id) c FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
