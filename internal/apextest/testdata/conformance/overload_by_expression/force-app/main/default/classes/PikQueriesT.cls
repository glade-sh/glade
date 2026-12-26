@IsTest
private class PikQueriesT {
    @IsTest
    static void all() {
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
        try { rows += '\nall, [SELECT COUNT() FROM Account]: ' + PikAll.f([SELECT COUNT() FROM Account]); } catch (Exception e) { rows += '\nall, [SELECT COUNT() FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT COUNT(Id) c FROM Account]: ' + PikAll.f([SELECT COUNT(Id) c FROM Account]); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0]: ' + PikAll.f([SELECT COUNT(Id) c FROM Account][0]); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + PikAll.f([SELECT COUNT(Id) c FROM Account][0].get('c')); } catch (Exception e) { rows += '\nall, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f([SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id FROM Account LIMIT 1][0]: ' + PikAll.f([SELECT Id FROM Account LIMIT 1][0]); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].get(0): ' + PikAll.f([SELECT Id FROM Account LIMIT 1].get(0)); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].Id: ' + PikAll.f([SELECT Id FROM Account LIMIT 1].Id); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + PikAll.f([SELECT Id, Name FROM Account LIMIT 1].Name); } catch (Exception e) { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + PikAll.f([SELECT Id, Name FROM Account LIMIT 1][0].Name); } catch (Exception e) { rows += '\nall, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [SELECT Id FROM Account LIMIT 1].size(): ' + PikAll.f([SELECT Id FROM Account LIMIT 1].size()); } catch (Exception e) { rows += '\nall, [SELECT Id FROM Account LIMIT 1].size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + PikAll.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]); } catch (Exception e) { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + PikAll.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]); } catch (Exception e) { rows += '\nall, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((Account) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (Account) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((SObject) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((List<SObject>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + PikAll.f((List<Account>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nall, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new Map<Id, Account>([SELECT Id FROM Account]): ' + PikAll.f(new Map<Id, Account>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nall, new Map<Id, Account>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new Map<Id, SObject>([SELECT Id FROM Account]): ' + PikAll.f(new Map<Id, SObject>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nall, new Map<Id, SObject>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
    @IsTest
    static void wide() {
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
        try { rows += '\nwide, [SELECT COUNT() FROM Account]: ' + PikWide.f([SELECT COUNT() FROM Account]); } catch (Exception e) { rows += '\nwide, [SELECT COUNT() FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT COUNT(Id) c FROM Account]: ' + PikWide.f([SELECT COUNT(Id) c FROM Account]); } catch (Exception e) { rows += '\nwide, [SELECT COUNT(Id) c FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT COUNT(Id) c FROM Account][0]: ' + PikWide.f([SELECT COUNT(Id) c FROM Account][0]); } catch (Exception e) { rows += '\nwide, [SELECT COUNT(Id) c FROM Account][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + PikWide.f([SELECT COUNT(Id) c FROM Account][0].get('c')); } catch (Exception e) { rows += '\nwide, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id FROM Account LIMIT 1]: ' + PikWide.f([SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nwide, [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id FROM Account LIMIT 1][0]: ' + PikWide.f([SELECT Id FROM Account LIMIT 1][0]); } catch (Exception e) { rows += '\nwide, [SELECT Id FROM Account LIMIT 1][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].get(0): ' + PikWide.f([SELECT Id FROM Account LIMIT 1].get(0)); } catch (Exception e) { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].Id: ' + PikWide.f([SELECT Id FROM Account LIMIT 1].Id); } catch (Exception e) { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + PikWide.f([SELECT Id, Name FROM Account LIMIT 1].Name); } catch (Exception e) { rows += '\nwide, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + PikWide.f([SELECT Id, Name FROM Account LIMIT 1][0].Name); } catch (Exception e) { rows += '\nwide, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].size(): ' + PikWide.f([SELECT Id FROM Account LIMIT 1].size()); } catch (Exception e) { rows += '\nwide, [SELECT Id FROM Account LIMIT 1].size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + PikWide.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]); } catch (Exception e) { rows += '\nwide, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + PikWide.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]); } catch (Exception e) { rows += '\nwide, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) [SELECT Id FROM Account LIMIT 1]: ' + PikWide.f((Account) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nwide, (Account) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + PikWide.f((SObject) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nwide, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + PikWide.f((List<SObject>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nwide, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + PikWide.f((List<Account>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nwide, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new Map<Id, Account>([SELECT Id FROM Account]): ' + PikWide.f(new Map<Id, Account>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nwide, new Map<Id, Account>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new Map<Id, SObject>([SELECT Id FROM Account]): ' + PikWide.f(new Map<Id, SObject>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nwide, new Map<Id, SObject>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
    @IsTest
    static void narrow() {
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
        try { rows += '\nnarrow, [SELECT COUNT() FROM Account]: ' + PikNarrow.f([SELECT COUNT() FROM Account]); } catch (Exception e) { rows += '\nnarrow, [SELECT COUNT() FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account]: ' + PikNarrow.f([SELECT COUNT(Id) c FROM Account]); } catch (Exception e) { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account][0]: ' + PikNarrow.f([SELECT COUNT(Id) c FROM Account][0]); } catch (Exception e) { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + PikNarrow.f([SELECT COUNT(Id) c FROM Account][0].get('c')); } catch (Exception e) { rows += '\nnarrow, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1]: ' + PikNarrow.f([SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1][0]: ' + PikNarrow.f([SELECT Id FROM Account LIMIT 1][0]); } catch (Exception e) { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].get(0): ' + PikNarrow.f([SELECT Id FROM Account LIMIT 1].get(0)); } catch (Exception e) { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].Id: ' + PikNarrow.f([SELECT Id FROM Account LIMIT 1].Id); } catch (Exception e) { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + PikNarrow.f([SELECT Id, Name FROM Account LIMIT 1].Name); } catch (Exception e) { rows += '\nnarrow, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + PikNarrow.f([SELECT Id, Name FROM Account LIMIT 1][0].Name); } catch (Exception e) { rows += '\nnarrow, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].size(): ' + PikNarrow.f([SELECT Id FROM Account LIMIT 1].size()); } catch (Exception e) { rows += '\nnarrow, [SELECT Id FROM Account LIMIT 1].size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + PikNarrow.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]); } catch (Exception e) { rows += '\nnarrow, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + PikNarrow.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]); } catch (Exception e) { rows += '\nnarrow, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) [SELECT Id FROM Account LIMIT 1]: ' + PikNarrow.f((Account) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nnarrow, (Account) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + PikNarrow.f((SObject) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nnarrow, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + PikNarrow.f((List<SObject>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nnarrow, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + PikNarrow.f((List<Account>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nnarrow, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new Map<Id, Account>([SELECT Id FROM Account]): ' + PikNarrow.f(new Map<Id, Account>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nnarrow, new Map<Id, Account>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new Map<Id, SObject>([SELECT Id FROM Account]): ' + PikNarrow.f(new Map<Id, SObject>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nnarrow, new Map<Id, SObject>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
    @IsTest
    static void other() {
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
        try { rows += '\nother, [SELECT COUNT() FROM Account]: ' + PikOther.f([SELECT COUNT() FROM Account]); } catch (Exception e) { rows += '\nother, [SELECT COUNT() FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT COUNT(Id) c FROM Account]: ' + PikOther.f([SELECT COUNT(Id) c FROM Account]); } catch (Exception e) { rows += '\nother, [SELECT COUNT(Id) c FROM Account]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT COUNT(Id) c FROM Account][0]: ' + PikOther.f([SELECT COUNT(Id) c FROM Account][0]); } catch (Exception e) { rows += '\nother, [SELECT COUNT(Id) c FROM Account][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + PikOther.f([SELECT COUNT(Id) c FROM Account][0].get('c')); } catch (Exception e) { rows += '\nother, [SELECT COUNT(Id) c FROM Account][0].get(c): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id FROM Account LIMIT 1]: ' + PikOther.f([SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nother, [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id FROM Account LIMIT 1][0]: ' + PikOther.f([SELECT Id FROM Account LIMIT 1][0]); } catch (Exception e) { rows += '\nother, [SELECT Id FROM Account LIMIT 1][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id FROM Account LIMIT 1].get(0): ' + PikOther.f([SELECT Id FROM Account LIMIT 1].get(0)); } catch (Exception e) { rows += '\nother, [SELECT Id FROM Account LIMIT 1].get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id FROM Account LIMIT 1].Id: ' + PikOther.f([SELECT Id FROM Account LIMIT 1].Id); } catch (Exception e) { rows += '\nother, [SELECT Id FROM Account LIMIT 1].Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + PikOther.f([SELECT Id, Name FROM Account LIMIT 1].Name); } catch (Exception e) { rows += '\nother, [SELECT Id, Name FROM Account LIMIT 1].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + PikOther.f([SELECT Id, Name FROM Account LIMIT 1][0].Name); } catch (Exception e) { rows += '\nother, [SELECT Id, Name FROM Account LIMIT 1][0].Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [SELECT Id FROM Account LIMIT 1].size(): ' + PikOther.f([SELECT Id FROM Account LIMIT 1].size()); } catch (Exception e) { rows += '\nother, [SELECT Id FROM Account LIMIT 1].size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + PikOther.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)]); } catch (Exception e) { rows += '\nother, [FIND abc IN ALL FIELDS RETURNING Account(Id)]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + PikOther.f([FIND 'abc' IN ALL FIELDS RETURNING Account(Id)][0]); } catch (Exception e) { rows += '\nother, [FIND abc IN ALL FIELDS RETURNING Account(Id)][0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) [SELECT Id FROM Account LIMIT 1]: ' + PikOther.f((Account) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nother, (Account) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + PikOther.f((SObject) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nother, (SObject) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + PikOther.f((List<SObject>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nother, (List<SObject>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + PikOther.f((List<Account>) [SELECT Id FROM Account LIMIT 1]); } catch (Exception e) { rows += '\nother, (List<Account>) [SELECT Id FROM Account LIMIT 1]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new Map<Id, Account>([SELECT Id FROM Account]): ' + PikOther.f(new Map<Id, Account>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nother, new Map<Id, Account>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new Map<Id, SObject>([SELECT Id FROM Account]): ' + PikOther.f(new Map<Id, SObject>([SELECT Id FROM Account])); } catch (Exception e) { rows += '\nother, new Map<Id, SObject>([SELECT Id FROM Account]): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
