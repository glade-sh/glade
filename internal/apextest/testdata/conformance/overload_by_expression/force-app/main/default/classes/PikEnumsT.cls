@IsTest
private class PikEnumsT {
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
        try { rows += '\nall, PikBase.Color.RED: ' + PikAll.f(PikBase.Color.RED); } catch (Exception e) { rows += '\nall, PikBase.Color.RED: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, PikBase.Color.values(): ' + PikAll.f(PikBase.Color.values()); } catch (Exception e) { rows += '\nall, PikBase.Color.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, PikBase.Color.RED.name(): ' + PikAll.f(PikBase.Color.RED.name()); } catch (Exception e) { rows += '\nall, PikBase.Color.RED.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, PikBase.Color.RED.ordinal(): ' + PikAll.f(PikBase.Color.RED.ordinal()); } catch (Exception e) { rows += '\nall, PikBase.Color.RED.ordinal(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, PikBase.Color.valueOf(RED): ' + PikAll.f(PikBase.Color.valueOf('RED')); } catch (Exception e) { rows += '\nall, PikBase.Color.valueOf(RED): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, LoggingLevel.DEBUG: ' + PikAll.f(LoggingLevel.DEBUG); } catch (Exception e) { rows += '\nall, LoggingLevel.DEBUG: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, LoggingLevel.DEBUG.name(): ' + PikAll.f(LoggingLevel.DEBUG.name()); } catch (Exception e) { rows += '\nall, LoggingLevel.DEBUG.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Type.forName(Account): ' + PikAll.f(Type.forName('Account')); } catch (Exception e) { rows += '\nall, Type.forName(Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Type.forName(Account).getName(): ' + PikAll.f(Type.forName('Account').getName()); } catch (Exception e) { rows += '\nall, Type.forName(Account).getName(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Account.class: ' + PikAll.f(Account.class); } catch (Exception e) { rows += '\nall, Account.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, List<Account>.class: ' + PikAll.f(List<Account>.class); } catch (Exception e) { rows += '\nall, List<Account>.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, PikBase.class: ' + PikAll.f(PikBase.class); } catch (Exception e) { rows += '\nall, PikBase.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, System.TriggerOperation.BEFORE_INSERT: ' + PikAll.f(System.TriggerOperation.BEFORE_INSERT); } catch (Exception e) { rows += '\nall, System.TriggerOperation.BEFORE_INSERT: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, UserInfo.getUserId(): ' + PikAll.f(UserInfo.getUserId()); } catch (Exception e) { rows += '\nall, UserInfo.getUserId(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Date.today(): ' + PikAll.f(Date.today()); } catch (Exception e) { rows += '\nall, Date.today(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, 1 + 1L: ' + PikAll.f(1 + 1L); } catch (Exception e) { rows += '\nall, 1 + 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, 5 / 2: ' + PikAll.f(5 / 2); } catch (Exception e) { rows += '\nall, 5 / 2: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, a + 1: ' + PikAll.f('a' + 1); } catch (Exception e) { rows += '\nall, a + 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, accs.size(): ' + PikAll.f(accs.size()); } catch (Exception e) { rows += '\nall, accs.size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Limits.getQueries(): ' + PikAll.f(Limits.getQueries()); } catch (Exception e) { rows += '\nall, Limits.getQueries(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, a.length(): ' + PikAll.f('a'.length()); } catch (Exception e) { rows += '\nall, a.length(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Integer.valueOf(1): ' + PikAll.f(Integer.valueOf('1')); } catch (Exception e) { rows += '\nall, Integer.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Long.valueOf(1): ' + PikAll.f(Long.valueOf('1')); } catch (Exception e) { rows += '\nall, Long.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Decimal.valueOf(1).longValue(): ' + PikAll.f(Decimal.valueOf('1').longValue()); } catch (Exception e) { rows += '\nall, Decimal.valueOf(1).longValue(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Math.max(1, 2): ' + PikAll.f(Math.max(1, 2)); } catch (Exception e) { rows += '\nall, Math.max(1, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Math.max(1L, 2L): ' + PikAll.f(Math.max(1L, 2L)); } catch (Exception e) { rows += '\nall, Math.max(1L, 2L): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nall, Math.mod(5, 2): ' + PikAll.f(Math.mod(5, 2)); } catch (Exception e) { rows += '\nall, Math.mod(5, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nwide, PikBase.Color.RED: ' + PikWide.f(PikBase.Color.RED); } catch (Exception e) { rows += '\nwide, PikBase.Color.RED: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, PikBase.Color.values(): ' + PikWide.f(PikBase.Color.values()); } catch (Exception e) { rows += '\nwide, PikBase.Color.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, PikBase.Color.RED.name(): ' + PikWide.f(PikBase.Color.RED.name()); } catch (Exception e) { rows += '\nwide, PikBase.Color.RED.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, PikBase.Color.RED.ordinal(): ' + PikWide.f(PikBase.Color.RED.ordinal()); } catch (Exception e) { rows += '\nwide, PikBase.Color.RED.ordinal(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, PikBase.Color.valueOf(RED): ' + PikWide.f(PikBase.Color.valueOf('RED')); } catch (Exception e) { rows += '\nwide, PikBase.Color.valueOf(RED): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, LoggingLevel.DEBUG: ' + PikWide.f(LoggingLevel.DEBUG); } catch (Exception e) { rows += '\nwide, LoggingLevel.DEBUG: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, LoggingLevel.DEBUG.name(): ' + PikWide.f(LoggingLevel.DEBUG.name()); } catch (Exception e) { rows += '\nwide, LoggingLevel.DEBUG.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Type.forName(Account): ' + PikWide.f(Type.forName('Account')); } catch (Exception e) { rows += '\nwide, Type.forName(Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Type.forName(Account).getName(): ' + PikWide.f(Type.forName('Account').getName()); } catch (Exception e) { rows += '\nwide, Type.forName(Account).getName(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Account.class: ' + PikWide.f(Account.class); } catch (Exception e) { rows += '\nwide, Account.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, List<Account>.class: ' + PikWide.f(List<Account>.class); } catch (Exception e) { rows += '\nwide, List<Account>.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, PikBase.class: ' + PikWide.f(PikBase.class); } catch (Exception e) { rows += '\nwide, PikBase.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, System.TriggerOperation.BEFORE_INSERT: ' + PikWide.f(System.TriggerOperation.BEFORE_INSERT); } catch (Exception e) { rows += '\nwide, System.TriggerOperation.BEFORE_INSERT: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, UserInfo.getUserId(): ' + PikWide.f(UserInfo.getUserId()); } catch (Exception e) { rows += '\nwide, UserInfo.getUserId(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Date.today(): ' + PikWide.f(Date.today()); } catch (Exception e) { rows += '\nwide, Date.today(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, 1 + 1L: ' + PikWide.f(1 + 1L); } catch (Exception e) { rows += '\nwide, 1 + 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, 5 / 2: ' + PikWide.f(5 / 2); } catch (Exception e) { rows += '\nwide, 5 / 2: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, a + 1: ' + PikWide.f('a' + 1); } catch (Exception e) { rows += '\nwide, a + 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, accs.size(): ' + PikWide.f(accs.size()); } catch (Exception e) { rows += '\nwide, accs.size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Limits.getQueries(): ' + PikWide.f(Limits.getQueries()); } catch (Exception e) { rows += '\nwide, Limits.getQueries(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, a.length(): ' + PikWide.f('a'.length()); } catch (Exception e) { rows += '\nwide, a.length(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Integer.valueOf(1): ' + PikWide.f(Integer.valueOf('1')); } catch (Exception e) { rows += '\nwide, Integer.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Long.valueOf(1): ' + PikWide.f(Long.valueOf('1')); } catch (Exception e) { rows += '\nwide, Long.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Decimal.valueOf(1).longValue(): ' + PikWide.f(Decimal.valueOf('1').longValue()); } catch (Exception e) { rows += '\nwide, Decimal.valueOf(1).longValue(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Math.max(1, 2): ' + PikWide.f(Math.max(1, 2)); } catch (Exception e) { rows += '\nwide, Math.max(1, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Math.max(1L, 2L): ' + PikWide.f(Math.max(1L, 2L)); } catch (Exception e) { rows += '\nwide, Math.max(1L, 2L): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nwide, Math.mod(5, 2): ' + PikWide.f(Math.mod(5, 2)); } catch (Exception e) { rows += '\nwide, Math.mod(5, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nnarrow, PikBase.Color.RED: ' + PikNarrow.f(PikBase.Color.RED); } catch (Exception e) { rows += '\nnarrow, PikBase.Color.RED: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, PikBase.Color.values(): ' + PikNarrow.f(PikBase.Color.values()); } catch (Exception e) { rows += '\nnarrow, PikBase.Color.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, PikBase.Color.RED.name(): ' + PikNarrow.f(PikBase.Color.RED.name()); } catch (Exception e) { rows += '\nnarrow, PikBase.Color.RED.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, PikBase.Color.RED.ordinal(): ' + PikNarrow.f(PikBase.Color.RED.ordinal()); } catch (Exception e) { rows += '\nnarrow, PikBase.Color.RED.ordinal(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, PikBase.Color.valueOf(RED): ' + PikNarrow.f(PikBase.Color.valueOf('RED')); } catch (Exception e) { rows += '\nnarrow, PikBase.Color.valueOf(RED): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, LoggingLevel.DEBUG: ' + PikNarrow.f(LoggingLevel.DEBUG); } catch (Exception e) { rows += '\nnarrow, LoggingLevel.DEBUG: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, LoggingLevel.DEBUG.name(): ' + PikNarrow.f(LoggingLevel.DEBUG.name()); } catch (Exception e) { rows += '\nnarrow, LoggingLevel.DEBUG.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Type.forName(Account): ' + PikNarrow.f(Type.forName('Account')); } catch (Exception e) { rows += '\nnarrow, Type.forName(Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Type.forName(Account).getName(): ' + PikNarrow.f(Type.forName('Account').getName()); } catch (Exception e) { rows += '\nnarrow, Type.forName(Account).getName(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Account.class: ' + PikNarrow.f(Account.class); } catch (Exception e) { rows += '\nnarrow, Account.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, List<Account>.class: ' + PikNarrow.f(List<Account>.class); } catch (Exception e) { rows += '\nnarrow, List<Account>.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, PikBase.class: ' + PikNarrow.f(PikBase.class); } catch (Exception e) { rows += '\nnarrow, PikBase.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, System.TriggerOperation.BEFORE_INSERT: ' + PikNarrow.f(System.TriggerOperation.BEFORE_INSERT); } catch (Exception e) { rows += '\nnarrow, System.TriggerOperation.BEFORE_INSERT: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, UserInfo.getUserId(): ' + PikNarrow.f(UserInfo.getUserId()); } catch (Exception e) { rows += '\nnarrow, UserInfo.getUserId(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Date.today(): ' + PikNarrow.f(Date.today()); } catch (Exception e) { rows += '\nnarrow, Date.today(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, 1 + 1L: ' + PikNarrow.f(1 + 1L); } catch (Exception e) { rows += '\nnarrow, 1 + 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, 5 / 2: ' + PikNarrow.f(5 / 2); } catch (Exception e) { rows += '\nnarrow, 5 / 2: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, a + 1: ' + PikNarrow.f('a' + 1); } catch (Exception e) { rows += '\nnarrow, a + 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, accs.size(): ' + PikNarrow.f(accs.size()); } catch (Exception e) { rows += '\nnarrow, accs.size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Limits.getQueries(): ' + PikNarrow.f(Limits.getQueries()); } catch (Exception e) { rows += '\nnarrow, Limits.getQueries(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, a.length(): ' + PikNarrow.f('a'.length()); } catch (Exception e) { rows += '\nnarrow, a.length(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Integer.valueOf(1): ' + PikNarrow.f(Integer.valueOf('1')); } catch (Exception e) { rows += '\nnarrow, Integer.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Long.valueOf(1): ' + PikNarrow.f(Long.valueOf('1')); } catch (Exception e) { rows += '\nnarrow, Long.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Decimal.valueOf(1).longValue(): ' + PikNarrow.f(Decimal.valueOf('1').longValue()); } catch (Exception e) { rows += '\nnarrow, Decimal.valueOf(1).longValue(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Math.max(1, 2): ' + PikNarrow.f(Math.max(1, 2)); } catch (Exception e) { rows += '\nnarrow, Math.max(1, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Math.max(1L, 2L): ' + PikNarrow.f(Math.max(1L, 2L)); } catch (Exception e) { rows += '\nnarrow, Math.max(1L, 2L): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nnarrow, Math.mod(5, 2): ' + PikNarrow.f(Math.mod(5, 2)); } catch (Exception e) { rows += '\nnarrow, Math.mod(5, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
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
        try { rows += '\nother, PikBase.Color.RED: ' + PikOther.f(PikBase.Color.RED); } catch (Exception e) { rows += '\nother, PikBase.Color.RED: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, PikBase.Color.values(): ' + PikOther.f(PikBase.Color.values()); } catch (Exception e) { rows += '\nother, PikBase.Color.values(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, PikBase.Color.RED.name(): ' + PikOther.f(PikBase.Color.RED.name()); } catch (Exception e) { rows += '\nother, PikBase.Color.RED.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, PikBase.Color.RED.ordinal(): ' + PikOther.f(PikBase.Color.RED.ordinal()); } catch (Exception e) { rows += '\nother, PikBase.Color.RED.ordinal(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, PikBase.Color.valueOf(RED): ' + PikOther.f(PikBase.Color.valueOf('RED')); } catch (Exception e) { rows += '\nother, PikBase.Color.valueOf(RED): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, LoggingLevel.DEBUG: ' + PikOther.f(LoggingLevel.DEBUG); } catch (Exception e) { rows += '\nother, LoggingLevel.DEBUG: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, LoggingLevel.DEBUG.name(): ' + PikOther.f(LoggingLevel.DEBUG.name()); } catch (Exception e) { rows += '\nother, LoggingLevel.DEBUG.name(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Type.forName(Account): ' + PikOther.f(Type.forName('Account')); } catch (Exception e) { rows += '\nother, Type.forName(Account): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Type.forName(Account).getName(): ' + PikOther.f(Type.forName('Account').getName()); } catch (Exception e) { rows += '\nother, Type.forName(Account).getName(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Account.class: ' + PikOther.f(Account.class); } catch (Exception e) { rows += '\nother, Account.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, List<Account>.class: ' + PikOther.f(List<Account>.class); } catch (Exception e) { rows += '\nother, List<Account>.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, PikBase.class: ' + PikOther.f(PikBase.class); } catch (Exception e) { rows += '\nother, PikBase.class: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, System.TriggerOperation.BEFORE_INSERT: ' + PikOther.f(System.TriggerOperation.BEFORE_INSERT); } catch (Exception e) { rows += '\nother, System.TriggerOperation.BEFORE_INSERT: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, UserInfo.getUserId(): ' + PikOther.f(UserInfo.getUserId()); } catch (Exception e) { rows += '\nother, UserInfo.getUserId(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Date.today(): ' + PikOther.f(Date.today()); } catch (Exception e) { rows += '\nother, Date.today(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, 1 + 1L: ' + PikOther.f(1 + 1L); } catch (Exception e) { rows += '\nother, 1 + 1L: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, 5 / 2: ' + PikOther.f(5 / 2); } catch (Exception e) { rows += '\nother, 5 / 2: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, a + 1: ' + PikOther.f('a' + 1); } catch (Exception e) { rows += '\nother, a + 1: ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, accs.size(): ' + PikOther.f(accs.size()); } catch (Exception e) { rows += '\nother, accs.size(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Limits.getQueries(): ' + PikOther.f(Limits.getQueries()); } catch (Exception e) { rows += '\nother, Limits.getQueries(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, a.length(): ' + PikOther.f('a'.length()); } catch (Exception e) { rows += '\nother, a.length(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Integer.valueOf(1): ' + PikOther.f(Integer.valueOf('1')); } catch (Exception e) { rows += '\nother, Integer.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Long.valueOf(1): ' + PikOther.f(Long.valueOf('1')); } catch (Exception e) { rows += '\nother, Long.valueOf(1): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Decimal.valueOf(1).longValue(): ' + PikOther.f(Decimal.valueOf('1').longValue()); } catch (Exception e) { rows += '\nother, Decimal.valueOf(1).longValue(): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Math.max(1, 2): ' + PikOther.f(Math.max(1, 2)); } catch (Exception e) { rows += '\nother, Math.max(1, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Math.max(1L, 2L): ' + PikOther.f(Math.max(1L, 2L)); } catch (Exception e) { rows += '\nother, Math.max(1L, 2L): ' + e.getTypeName() + ' ' + e.getMessage(); }
        try { rows += '\nother, Math.mod(5, 2): ' + PikOther.f(Math.mod(5, 2)); } catch (Exception e) { rows += '\nother, Math.mod(5, 2): ' + e.getTypeName() + ' ' + e.getMessage(); }
        System.assert(false, rows);
    }
}
