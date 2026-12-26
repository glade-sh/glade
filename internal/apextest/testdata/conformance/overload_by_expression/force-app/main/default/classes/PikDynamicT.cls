@IsTest
private class PikDynamicT {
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
        try { rows += '\nall, Database.query(SELECT Id FROM Account)[0]: ' + PikAll.f(Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nall, Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Database.query(SELECT Id FROM Account).get(0): ' + PikAll.f(Database.query('SELECT Id FROM Account').get(0)); } catch (Exception e) { rows += '\nall, Database.query(SELECT Id FROM Account).get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (List<Account>) Database.query(SELECT Id FROM Account): ' + PikAll.f((List<Account>) Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nall, (List<Account>) Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) Database.query(SELECT Id FROM Account)[0]: ' + PikAll.f((Account) Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nall, (Account) Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + PikAll.f((Account) Database.query('SELECT Id FROM Account LIMIT 1')); } catch (Exception e) { rows += '\nall, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Database.countQuery(SELECT COUNT() FROM Account): ' + PikAll.f(Database.countQuery('SELECT COUNT() FROM Account')); } catch (Exception e) { rows += '\nall, Database.countQuery(SELECT COUNT() FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, JSON.deserialize(text, Account.class): ' + PikAll.f(JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nall, JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) JSON.deserialize(text, Account.class): ' + PikAll.f((Account) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nall, (Account) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (SObject) JSON.deserialize(text, Account.class): ' + PikAll.f((SObject) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nall, (SObject) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + PikAll.f((List<Account>) JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nall, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, JSON.deserialize([ + text + ], List<Account>.class): ' + PikAll.f(JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nall, JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, JSON.deserializeUntyped(text): ' + PikAll.f(JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nall, JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Map<String, Object>) JSON.deserializeUntyped(text): ' + PikAll.f((Map<String, Object>) JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nall, (Map<String, Object>) JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, JSON.serialize(acc): ' + PikAll.f(JSON.serialize(acc)); } catch (Exception e) { rows += '\nall, JSON.serialize(acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Type.forName(Account).newInstance(): ' + PikAll.f(Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nall, Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) Type.forName(Account).newInstance(): ' + PikAll.f((Account) Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nall, (Account) Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, Database.query(SELECT Id FROM Account): ' + PikWide.f(Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nwide, Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Database.query(SELECT Id FROM Account)[0]: ' + PikWide.f(Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nwide, Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Database.query(SELECT Id FROM Account).get(0): ' + PikWide.f(Database.query('SELECT Id FROM Account').get(0)); } catch (Exception e) { rows += '\nwide, Database.query(SELECT Id FROM Account).get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (List<Account>) Database.query(SELECT Id FROM Account): ' + PikWide.f((List<Account>) Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nwide, (List<Account>) Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) Database.query(SELECT Id FROM Account)[0]: ' + PikWide.f((Account) Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nwide, (Account) Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + PikWide.f((Account) Database.query('SELECT Id FROM Account LIMIT 1')); } catch (Exception e) { rows += '\nwide, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Database.countQuery(SELECT COUNT() FROM Account): ' + PikWide.f(Database.countQuery('SELECT COUNT() FROM Account')); } catch (Exception e) { rows += '\nwide, Database.countQuery(SELECT COUNT() FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Database.query(SELECT COUNT(Id) c FROM Account): ' + PikWide.f(Database.query('SELECT COUNT(Id) c FROM Account')); } catch (Exception e) { rows += '\nwide, Database.query(SELECT COUNT(Id) c FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, JSON.deserialize(text, Account.class): ' + PikWide.f(JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nwide, JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) JSON.deserialize(text, Account.class): ' + PikWide.f((Account) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nwide, (Account) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (SObject) JSON.deserialize(text, Account.class): ' + PikWide.f((SObject) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nwide, (SObject) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + PikWide.f((List<Account>) JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nwide, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, JSON.deserialize([ + text + ], List<Account>.class): ' + PikWide.f(JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nwide, JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, JSON.deserializeUntyped(text): ' + PikWide.f(JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nwide, JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Map<String, Object>) JSON.deserializeUntyped(text): ' + PikWide.f((Map<String, Object>) JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nwide, (Map<String, Object>) JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, JSON.serialize(acc): ' + PikWide.f(JSON.serialize(acc)); } catch (Exception e) { rows += '\nwide, JSON.serialize(acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Type.forName(Account).newInstance(): ' + PikWide.f(Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nwide, Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) Type.forName(Account).newInstance(): ' + PikWide.f((Account) Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nwide, (Account) Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, Database.query(SELECT Id FROM Account): ' + PikNarrow.f(Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nnarrow, Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Database.query(SELECT Id FROM Account)[0]: ' + PikNarrow.f(Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nnarrow, Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Database.query(SELECT Id FROM Account).get(0): ' + PikNarrow.f(Database.query('SELECT Id FROM Account').get(0)); } catch (Exception e) { rows += '\nnarrow, Database.query(SELECT Id FROM Account).get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (List<Account>) Database.query(SELECT Id FROM Account): ' + PikNarrow.f((List<Account>) Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nnarrow, (List<Account>) Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) Database.query(SELECT Id FROM Account)[0]: ' + PikNarrow.f((Account) Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nnarrow, (Account) Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + PikNarrow.f((Account) Database.query('SELECT Id FROM Account LIMIT 1')); } catch (Exception e) { rows += '\nnarrow, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Database.countQuery(SELECT COUNT() FROM Account): ' + PikNarrow.f(Database.countQuery('SELECT COUNT() FROM Account')); } catch (Exception e) { rows += '\nnarrow, Database.countQuery(SELECT COUNT() FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Database.query(SELECT COUNT(Id) c FROM Account): ' + PikNarrow.f(Database.query('SELECT COUNT(Id) c FROM Account')); } catch (Exception e) { rows += '\nnarrow, Database.query(SELECT COUNT(Id) c FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, JSON.deserialize(text, Account.class): ' + PikNarrow.f(JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nnarrow, JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) JSON.deserialize(text, Account.class): ' + PikNarrow.f((Account) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nnarrow, (Account) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (SObject) JSON.deserialize(text, Account.class): ' + PikNarrow.f((SObject) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nnarrow, (SObject) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + PikNarrow.f((List<Account>) JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nnarrow, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, JSON.deserialize([ + text + ], List<Account>.class): ' + PikNarrow.f(JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nnarrow, JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, JSON.deserializeUntyped(text): ' + PikNarrow.f(JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nnarrow, JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Map<String, Object>) JSON.deserializeUntyped(text): ' + PikNarrow.f((Map<String, Object>) JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nnarrow, (Map<String, Object>) JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, JSON.serialize(acc): ' + PikNarrow.f(JSON.serialize(acc)); } catch (Exception e) { rows += '\nnarrow, JSON.serialize(acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Type.forName(Account).newInstance(): ' + PikNarrow.f(Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nnarrow, Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) Type.forName(Account).newInstance(): ' + PikNarrow.f((Account) Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nnarrow, (Account) Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, Database.query(SELECT Id FROM Account)[0]: ' + PikOther.f(Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nother, Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Database.query(SELECT Id FROM Account).get(0): ' + PikOther.f(Database.query('SELECT Id FROM Account').get(0)); } catch (Exception e) { rows += '\nother, Database.query(SELECT Id FROM Account).get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (List<Account>) Database.query(SELECT Id FROM Account): ' + PikOther.f((List<Account>) Database.query('SELECT Id FROM Account')); } catch (Exception e) { rows += '\nother, (List<Account>) Database.query(SELECT Id FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) Database.query(SELECT Id FROM Account)[0]: ' + PikOther.f((Account) Database.query('SELECT Id FROM Account')[0]); } catch (Exception e) { rows += '\nother, (Account) Database.query(SELECT Id FROM Account)[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + PikOther.f((Account) Database.query('SELECT Id FROM Account LIMIT 1')); } catch (Exception e) { rows += '\nother, (Account) Database.query(SELECT Id FROM Account LIMIT 1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Database.countQuery(SELECT COUNT() FROM Account): ' + PikOther.f(Database.countQuery('SELECT COUNT() FROM Account')); } catch (Exception e) { rows += '\nother, Database.countQuery(SELECT COUNT() FROM Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, JSON.deserialize(text, Account.class): ' + PikOther.f(JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nother, JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) JSON.deserialize(text, Account.class): ' + PikOther.f((Account) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nother, (Account) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (SObject) JSON.deserialize(text, Account.class): ' + PikOther.f((SObject) JSON.deserialize(text, Account.class)); } catch (Exception e) { rows += '\nother, (SObject) JSON.deserialize(text, Account.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + PikOther.f((List<Account>) JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nother, (List<Account>) JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, JSON.deserialize([ + text + ], List<Account>.class): ' + PikOther.f(JSON.deserialize('[' + text + ']', List<Account>.class)); } catch (Exception e) { rows += '\nother, JSON.deserialize([ + text + ], List<Account>.class): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, JSON.deserializeUntyped(text): ' + PikOther.f(JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nother, JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Map<String, Object>) JSON.deserializeUntyped(text): ' + PikOther.f((Map<String, Object>) JSON.deserializeUntyped(text)); } catch (Exception e) { rows += '\nother, (Map<String, Object>) JSON.deserializeUntyped(text): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, JSON.serialize(acc): ' + PikOther.f(JSON.serialize(acc)); } catch (Exception e) { rows += '\nother, JSON.serialize(acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Type.forName(Account).newInstance(): ' + PikOther.f(Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nother, Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) Type.forName(Account).newInstance(): ' + PikOther.f((Account) Type.forName('Account').newInstance()); } catch (Exception e) { rows += '\nother, (Account) Type.forName(Account).newInstance(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
