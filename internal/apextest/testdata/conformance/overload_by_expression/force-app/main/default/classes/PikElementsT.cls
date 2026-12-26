@IsTest
private class PikElementsT {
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
        try { rows += '\nall, accById.get(k): ' + PikAll.f(accById.get(k)); } catch (Exception e) { rows += '\nall, accById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobById.get(k): ' + PikAll.f(sobById.get(k)); } catch (Exception e) { rows += '\nall, sobById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.values(): ' + PikAll.f(accById.values()); } catch (Exception e) { rows += '\nall, accById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobById.values(): ' + PikAll.f(sobById.values()); } catch (Exception e) { rows += '\nall, sobById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.values()[0]: ' + PikAll.f(accById.values()[0]); } catch (Exception e) { rows += '\nall, accById.values()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.keySet(): ' + PikAll.f(accById.keySet()); } catch (Exception e) { rows += '\nall, accById.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accByName.get(a): ' + PikAll.f(accByName.get('a')); } catch (Exception e) { rows += '\nall, accByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accByName.keySet(): ' + PikAll.f(accByName.keySet()); } catch (Exception e) { rows += '\nall, accByName.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accByName: ' + PikAll.f(accByName); } catch (Exception e) { rows += '\nall, accByName: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, objByName.get(a): ' + PikAll.f(objByName.get('a')); } catch (Exception e) { rows += '\nall, objByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.get(0): ' + PikAll.f(accs.get(0)); } catch (Exception e) { rows += '\nall, accs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs[0]: ' + PikAll.f(accs[0]); } catch (Exception e) { rows += '\nall, accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs.get(0): ' + PikAll.f(sobs.get(0)); } catch (Exception e) { rows += '\nall, sobs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs[0]: ' + PikAll.f(sobs[0]); } catch (Exception e) { rows += '\nall, sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, objs.get(0): ' + PikAll.f(objs.get(0)); } catch (Exception e) { rows += '\nall, objs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, objs[0]: ' + PikAll.f(objs[0]); } catch (Exception e) { rows += '\nall, objs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (Account) sobs[0]: ' + PikAll.f((Account) sobs[0]); } catch (Exception e) { rows += '\nall, (Account) sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, (SObject) accs[0]: ' + PikAll.f((SObject) accs[0]); } catch (Exception e) { rows += '\nall, (SObject) accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.put(k, acc): ' + PikAll.f(accById.put(k, acc)); } catch (Exception e) { rows += '\nall, accById.put(k, acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accById.remove(k): ' + PikAll.f(accById.remove(k)); } catch (Exception e) { rows += '\nall, accById.remove(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.remove(0): ' + PikAll.f(accs.remove(0)); } catch (Exception e) { rows += '\nall, accs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, sobs.remove(0): ' + PikAll.f(sobs.remove(0)); } catch (Exception e) { rows += '\nall, sobs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new List<Account>{ acc }: ' + PikAll.f(new List<Account>{ acc }); } catch (Exception e) { rows += '\nall, new List<Account>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new List<SObject>{ acc }: ' + PikAll.f(new List<SObject>{ acc }); } catch (Exception e) { rows += '\nall, new List<SObject>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new List<Account>(accs): ' + PikAll.f(new List<Account>(accs)); } catch (Exception e) { rows += '\nall, new List<Account>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, new Map<Id, SObject>(accs): ' + PikAll.f(new Map<Id, SObject>(accs)); } catch (Exception e) { rows += '\nall, new Map<Id, SObject>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, accById.get(k): ' + PikWide.f(accById.get(k)); } catch (Exception e) { rows += '\nwide, accById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobById.get(k): ' + PikWide.f(sobById.get(k)); } catch (Exception e) { rows += '\nwide, sobById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.values(): ' + PikWide.f(accById.values()); } catch (Exception e) { rows += '\nwide, accById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobById.values(): ' + PikWide.f(sobById.values()); } catch (Exception e) { rows += '\nwide, sobById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.values()[0]: ' + PikWide.f(accById.values()[0]); } catch (Exception e) { rows += '\nwide, accById.values()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.keySet(): ' + PikWide.f(accById.keySet()); } catch (Exception e) { rows += '\nwide, accById.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accByName.get(a): ' + PikWide.f(accByName.get('a')); } catch (Exception e) { rows += '\nwide, accByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accByName.keySet(): ' + PikWide.f(accByName.keySet()); } catch (Exception e) { rows += '\nwide, accByName.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accByName: ' + PikWide.f(accByName); } catch (Exception e) { rows += '\nwide, accByName: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, objByName.get(a): ' + PikWide.f(objByName.get('a')); } catch (Exception e) { rows += '\nwide, objByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.get(0): ' + PikWide.f(accs.get(0)); } catch (Exception e) { rows += '\nwide, accs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs[0]: ' + PikWide.f(accs[0]); } catch (Exception e) { rows += '\nwide, accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs.get(0): ' + PikWide.f(sobs.get(0)); } catch (Exception e) { rows += '\nwide, sobs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs[0]: ' + PikWide.f(sobs[0]); } catch (Exception e) { rows += '\nwide, sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, objs.get(0): ' + PikWide.f(objs.get(0)); } catch (Exception e) { rows += '\nwide, objs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, objs[0]: ' + PikWide.f(objs[0]); } catch (Exception e) { rows += '\nwide, objs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (Account) sobs[0]: ' + PikWide.f((Account) sobs[0]); } catch (Exception e) { rows += '\nwide, (Account) sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, (SObject) accs[0]: ' + PikWide.f((SObject) accs[0]); } catch (Exception e) { rows += '\nwide, (SObject) accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.put(k, acc): ' + PikWide.f(accById.put(k, acc)); } catch (Exception e) { rows += '\nwide, accById.put(k, acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accById.remove(k): ' + PikWide.f(accById.remove(k)); } catch (Exception e) { rows += '\nwide, accById.remove(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.remove(0): ' + PikWide.f(accs.remove(0)); } catch (Exception e) { rows += '\nwide, accs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, sobs.remove(0): ' + PikWide.f(sobs.remove(0)); } catch (Exception e) { rows += '\nwide, sobs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new List<Account>{ acc }: ' + PikWide.f(new List<Account>{ acc }); } catch (Exception e) { rows += '\nwide, new List<Account>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new List<SObject>{ acc }: ' + PikWide.f(new List<SObject>{ acc }); } catch (Exception e) { rows += '\nwide, new List<SObject>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new List<Account>(accs): ' + PikWide.f(new List<Account>(accs)); } catch (Exception e) { rows += '\nwide, new List<Account>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, new Map<Id, SObject>(accs): ' + PikWide.f(new Map<Id, SObject>(accs)); } catch (Exception e) { rows += '\nwide, new Map<Id, SObject>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, accById.get(k): ' + PikNarrow.f(accById.get(k)); } catch (Exception e) { rows += '\nnarrow, accById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobById.get(k): ' + PikNarrow.f(sobById.get(k)); } catch (Exception e) { rows += '\nnarrow, sobById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.values(): ' + PikNarrow.f(accById.values()); } catch (Exception e) { rows += '\nnarrow, accById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobById.values(): ' + PikNarrow.f(sobById.values()); } catch (Exception e) { rows += '\nnarrow, sobById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.values()[0]: ' + PikNarrow.f(accById.values()[0]); } catch (Exception e) { rows += '\nnarrow, accById.values()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.keySet(): ' + PikNarrow.f(accById.keySet()); } catch (Exception e) { rows += '\nnarrow, accById.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accByName.get(a): ' + PikNarrow.f(accByName.get('a')); } catch (Exception e) { rows += '\nnarrow, accByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accByName.keySet(): ' + PikNarrow.f(accByName.keySet()); } catch (Exception e) { rows += '\nnarrow, accByName.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accByName: ' + PikNarrow.f(accByName); } catch (Exception e) { rows += '\nnarrow, accByName: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, objByName.get(a): ' + PikNarrow.f(objByName.get('a')); } catch (Exception e) { rows += '\nnarrow, objByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.get(0): ' + PikNarrow.f(accs.get(0)); } catch (Exception e) { rows += '\nnarrow, accs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs[0]: ' + PikNarrow.f(accs[0]); } catch (Exception e) { rows += '\nnarrow, accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs.get(0): ' + PikNarrow.f(sobs.get(0)); } catch (Exception e) { rows += '\nnarrow, sobs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs[0]: ' + PikNarrow.f(sobs[0]); } catch (Exception e) { rows += '\nnarrow, sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, objs.get(0): ' + PikNarrow.f(objs.get(0)); } catch (Exception e) { rows += '\nnarrow, objs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, objs[0]: ' + PikNarrow.f(objs[0]); } catch (Exception e) { rows += '\nnarrow, objs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (Account) sobs[0]: ' + PikNarrow.f((Account) sobs[0]); } catch (Exception e) { rows += '\nnarrow, (Account) sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, (SObject) accs[0]: ' + PikNarrow.f((SObject) accs[0]); } catch (Exception e) { rows += '\nnarrow, (SObject) accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.put(k, acc): ' + PikNarrow.f(accById.put(k, acc)); } catch (Exception e) { rows += '\nnarrow, accById.put(k, acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accById.remove(k): ' + PikNarrow.f(accById.remove(k)); } catch (Exception e) { rows += '\nnarrow, accById.remove(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.remove(0): ' + PikNarrow.f(accs.remove(0)); } catch (Exception e) { rows += '\nnarrow, accs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, sobs.remove(0): ' + PikNarrow.f(sobs.remove(0)); } catch (Exception e) { rows += '\nnarrow, sobs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new List<Account>{ acc }: ' + PikNarrow.f(new List<Account>{ acc }); } catch (Exception e) { rows += '\nnarrow, new List<Account>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new List<SObject>{ acc }: ' + PikNarrow.f(new List<SObject>{ acc }); } catch (Exception e) { rows += '\nnarrow, new List<SObject>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new List<Account>(accs): ' + PikNarrow.f(new List<Account>(accs)); } catch (Exception e) { rows += '\nnarrow, new List<Account>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, new Map<Id, SObject>(accs): ' + PikNarrow.f(new Map<Id, SObject>(accs)); } catch (Exception e) { rows += '\nnarrow, new Map<Id, SObject>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, accById.get(k): ' + PikOther.f(accById.get(k)); } catch (Exception e) { rows += '\nother, accById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobById.get(k): ' + PikOther.f(sobById.get(k)); } catch (Exception e) { rows += '\nother, sobById.get(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.values(): ' + PikOther.f(accById.values()); } catch (Exception e) { rows += '\nother, accById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobById.values(): ' + PikOther.f(sobById.values()); } catch (Exception e) { rows += '\nother, sobById.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.values()[0]: ' + PikOther.f(accById.values()[0]); } catch (Exception e) { rows += '\nother, accById.values()[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.keySet(): ' + PikOther.f(accById.keySet()); } catch (Exception e) { rows += '\nother, accById.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accByName.get(a): ' + PikOther.f(accByName.get('a')); } catch (Exception e) { rows += '\nother, accByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accByName.keySet(): ' + PikOther.f(accByName.keySet()); } catch (Exception e) { rows += '\nother, accByName.keySet(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accByName: ' + PikOther.f(accByName); } catch (Exception e) { rows += '\nother, accByName: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, objByName.get(a): ' + PikOther.f(objByName.get('a')); } catch (Exception e) { rows += '\nother, objByName.get(a): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.get(0): ' + PikOther.f(accs.get(0)); } catch (Exception e) { rows += '\nother, accs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs[0]: ' + PikOther.f(accs[0]); } catch (Exception e) { rows += '\nother, accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs.get(0): ' + PikOther.f(sobs.get(0)); } catch (Exception e) { rows += '\nother, sobs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs[0]: ' + PikOther.f(sobs[0]); } catch (Exception e) { rows += '\nother, sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, objs.get(0): ' + PikOther.f(objs.get(0)); } catch (Exception e) { rows += '\nother, objs.get(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, objs[0]: ' + PikOther.f(objs[0]); } catch (Exception e) { rows += '\nother, objs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (Account) sobs[0]: ' + PikOther.f((Account) sobs[0]); } catch (Exception e) { rows += '\nother, (Account) sobs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, (SObject) accs[0]: ' + PikOther.f((SObject) accs[0]); } catch (Exception e) { rows += '\nother, (SObject) accs[0]: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.put(k, acc): ' + PikOther.f(accById.put(k, acc)); } catch (Exception e) { rows += '\nother, accById.put(k, acc): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accById.remove(k): ' + PikOther.f(accById.remove(k)); } catch (Exception e) { rows += '\nother, accById.remove(k): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.remove(0): ' + PikOther.f(accs.remove(0)); } catch (Exception e) { rows += '\nother, accs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, sobs.remove(0): ' + PikOther.f(sobs.remove(0)); } catch (Exception e) { rows += '\nother, sobs.remove(0): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new List<Account>{ acc }: ' + PikOther.f(new List<Account>{ acc }); } catch (Exception e) { rows += '\nother, new List<Account>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new List<SObject>{ acc }: ' + PikOther.f(new List<SObject>{ acc }); } catch (Exception e) { rows += '\nother, new List<SObject>{ acc }: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new List<Account>(accs): ' + PikOther.f(new List<Account>(accs)); } catch (Exception e) { rows += '\nother, new List<Account>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, new Map<Id, SObject>(accs): ' + PikOther.f(new Map<Id, SObject>(accs)); } catch (Exception e) { rows += '\nother, new Map<Id, SObject>(accs): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
