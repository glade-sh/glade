@IsTest
private class PikTokensT {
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
        try { rows += '\nall, Schema.SObjectType.Account: ' + PikAll.f(Schema.SObjectType.Account); } catch (Exception e) { rows += '\nall, Schema.SObjectType.Account: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.SObjectType: ' + PikAll.f(Account.SObjectType); } catch (Exception e) { rows += '\nall, Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.Name: ' + PikAll.f(Account.Name); } catch (Exception e) { rows += '\nall, Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.SObjectType.getDescribe(): ' + PikAll.f(Account.SObjectType.getDescribe()); } catch (Exception e) { rows += '\nall, Account.SObjectType.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Schema.SObjectType.Account.fields.Name: ' + PikAll.f(Schema.SObjectType.Account.fields.Name); } catch (Exception e) { rows += '\nall, Schema.SObjectType.Account.fields.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.Name.getDescribe(): ' + PikAll.f(Account.Name.getDescribe()); } catch (Exception e) { rows += '\nall, Account.Name.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Schema.Account.Name: ' + PikAll.f(Schema.Account.Name); } catch (Exception e) { rows += '\nall, Schema.Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Schema.Account.SObjectType: ' + PikAll.f(Schema.Account.SObjectType); } catch (Exception e) { rows += '\nall, Schema.Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.getSObjectType(): ' + PikAll.f(acc.getSObjectType()); } catch (Exception e) { rows += '\nall, acc.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob.getSObjectType(): ' + PikAll.f(sob.getSObjectType()); } catch (Exception e) { rows += '\nall, sob.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.SObjectType.newSObject(): ' + PikAll.f(Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nall, Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.SObjectType.newSObject(k): ' + PikAll.f(Account.SObjectType.newSObject(k)); } catch (Exception e) { rows += '\nall, Account.SObjectType.newSObject(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) Account.SObjectType.newSObject(): ' + PikAll.f((Account) Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nall, (Account) Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + PikAll.f(Account.SObjectType.getDescribe().fields.getMap().get('name')); } catch (Exception e) { rows += '\nall, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Schema.getGlobalDescribe().get(account): ' + PikAll.f(Schema.getGlobalDescribe().get('account')); } catch (Exception e) { rows += '\nall, Schema.getGlobalDescribe().get(account): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, Schema.SObjectType.Account: ' + PikWide.f(Schema.SObjectType.Account); } catch (Exception e) { rows += '\nwide, Schema.SObjectType.Account: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.SObjectType: ' + PikWide.f(Account.SObjectType); } catch (Exception e) { rows += '\nwide, Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.Name: ' + PikWide.f(Account.Name); } catch (Exception e) { rows += '\nwide, Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.SObjectType.getDescribe(): ' + PikWide.f(Account.SObjectType.getDescribe()); } catch (Exception e) { rows += '\nwide, Account.SObjectType.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Schema.SObjectType.Account.fields.Name: ' + PikWide.f(Schema.SObjectType.Account.fields.Name); } catch (Exception e) { rows += '\nwide, Schema.SObjectType.Account.fields.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.Name.getDescribe(): ' + PikWide.f(Account.Name.getDescribe()); } catch (Exception e) { rows += '\nwide, Account.Name.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Schema.Account.Name: ' + PikWide.f(Schema.Account.Name); } catch (Exception e) { rows += '\nwide, Schema.Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Schema.Account.SObjectType: ' + PikWide.f(Schema.Account.SObjectType); } catch (Exception e) { rows += '\nwide, Schema.Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.getSObjectType(): ' + PikWide.f(acc.getSObjectType()); } catch (Exception e) { rows += '\nwide, acc.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob.getSObjectType(): ' + PikWide.f(sob.getSObjectType()); } catch (Exception e) { rows += '\nwide, sob.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.SObjectType.newSObject(): ' + PikWide.f(Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nwide, Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.SObjectType.newSObject(k): ' + PikWide.f(Account.SObjectType.newSObject(k)); } catch (Exception e) { rows += '\nwide, Account.SObjectType.newSObject(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) Account.SObjectType.newSObject(): ' + PikWide.f((Account) Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nwide, (Account) Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + PikWide.f(Account.SObjectType.getDescribe().fields.getMap().get('name')); } catch (Exception e) { rows += '\nwide, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Schema.getGlobalDescribe().get(account): ' + PikWide.f(Schema.getGlobalDescribe().get('account')); } catch (Exception e) { rows += '\nwide, Schema.getGlobalDescribe().get(account): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, Schema.SObjectType.Account: ' + PikNarrow.f(Schema.SObjectType.Account); } catch (Exception e) { rows += '\nnarrow, Schema.SObjectType.Account: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.SObjectType: ' + PikNarrow.f(Account.SObjectType); } catch (Exception e) { rows += '\nnarrow, Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.Name: ' + PikNarrow.f(Account.Name); } catch (Exception e) { rows += '\nnarrow, Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.SObjectType.getDescribe(): ' + PikNarrow.f(Account.SObjectType.getDescribe()); } catch (Exception e) { rows += '\nnarrow, Account.SObjectType.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Schema.SObjectType.Account.fields.Name: ' + PikNarrow.f(Schema.SObjectType.Account.fields.Name); } catch (Exception e) { rows += '\nnarrow, Schema.SObjectType.Account.fields.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.Name.getDescribe(): ' + PikNarrow.f(Account.Name.getDescribe()); } catch (Exception e) { rows += '\nnarrow, Account.Name.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Schema.Account.Name: ' + PikNarrow.f(Schema.Account.Name); } catch (Exception e) { rows += '\nnarrow, Schema.Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Schema.Account.SObjectType: ' + PikNarrow.f(Schema.Account.SObjectType); } catch (Exception e) { rows += '\nnarrow, Schema.Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.getSObjectType(): ' + PikNarrow.f(acc.getSObjectType()); } catch (Exception e) { rows += '\nnarrow, acc.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob.getSObjectType(): ' + PikNarrow.f(sob.getSObjectType()); } catch (Exception e) { rows += '\nnarrow, sob.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.SObjectType.newSObject(): ' + PikNarrow.f(Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nnarrow, Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.SObjectType.newSObject(k): ' + PikNarrow.f(Account.SObjectType.newSObject(k)); } catch (Exception e) { rows += '\nnarrow, Account.SObjectType.newSObject(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) Account.SObjectType.newSObject(): ' + PikNarrow.f((Account) Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nnarrow, (Account) Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + PikNarrow.f(Account.SObjectType.getDescribe().fields.getMap().get('name')); } catch (Exception e) { rows += '\nnarrow, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Schema.getGlobalDescribe().get(account): ' + PikNarrow.f(Schema.getGlobalDescribe().get('account')); } catch (Exception e) { rows += '\nnarrow, Schema.getGlobalDescribe().get(account): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, Schema.SObjectType.Account: ' + PikOther.f(Schema.SObjectType.Account); } catch (Exception e) { rows += '\nother, Schema.SObjectType.Account: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.SObjectType: ' + PikOther.f(Account.SObjectType); } catch (Exception e) { rows += '\nother, Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.Name: ' + PikOther.f(Account.Name); } catch (Exception e) { rows += '\nother, Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.SObjectType.getDescribe(): ' + PikOther.f(Account.SObjectType.getDescribe()); } catch (Exception e) { rows += '\nother, Account.SObjectType.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Schema.SObjectType.Account.fields.Name: ' + PikOther.f(Schema.SObjectType.Account.fields.Name); } catch (Exception e) { rows += '\nother, Schema.SObjectType.Account.fields.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.Name.getDescribe(): ' + PikOther.f(Account.Name.getDescribe()); } catch (Exception e) { rows += '\nother, Account.Name.getDescribe(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Schema.Account.Name: ' + PikOther.f(Schema.Account.Name); } catch (Exception e) { rows += '\nother, Schema.Account.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Schema.Account.SObjectType: ' + PikOther.f(Schema.Account.SObjectType); } catch (Exception e) { rows += '\nother, Schema.Account.SObjectType: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.getSObjectType(): ' + PikOther.f(acc.getSObjectType()); } catch (Exception e) { rows += '\nother, acc.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob.getSObjectType(): ' + PikOther.f(sob.getSObjectType()); } catch (Exception e) { rows += '\nother, sob.getSObjectType(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.SObjectType.newSObject(): ' + PikOther.f(Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nother, Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.SObjectType.newSObject(k): ' + PikOther.f(Account.SObjectType.newSObject(k)); } catch (Exception e) { rows += '\nother, Account.SObjectType.newSObject(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) Account.SObjectType.newSObject(): ' + PikOther.f((Account) Account.SObjectType.newSObject()); } catch (Exception e) { rows += '\nother, (Account) Account.SObjectType.newSObject(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + PikOther.f(Account.SObjectType.getDescribe().fields.getMap().get('name')); } catch (Exception e) { rows += '\nother, Account.SObjectType.getDescribe().fields.getMap().get(name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Schema.getGlobalDescribe().get(account): ' + PikOther.f(Schema.getGlobalDescribe().get('account')); } catch (Exception e) { rows += '\nother, Schema.getGlobalDescribe().get(account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
