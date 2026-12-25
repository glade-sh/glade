@IsTest
private class PikRecordsT {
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
        String rows = 'ROWS';
        try { rows += '\nall, acc.get(Name): ' + PikAll.f(acc.get('Name')); } catch (Exception e) { rows += '\nall, acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.get(NumberOfEmployees): ' + PikAll.f(acc.get('NumberOfEmployees')); } catch (Exception e) { rows += '\nall, acc.get(NumberOfEmployees): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob.get(Name): ' + PikAll.f(sob.get('Name')); } catch (Exception e) { rows += '\nall, sob.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (String) acc.get(Name): ' + PikAll.f((String) acc.get('Name')); } catch (Exception e) { rows += '\nall, (String) acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.get(Account.Name): ' + PikAll.f(acc.get(Account.Name)); } catch (Exception e) { rows += '\nall, acc.get(Account.Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.getSObject(Parent): ' + PikAll.f(acc.getSObject('Parent')); } catch (Exception e) { rows += '\nall, acc.getSObject(Parent): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.Parent: ' + PikAll.f(acc.Parent); } catch (Exception e) { rows += '\nall, acc.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.Name: ' + PikAll.f(acc.Name); } catch (Exception e) { rows += '\nall, acc.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.getSObjects(Contacts): ' + PikAll.f(acc.getSObjects('Contacts')); } catch (Exception e) { rows += '\nall, acc.getSObjects(Contacts): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.Contacts: ' + PikAll.f(acc.Contacts); } catch (Exception e) { rows += '\nall, acc.Contacts: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.put(Name, x): ' + PikAll.f(acc.put('Name', 'x')); } catch (Exception e) { rows += '\nall, acc.put(Name, x): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.getPopulatedFieldsAsMap(): ' + PikAll.f(acc.getPopulatedFieldsAsMap()); } catch (Exception e) { rows += '\nall, acc.getPopulatedFieldsAsMap(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.Id: ' + PikAll.f(acc.Id); } catch (Exception e) { rows += '\nall, acc.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob.Id: ' + PikAll.f(sob.Id); } catch (Exception e) { rows += '\nall, sob.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.ParentId: ' + PikAll.f(acc.ParentId); } catch (Exception e) { rows += '\nall, acc.ParentId: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.NumberOfEmployees: ' + PikAll.f(acc.NumberOfEmployees); } catch (Exception e) { rows += '\nall, acc.NumberOfEmployees: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.AnnualRevenue: ' + PikAll.f(acc.AnnualRevenue); } catch (Exception e) { rows += '\nall, acc.AnnualRevenue: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.CreatedDate: ' + PikAll.f(acc.CreatedDate); } catch (Exception e) { rows += '\nall, acc.CreatedDate: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (yes then acc or sob): ' + PikAll.f((yes ? acc : sob)); } catch (Exception e) { rows += '\nall, (yes then acc or sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (yes then sob or acc): ' + PikAll.f((yes ? sob : acc)); } catch (Exception e) { rows += '\nall, (yes then sob or acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (yes then acc or null): ' + PikAll.f((yes ? acc : null)); } catch (Exception e) { rows += '\nall, (yes then acc or null): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (acc ?? sob): ' + PikAll.f((acc ?? sob)); } catch (Exception e) { rows += '\nall, (acc ?? sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (sob ?? acc): ' + PikAll.f((sob ?? acc)); } catch (Exception e) { rows += '\nall, (sob ?? acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc?.Parent: ' + PikAll.f(acc?.Parent); } catch (Exception e) { rows += '\nall, acc?.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc?.clone(): ' + PikAll.f(acc?.clone()); } catch (Exception e) { rows += '\nall, acc?.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs?.get(0): ' + PikAll.f(sobs?.get(0)); } catch (Exception e) { rows += '\nall, sobs?.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (acc): ' + PikAll.f((acc)); } catch (Exception e) { rows += '\nall, (acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc = acc: ' + PikAll.f(acc = acc); } catch (Exception e) { rows += '\nall, acc = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob = acc: ' + PikAll.f(sob = acc); } catch (Exception e) { rows += '\nall, sob = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        String rows = 'ROWS';
        try { rows += '\nwide, acc.get(Name): ' + PikWide.f(acc.get('Name')); } catch (Exception e) { rows += '\nwide, acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.get(NumberOfEmployees): ' + PikWide.f(acc.get('NumberOfEmployees')); } catch (Exception e) { rows += '\nwide, acc.get(NumberOfEmployees): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob.get(Name): ' + PikWide.f(sob.get('Name')); } catch (Exception e) { rows += '\nwide, sob.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (String) acc.get(Name): ' + PikWide.f((String) acc.get('Name')); } catch (Exception e) { rows += '\nwide, (String) acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.get(Account.Name): ' + PikWide.f(acc.get(Account.Name)); } catch (Exception e) { rows += '\nwide, acc.get(Account.Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.getSObject(Parent): ' + PikWide.f(acc.getSObject('Parent')); } catch (Exception e) { rows += '\nwide, acc.getSObject(Parent): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.Parent: ' + PikWide.f(acc.Parent); } catch (Exception e) { rows += '\nwide, acc.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.Name: ' + PikWide.f(acc.Name); } catch (Exception e) { rows += '\nwide, acc.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.getSObjects(Contacts): ' + PikWide.f(acc.getSObjects('Contacts')); } catch (Exception e) { rows += '\nwide, acc.getSObjects(Contacts): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.Contacts: ' + PikWide.f(acc.Contacts); } catch (Exception e) { rows += '\nwide, acc.Contacts: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.put(Name, x): ' + PikWide.f(acc.put('Name', 'x')); } catch (Exception e) { rows += '\nwide, acc.put(Name, x): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.getPopulatedFieldsAsMap(): ' + PikWide.f(acc.getPopulatedFieldsAsMap()); } catch (Exception e) { rows += '\nwide, acc.getPopulatedFieldsAsMap(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.Id: ' + PikWide.f(acc.Id); } catch (Exception e) { rows += '\nwide, acc.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob.Id: ' + PikWide.f(sob.Id); } catch (Exception e) { rows += '\nwide, sob.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.ParentId: ' + PikWide.f(acc.ParentId); } catch (Exception e) { rows += '\nwide, acc.ParentId: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.NumberOfEmployees: ' + PikWide.f(acc.NumberOfEmployees); } catch (Exception e) { rows += '\nwide, acc.NumberOfEmployees: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.AnnualRevenue: ' + PikWide.f(acc.AnnualRevenue); } catch (Exception e) { rows += '\nwide, acc.AnnualRevenue: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.CreatedDate: ' + PikWide.f(acc.CreatedDate); } catch (Exception e) { rows += '\nwide, acc.CreatedDate: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (yes then acc or sob): ' + PikWide.f((yes ? acc : sob)); } catch (Exception e) { rows += '\nwide, (yes then acc or sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (yes then sob or acc): ' + PikWide.f((yes ? sob : acc)); } catch (Exception e) { rows += '\nwide, (yes then sob or acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (yes then acc or null): ' + PikWide.f((yes ? acc : null)); } catch (Exception e) { rows += '\nwide, (yes then acc or null): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (acc ?? sob): ' + PikWide.f((acc ?? sob)); } catch (Exception e) { rows += '\nwide, (acc ?? sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (sob ?? acc): ' + PikWide.f((sob ?? acc)); } catch (Exception e) { rows += '\nwide, (sob ?? acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc?.Parent: ' + PikWide.f(acc?.Parent); } catch (Exception e) { rows += '\nwide, acc?.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc?.clone(): ' + PikWide.f(acc?.clone()); } catch (Exception e) { rows += '\nwide, acc?.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs?.get(0): ' + PikWide.f(sobs?.get(0)); } catch (Exception e) { rows += '\nwide, sobs?.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (acc): ' + PikWide.f((acc)); } catch (Exception e) { rows += '\nwide, (acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc = acc: ' + PikWide.f(acc = acc); } catch (Exception e) { rows += '\nwide, acc = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob = acc: ' + PikWide.f(sob = acc); } catch (Exception e) { rows += '\nwide, sob = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        String rows = 'ROWS';
        try { rows += '\nnarrow, acc.get(Name): ' + PikNarrow.f(acc.get('Name')); } catch (Exception e) { rows += '\nnarrow, acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.get(NumberOfEmployees): ' + PikNarrow.f(acc.get('NumberOfEmployees')); } catch (Exception e) { rows += '\nnarrow, acc.get(NumberOfEmployees): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob.get(Name): ' + PikNarrow.f(sob.get('Name')); } catch (Exception e) { rows += '\nnarrow, sob.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (String) acc.get(Name): ' + PikNarrow.f((String) acc.get('Name')); } catch (Exception e) { rows += '\nnarrow, (String) acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.get(Account.Name): ' + PikNarrow.f(acc.get(Account.Name)); } catch (Exception e) { rows += '\nnarrow, acc.get(Account.Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.getSObject(Parent): ' + PikNarrow.f(acc.getSObject('Parent')); } catch (Exception e) { rows += '\nnarrow, acc.getSObject(Parent): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.Parent: ' + PikNarrow.f(acc.Parent); } catch (Exception e) { rows += '\nnarrow, acc.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.Name: ' + PikNarrow.f(acc.Name); } catch (Exception e) { rows += '\nnarrow, acc.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.getSObjects(Contacts): ' + PikNarrow.f(acc.getSObjects('Contacts')); } catch (Exception e) { rows += '\nnarrow, acc.getSObjects(Contacts): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.Contacts: ' + PikNarrow.f(acc.Contacts); } catch (Exception e) { rows += '\nnarrow, acc.Contacts: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.put(Name, x): ' + PikNarrow.f(acc.put('Name', 'x')); } catch (Exception e) { rows += '\nnarrow, acc.put(Name, x): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.getPopulatedFieldsAsMap(): ' + PikNarrow.f(acc.getPopulatedFieldsAsMap()); } catch (Exception e) { rows += '\nnarrow, acc.getPopulatedFieldsAsMap(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.Id: ' + PikNarrow.f(acc.Id); } catch (Exception e) { rows += '\nnarrow, acc.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob.Id: ' + PikNarrow.f(sob.Id); } catch (Exception e) { rows += '\nnarrow, sob.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.ParentId: ' + PikNarrow.f(acc.ParentId); } catch (Exception e) { rows += '\nnarrow, acc.ParentId: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.NumberOfEmployees: ' + PikNarrow.f(acc.NumberOfEmployees); } catch (Exception e) { rows += '\nnarrow, acc.NumberOfEmployees: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.AnnualRevenue: ' + PikNarrow.f(acc.AnnualRevenue); } catch (Exception e) { rows += '\nnarrow, acc.AnnualRevenue: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.CreatedDate: ' + PikNarrow.f(acc.CreatedDate); } catch (Exception e) { rows += '\nnarrow, acc.CreatedDate: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (yes then acc or sob): ' + PikNarrow.f((yes ? acc : sob)); } catch (Exception e) { rows += '\nnarrow, (yes then acc or sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (yes then sob or acc): ' + PikNarrow.f((yes ? sob : acc)); } catch (Exception e) { rows += '\nnarrow, (yes then sob or acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (yes then acc or null): ' + PikNarrow.f((yes ? acc : null)); } catch (Exception e) { rows += '\nnarrow, (yes then acc or null): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (acc ?? sob): ' + PikNarrow.f((acc ?? sob)); } catch (Exception e) { rows += '\nnarrow, (acc ?? sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (sob ?? acc): ' + PikNarrow.f((sob ?? acc)); } catch (Exception e) { rows += '\nnarrow, (sob ?? acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc?.Parent: ' + PikNarrow.f(acc?.Parent); } catch (Exception e) { rows += '\nnarrow, acc?.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc?.clone(): ' + PikNarrow.f(acc?.clone()); } catch (Exception e) { rows += '\nnarrow, acc?.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs?.get(0): ' + PikNarrow.f(sobs?.get(0)); } catch (Exception e) { rows += '\nnarrow, sobs?.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (acc): ' + PikNarrow.f((acc)); } catch (Exception e) { rows += '\nnarrow, (acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc = acc: ' + PikNarrow.f(acc = acc); } catch (Exception e) { rows += '\nnarrow, acc = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob = acc: ' + PikNarrow.f(sob = acc); } catch (Exception e) { rows += '\nnarrow, sob = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        String rows = 'ROWS';
        try { rows += '\nother, acc.get(Name): ' + PikOther.f(acc.get('Name')); } catch (Exception e) { rows += '\nother, acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.get(NumberOfEmployees): ' + PikOther.f(acc.get('NumberOfEmployees')); } catch (Exception e) { rows += '\nother, acc.get(NumberOfEmployees): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob.get(Name): ' + PikOther.f(sob.get('Name')); } catch (Exception e) { rows += '\nother, sob.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (String) acc.get(Name): ' + PikOther.f((String) acc.get('Name')); } catch (Exception e) { rows += '\nother, (String) acc.get(Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.get(Account.Name): ' + PikOther.f(acc.get(Account.Name)); } catch (Exception e) { rows += '\nother, acc.get(Account.Name): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.getSObject(Parent): ' + PikOther.f(acc.getSObject('Parent')); } catch (Exception e) { rows += '\nother, acc.getSObject(Parent): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.Parent: ' + PikOther.f(acc.Parent); } catch (Exception e) { rows += '\nother, acc.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.Name: ' + PikOther.f(acc.Name); } catch (Exception e) { rows += '\nother, acc.Name: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.getSObjects(Contacts): ' + PikOther.f(acc.getSObjects('Contacts')); } catch (Exception e) { rows += '\nother, acc.getSObjects(Contacts): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.Contacts: ' + PikOther.f(acc.Contacts); } catch (Exception e) { rows += '\nother, acc.Contacts: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.put(Name, x): ' + PikOther.f(acc.put('Name', 'x')); } catch (Exception e) { rows += '\nother, acc.put(Name, x): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.getPopulatedFieldsAsMap(): ' + PikOther.f(acc.getPopulatedFieldsAsMap()); } catch (Exception e) { rows += '\nother, acc.getPopulatedFieldsAsMap(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.Id: ' + PikOther.f(acc.Id); } catch (Exception e) { rows += '\nother, acc.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob.Id: ' + PikOther.f(sob.Id); } catch (Exception e) { rows += '\nother, sob.Id: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.ParentId: ' + PikOther.f(acc.ParentId); } catch (Exception e) { rows += '\nother, acc.ParentId: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.NumberOfEmployees: ' + PikOther.f(acc.NumberOfEmployees); } catch (Exception e) { rows += '\nother, acc.NumberOfEmployees: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.AnnualRevenue: ' + PikOther.f(acc.AnnualRevenue); } catch (Exception e) { rows += '\nother, acc.AnnualRevenue: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.CreatedDate: ' + PikOther.f(acc.CreatedDate); } catch (Exception e) { rows += '\nother, acc.CreatedDate: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (yes then acc or sob): ' + PikOther.f((yes ? acc : sob)); } catch (Exception e) { rows += '\nother, (yes then acc or sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (yes then sob or acc): ' + PikOther.f((yes ? sob : acc)); } catch (Exception e) { rows += '\nother, (yes then sob or acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (yes then acc or null): ' + PikOther.f((yes ? acc : null)); } catch (Exception e) { rows += '\nother, (yes then acc or null): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (acc ?? sob): ' + PikOther.f((acc ?? sob)); } catch (Exception e) { rows += '\nother, (acc ?? sob): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (sob ?? acc): ' + PikOther.f((sob ?? acc)); } catch (Exception e) { rows += '\nother, (sob ?? acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc?.Parent: ' + PikOther.f(acc?.Parent); } catch (Exception e) { rows += '\nother, acc?.Parent: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc?.clone(): ' + PikOther.f(acc?.clone()); } catch (Exception e) { rows += '\nother, acc?.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs?.get(0): ' + PikOther.f(sobs?.get(0)); } catch (Exception e) { rows += '\nother, sobs?.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (acc): ' + PikOther.f((acc)); } catch (Exception e) { rows += '\nother, (acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc = acc: ' + PikOther.f(acc = acc); } catch (Exception e) { rows += '\nother, acc = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob = acc: ' + PikOther.f(sob = acc); } catch (Exception e) { rows += '\nother, sob = acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
