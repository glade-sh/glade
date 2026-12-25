@IsTest
private class WccMoreTest {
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
    private static String putAllNarrowAnswer() {
        Map<Id, SObject> w = wide();
        Map<Id, SObject> more = new Map<Id, Account>{ two => new Account() };
        w.putAll(more);
        return 'size ' + w.size() + narrow(w);
    }
    @IsTest static void putAllNarrow() {
        String got;
        try { got = putAllNarrowAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String putAllAccountRowsAnswer() {
        Map<Id, SObject> w = wide();
        w.putAll(new List<Account>{ new Account(Id = two) });
        return 'size ' + w.size() + narrow(w);
    }
    @IsTest static void putAllAccountRows() {
        String got;
        try { got = putAllAccountRowsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addAllNarrowAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        List<Long> more = new List<Integer>{ 2 };
        b.addAll(more);
        return '' + b;
    }
    @IsTest static void addAllNarrow() {
        String got;
        try { got = addAllNarrowAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addAllSetAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        b.addAll(new Set<Long>{ 2L });
        return '' + b;
    }
    @IsTest static void addAllSet() {
        String got;
        try { got = addAllSetAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addAllEmptyAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        b.addAll(new List<Long>());
        return '' + b;
    }
    @IsTest static void addAllEmpty() {
        String got;
        try { got = addAllEmptyAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String putNullAnswer() {
        Map<Id, SObject> w = wide();
        w.put(two, null);
        return 'size ' + w.size();
    }
    @IsTest static void putNull() {
        String got;
        try { got = putNullAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addIntegerAsLongAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        Integer i = 2;
        Long l = i;
        b.add(i);
        return '' + b;
    }
    @IsTest static void addIntegerAsLong() {
        String got;
        try { got = addIntegerAsLongAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
