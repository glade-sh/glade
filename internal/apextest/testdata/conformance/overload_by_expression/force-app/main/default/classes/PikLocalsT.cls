@IsTest
private class PikLocalsT {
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
        try { rows += '\nall, acc: ' + PikAll.f(acc); } catch (Exception e) { rows += '\nall, acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob: ' + PikAll.f(sob); } catch (Exception e) { rows += '\nall, sob: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, obj: ' + PikAll.f(obj); } catch (Exception e) { rows += '\nall, obj: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs: ' + PikAll.f(accs); } catch (Exception e) { rows += '\nall, accs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs: ' + PikAll.f(sobs); } catch (Exception e) { rows += '\nall, sobs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById: ' + PikAll.f(accById); } catch (Exception e) { rows += '\nall, accById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobById: ' + PikAll.f(sobById); } catch (Exception e) { rows += '\nall, sobById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, k: ' + PikAll.f(k); } catch (Exception e) { rows += '\nall, k: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, text: ' + PikAll.f(text); } catch (Exception e) { rows += '\nall, text: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, 1: ' + PikAll.f(1); } catch (Exception e) { rows += '\nall, 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, 1L: ' + PikAll.f(1L); } catch (Exception e) { rows += '\nall, 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, 1.5: ' + PikAll.f(1.5); } catch (Exception e) { rows += '\nall, 1.5: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, yes: ' + PikAll.f(yes); } catch (Exception e) { rows += '\nall, yes: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, acc: ' + PikWide.f(acc); } catch (Exception e) { rows += '\nwide, acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob: ' + PikWide.f(sob); } catch (Exception e) { rows += '\nwide, sob: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, obj: ' + PikWide.f(obj); } catch (Exception e) { rows += '\nwide, obj: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs: ' + PikWide.f(accs); } catch (Exception e) { rows += '\nwide, accs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs: ' + PikWide.f(sobs); } catch (Exception e) { rows += '\nwide, sobs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById: ' + PikWide.f(accById); } catch (Exception e) { rows += '\nwide, accById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobById: ' + PikWide.f(sobById); } catch (Exception e) { rows += '\nwide, sobById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, k: ' + PikWide.f(k); } catch (Exception e) { rows += '\nwide, k: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, text: ' + PikWide.f(text); } catch (Exception e) { rows += '\nwide, text: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, 1: ' + PikWide.f(1); } catch (Exception e) { rows += '\nwide, 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, 1L: ' + PikWide.f(1L); } catch (Exception e) { rows += '\nwide, 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, 1.5: ' + PikWide.f(1.5); } catch (Exception e) { rows += '\nwide, 1.5: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, yes: ' + PikWide.f(yes); } catch (Exception e) { rows += '\nwide, yes: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, acc: ' + PikNarrow.f(acc); } catch (Exception e) { rows += '\nnarrow, acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob: ' + PikNarrow.f(sob); } catch (Exception e) { rows += '\nnarrow, sob: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, obj: ' + PikNarrow.f(obj); } catch (Exception e) { rows += '\nnarrow, obj: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs: ' + PikNarrow.f(accs); } catch (Exception e) { rows += '\nnarrow, accs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs: ' + PikNarrow.f(sobs); } catch (Exception e) { rows += '\nnarrow, sobs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById: ' + PikNarrow.f(accById); } catch (Exception e) { rows += '\nnarrow, accById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobById: ' + PikNarrow.f(sobById); } catch (Exception e) { rows += '\nnarrow, sobById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, k: ' + PikNarrow.f(k); } catch (Exception e) { rows += '\nnarrow, k: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, text: ' + PikNarrow.f(text); } catch (Exception e) { rows += '\nnarrow, text: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, 1: ' + PikNarrow.f(1); } catch (Exception e) { rows += '\nnarrow, 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, 1L: ' + PikNarrow.f(1L); } catch (Exception e) { rows += '\nnarrow, 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, 1.5: ' + PikNarrow.f(1.5); } catch (Exception e) { rows += '\nnarrow, 1.5: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, yes: ' + PikNarrow.f(yes); } catch (Exception e) { rows += '\nnarrow, yes: ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, acc: ' + PikOther.f(acc); } catch (Exception e) { rows += '\nother, acc: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob: ' + PikOther.f(sob); } catch (Exception e) { rows += '\nother, sob: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, obj: ' + PikOther.f(obj); } catch (Exception e) { rows += '\nother, obj: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs: ' + PikOther.f(accs); } catch (Exception e) { rows += '\nother, accs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs: ' + PikOther.f(sobs); } catch (Exception e) { rows += '\nother, sobs: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById: ' + PikOther.f(accById); } catch (Exception e) { rows += '\nother, accById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobById: ' + PikOther.f(sobById); } catch (Exception e) { rows += '\nother, sobById: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, k: ' + PikOther.f(k); } catch (Exception e) { rows += '\nother, k: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, text: ' + PikOther.f(text); } catch (Exception e) { rows += '\nother, text: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, 1: ' + PikOther.f(1); } catch (Exception e) { rows += '\nother, 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, 1L: ' + PikOther.f(1L); } catch (Exception e) { rows += '\nother, 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, 1.5: ' + PikOther.f(1.5); } catch (Exception e) { rows += '\nother, 1.5: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, yes: ' + PikOther.f(yes); } catch (Exception e) { rows += '\nother, yes: ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
