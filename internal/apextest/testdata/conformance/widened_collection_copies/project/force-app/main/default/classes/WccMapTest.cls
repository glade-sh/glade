@IsTest
private class WccMapTest {
    private static Id one = '001000000000001AAA';
    private static Id two = '001000000000002AAA';
    private static Map<Id, SObject> wide() {
        Map<Id, Account> a = new Map<Id, Account>{ one => new Account(Name = 'a') };
        Object o = a;
        return (Map<Id, SObject>) o;
    }
    private static Map<Id, SObject> made() { return new Map<Id, SObject>{ one => new Account(Name = 'a') }; }
    private static String narrow(Object o) { return ' accounts ' + (o instanceof Map<Id, Account>) + ' records ' + (o instanceof Map<Id, SObject>); }
    private static String put(Map<Id, SObject> c) {
        String before = narrow(c);
        try { c.put(two, new Contact()); } catch (Exception e) { return 'size ' + c.size() + before + ' ' + e.getTypeName() + ': ' + e.getMessage(); }
        return 'size ' + c.size() + narrow(c);
    }
    private static String itselfAnswer() {
        return put(wide());
    }
    @IsTest static void itself() {
        String got;
        try { got = itselfAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String clonedAnswer() {
        return put(wide().clone());
    }
    @IsTest static void cloned() {
        String got;
        try { got = clonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String deepClonedAnswer() {
        return put(wide().deepClone());
    }
    @IsTest static void deepCloned() {
        String got;
        try { got = deepClonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        return put(new Map<Id, SObject>(wide()));
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String plainAnswer() {
        return put(made());
    }
    @IsTest static void plain() {
        String got;
        try { got = plainAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String plainClonedAnswer() {
        return put(made().clone());
    }
    @IsTest static void plainCloned() {
        String got;
        try { got = plainClonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String putAllAnswer() {
        Map<Id, SObject> w = wide();
        String more = '';
        try { w.putAll(new Map<Id, SObject>{ two => new Contact() }); } catch (Exception e) { more = ' ' + e.getTypeName() + ': ' + e.getMessage(); }
        return 'size ' + w.size() + narrow(w) + more;
    }
    @IsTest static void putAll() {
        String got;
        try { got = putAllAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String putAllAccountsAnswer() {
        Map<Id, SObject> w = wide();
        w.putAll(new Map<Id, SObject>{ two => new Account() });
        return 'size ' + w.size() + narrow(w);
    }
    @IsTest static void putAllAccounts() {
        String got;
        try { got = putAllAccountsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String putAllRowsAnswer() {
        Map<Id, SObject> w = wide();
        String more = '';
        try { w.putAll(new List<SObject>{ new Contact(Id = '003000000000001AAA') }); } catch (Exception e) { more = ' ' + e.getTypeName() + ': ' + e.getMessage(); }
        return 'size ' + w.size() + more;
    }
    @IsTest static void putAllRows() {
        String got;
        try { got = putAllRowsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String assignedAnswer() {
        Map<Id, SObject> w = new Map<Id, Account>{ one => new Account(Name = 'a') };
        return put(w);
    }
    @IsTest static void assigned() {
        String got;
        try { got = assignedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String assignedClonedAnswer() {
        Map<Id, SObject> w = new Map<Id, Account>{ one => new Account(Name = 'a') };
        return put(w.clone());
    }
    @IsTest static void assignedCloned() {
        String got;
        try { got = assignedClonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String castBackAnswer() {
        Map<Id, SObject> c = wide().clone();
        Map<Id, Account> a = (Map<Id, Account>) c;
        return 'size ' + a.size();
    }
    @IsTest static void castBack() {
        String got;
        try { got = castBackAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
