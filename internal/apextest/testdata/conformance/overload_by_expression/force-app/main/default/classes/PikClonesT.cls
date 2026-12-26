@IsTest
private class PikClonesT {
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
        try { rows += '\nall, acc.clone(): ' + PikAll.f(acc.clone()); } catch (Exception e) { rows += '\nall, acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.clone(true): ' + PikAll.f(acc.clone(true)); } catch (Exception e) { rows += '\nall, acc.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, acc.clone(true, true, true, true): ' + PikAll.f(acc.clone(true, true, true, true)); } catch (Exception e) { rows += '\nall, acc.clone(true, true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob.clone(): ' + PikAll.f(sob.clone()); } catch (Exception e) { rows += '\nall, sob.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sob.clone(true): ' + PikAll.f(sob.clone(true)); } catch (Exception e) { rows += '\nall, sob.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, ((SObject) acc).clone(): ' + PikAll.f(((SObject) acc).clone()); } catch (Exception e) { rows += '\nall, ((SObject) acc).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) acc.clone(): ' + PikAll.f((Account) acc.clone()); } catch (Exception e) { rows += '\nall, (Account) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (SObject) acc.clone(): ' + PikAll.f((SObject) acc.clone()); } catch (Exception e) { rows += '\nall, (SObject) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.clone(): ' + PikAll.f(accs.clone()); } catch (Exception e) { rows += '\nall, accs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.deepClone(): ' + PikAll.f(accs.deepClone()); } catch (Exception e) { rows += '\nall, accs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.deepClone(true, true, true): ' + PikAll.f(accs.deepClone(true, true, true)); } catch (Exception e) { rows += '\nall, accs.deepClone(true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.deepClone()[0]: ' + PikAll.f(accs.deepClone()[0]); } catch (Exception e) { rows += '\nall, accs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.deepClone().get(0): ' + PikAll.f(accs.deepClone().get(0)); } catch (Exception e) { rows += '\nall, accs.deepClone().get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs.clone(): ' + PikAll.f(sobs.clone()); } catch (Exception e) { rows += '\nall, sobs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs.deepClone(): ' + PikAll.f(sobs.deepClone()); } catch (Exception e) { rows += '\nall, sobs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs.deepClone()[0]: ' + PikAll.f(sobs.deepClone()[0]); } catch (Exception e) { rows += '\nall, sobs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.clone(): ' + PikAll.f(accById.clone()); } catch (Exception e) { rows += '\nall, accById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.deepClone(): ' + PikAll.f(accById.deepClone()); } catch (Exception e) { rows += '\nall, accById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.deepClone().values(): ' + PikAll.f(accById.deepClone().values()); } catch (Exception e) { rows += '\nall, accById.deepClone().values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobById.clone(): ' + PikAll.f(sobById.clone()); } catch (Exception e) { rows += '\nall, sobById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobById.deepClone(): ' + PikAll.f(sobById.deepClone()); } catch (Exception e) { rows += '\nall, sobById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new Account(Name = x).clone(): ' + PikAll.f(new Account(Name = 'x').clone()); } catch (Exception e) { rows += '\nall, new Account(Name = x).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs[0].clone(): ' + PikAll.f(accs[0].clone()); } catch (Exception e) { rows += '\nall, accs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs[0].clone(): ' + PikAll.f(sobs[0].clone()); } catch (Exception e) { rows += '\nall, sobs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, acc.clone(): ' + PikWide.f(acc.clone()); } catch (Exception e) { rows += '\nwide, acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.clone(true): ' + PikWide.f(acc.clone(true)); } catch (Exception e) { rows += '\nwide, acc.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, acc.clone(true, true, true, true): ' + PikWide.f(acc.clone(true, true, true, true)); } catch (Exception e) { rows += '\nwide, acc.clone(true, true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob.clone(): ' + PikWide.f(sob.clone()); } catch (Exception e) { rows += '\nwide, sob.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sob.clone(true): ' + PikWide.f(sob.clone(true)); } catch (Exception e) { rows += '\nwide, sob.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, ((SObject) acc).clone(): ' + PikWide.f(((SObject) acc).clone()); } catch (Exception e) { rows += '\nwide, ((SObject) acc).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) acc.clone(): ' + PikWide.f((Account) acc.clone()); } catch (Exception e) { rows += '\nwide, (Account) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (SObject) acc.clone(): ' + PikWide.f((SObject) acc.clone()); } catch (Exception e) { rows += '\nwide, (SObject) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.clone(): ' + PikWide.f(accs.clone()); } catch (Exception e) { rows += '\nwide, accs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.deepClone(): ' + PikWide.f(accs.deepClone()); } catch (Exception e) { rows += '\nwide, accs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.deepClone(true, true, true): ' + PikWide.f(accs.deepClone(true, true, true)); } catch (Exception e) { rows += '\nwide, accs.deepClone(true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.deepClone()[0]: ' + PikWide.f(accs.deepClone()[0]); } catch (Exception e) { rows += '\nwide, accs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.deepClone().get(0): ' + PikWide.f(accs.deepClone().get(0)); } catch (Exception e) { rows += '\nwide, accs.deepClone().get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs.clone(): ' + PikWide.f(sobs.clone()); } catch (Exception e) { rows += '\nwide, sobs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs.deepClone(): ' + PikWide.f(sobs.deepClone()); } catch (Exception e) { rows += '\nwide, sobs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs.deepClone()[0]: ' + PikWide.f(sobs.deepClone()[0]); } catch (Exception e) { rows += '\nwide, sobs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.clone(): ' + PikWide.f(accById.clone()); } catch (Exception e) { rows += '\nwide, accById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.deepClone(): ' + PikWide.f(accById.deepClone()); } catch (Exception e) { rows += '\nwide, accById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.deepClone().values(): ' + PikWide.f(accById.deepClone().values()); } catch (Exception e) { rows += '\nwide, accById.deepClone().values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobById.clone(): ' + PikWide.f(sobById.clone()); } catch (Exception e) { rows += '\nwide, sobById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobById.deepClone(): ' + PikWide.f(sobById.deepClone()); } catch (Exception e) { rows += '\nwide, sobById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new Account(Name = x).clone(): ' + PikWide.f(new Account(Name = 'x').clone()); } catch (Exception e) { rows += '\nwide, new Account(Name = x).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs[0].clone(): ' + PikWide.f(accs[0].clone()); } catch (Exception e) { rows += '\nwide, accs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs[0].clone(): ' + PikWide.f(sobs[0].clone()); } catch (Exception e) { rows += '\nwide, sobs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, acc.clone(): ' + PikNarrow.f(acc.clone()); } catch (Exception e) { rows += '\nnarrow, acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.clone(true): ' + PikNarrow.f(acc.clone(true)); } catch (Exception e) { rows += '\nnarrow, acc.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, acc.clone(true, true, true, true): ' + PikNarrow.f(acc.clone(true, true, true, true)); } catch (Exception e) { rows += '\nnarrow, acc.clone(true, true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob.clone(): ' + PikNarrow.f(sob.clone()); } catch (Exception e) { rows += '\nnarrow, sob.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sob.clone(true): ' + PikNarrow.f(sob.clone(true)); } catch (Exception e) { rows += '\nnarrow, sob.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, ((SObject) acc).clone(): ' + PikNarrow.f(((SObject) acc).clone()); } catch (Exception e) { rows += '\nnarrow, ((SObject) acc).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) acc.clone(): ' + PikNarrow.f((Account) acc.clone()); } catch (Exception e) { rows += '\nnarrow, (Account) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (SObject) acc.clone(): ' + PikNarrow.f((SObject) acc.clone()); } catch (Exception e) { rows += '\nnarrow, (SObject) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.clone(): ' + PikNarrow.f(accs.clone()); } catch (Exception e) { rows += '\nnarrow, accs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.deepClone(): ' + PikNarrow.f(accs.deepClone()); } catch (Exception e) { rows += '\nnarrow, accs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.deepClone(true, true, true): ' + PikNarrow.f(accs.deepClone(true, true, true)); } catch (Exception e) { rows += '\nnarrow, accs.deepClone(true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.deepClone()[0]: ' + PikNarrow.f(accs.deepClone()[0]); } catch (Exception e) { rows += '\nnarrow, accs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.deepClone().get(0): ' + PikNarrow.f(accs.deepClone().get(0)); } catch (Exception e) { rows += '\nnarrow, accs.deepClone().get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs.clone(): ' + PikNarrow.f(sobs.clone()); } catch (Exception e) { rows += '\nnarrow, sobs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs.deepClone(): ' + PikNarrow.f(sobs.deepClone()); } catch (Exception e) { rows += '\nnarrow, sobs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs.deepClone()[0]: ' + PikNarrow.f(sobs.deepClone()[0]); } catch (Exception e) { rows += '\nnarrow, sobs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.clone(): ' + PikNarrow.f(accById.clone()); } catch (Exception e) { rows += '\nnarrow, accById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.deepClone(): ' + PikNarrow.f(accById.deepClone()); } catch (Exception e) { rows += '\nnarrow, accById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.deepClone().values(): ' + PikNarrow.f(accById.deepClone().values()); } catch (Exception e) { rows += '\nnarrow, accById.deepClone().values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobById.clone(): ' + PikNarrow.f(sobById.clone()); } catch (Exception e) { rows += '\nnarrow, sobById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobById.deepClone(): ' + PikNarrow.f(sobById.deepClone()); } catch (Exception e) { rows += '\nnarrow, sobById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new Account(Name = x).clone(): ' + PikNarrow.f(new Account(Name = 'x').clone()); } catch (Exception e) { rows += '\nnarrow, new Account(Name = x).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs[0].clone(): ' + PikNarrow.f(accs[0].clone()); } catch (Exception e) { rows += '\nnarrow, accs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs[0].clone(): ' + PikNarrow.f(sobs[0].clone()); } catch (Exception e) { rows += '\nnarrow, sobs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, acc.clone(): ' + PikOther.f(acc.clone()); } catch (Exception e) { rows += '\nother, acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.clone(true): ' + PikOther.f(acc.clone(true)); } catch (Exception e) { rows += '\nother, acc.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, acc.clone(true, true, true, true): ' + PikOther.f(acc.clone(true, true, true, true)); } catch (Exception e) { rows += '\nother, acc.clone(true, true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob.clone(): ' + PikOther.f(sob.clone()); } catch (Exception e) { rows += '\nother, sob.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sob.clone(true): ' + PikOther.f(sob.clone(true)); } catch (Exception e) { rows += '\nother, sob.clone(true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, ((SObject) acc).clone(): ' + PikOther.f(((SObject) acc).clone()); } catch (Exception e) { rows += '\nother, ((SObject) acc).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) acc.clone(): ' + PikOther.f((Account) acc.clone()); } catch (Exception e) { rows += '\nother, (Account) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (SObject) acc.clone(): ' + PikOther.f((SObject) acc.clone()); } catch (Exception e) { rows += '\nother, (SObject) acc.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.clone(): ' + PikOther.f(accs.clone()); } catch (Exception e) { rows += '\nother, accs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.deepClone(): ' + PikOther.f(accs.deepClone()); } catch (Exception e) { rows += '\nother, accs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.deepClone(true, true, true): ' + PikOther.f(accs.deepClone(true, true, true)); } catch (Exception e) { rows += '\nother, accs.deepClone(true, true, true): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.deepClone()[0]: ' + PikOther.f(accs.deepClone()[0]); } catch (Exception e) { rows += '\nother, accs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.deepClone().get(0): ' + PikOther.f(accs.deepClone().get(0)); } catch (Exception e) { rows += '\nother, accs.deepClone().get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs.clone(): ' + PikOther.f(sobs.clone()); } catch (Exception e) { rows += '\nother, sobs.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs.deepClone(): ' + PikOther.f(sobs.deepClone()); } catch (Exception e) { rows += '\nother, sobs.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs.deepClone()[0]: ' + PikOther.f(sobs.deepClone()[0]); } catch (Exception e) { rows += '\nother, sobs.deepClone()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.clone(): ' + PikOther.f(accById.clone()); } catch (Exception e) { rows += '\nother, accById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.deepClone(): ' + PikOther.f(accById.deepClone()); } catch (Exception e) { rows += '\nother, accById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.deepClone().values(): ' + PikOther.f(accById.deepClone().values()); } catch (Exception e) { rows += '\nother, accById.deepClone().values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobById.clone(): ' + PikOther.f(sobById.clone()); } catch (Exception e) { rows += '\nother, sobById.clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobById.deepClone(): ' + PikOther.f(sobById.deepClone()); } catch (Exception e) { rows += '\nother, sobById.deepClone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new Account(Name = x).clone(): ' + PikOther.f(new Account(Name = 'x').clone()); } catch (Exception e) { rows += '\nother, new Account(Name = x).clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs[0].clone(): ' + PikOther.f(accs[0].clone()); } catch (Exception e) { rows += '\nother, accs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs[0].clone(): ' + PikOther.f(sobs[0].clone()); } catch (Exception e) { rows += '\nother, sobs[0].clone(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
