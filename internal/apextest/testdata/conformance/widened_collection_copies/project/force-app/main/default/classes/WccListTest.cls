@IsTest
private class WccListTest {
    private static String itselfAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        b.add(2L);
        return b + ' ' + (((Object) b) instanceof List<Integer>);
    }
    @IsTest static void itself() {
        String got;
        try { got = itselfAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String clonedAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        List<Long> c = b.clone();
        c.add(2L);
        return c + ' ' + (((Object) c) instanceof List<Integer>);
    }
    @IsTest static void cloned() {
        String got;
        try { got = clonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String constructedAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        List<Long> c = new List<Long>(b);
        c.add(2L);
        return c + ' ' + (((Object) c) instanceof List<Integer>);
    }
    @IsTest static void constructed() {
        String got;
        try { got = constructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addAllAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        String more = '';
        try { b.addAll(new List<Long>{ 2L }); } catch (Exception e) { more = ' ' + e.getTypeName() + ': ' + e.getMessage(); }
        return b + more;
    }
    @IsTest static void addAll() {
        String got;
        try { got = addAllAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String setAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        b.set(0, 2L);
        return '' + b;
    }
    @IsTest static void set() {
        String got;
        try { got = setAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String addAtAnswer() {
        List<Integer> a = new List<Integer>{ 1 };
        List<Long> b = a;
        b.add(0, 2L);
        return '' + b;
    }
    @IsTest static void addAt() {
        String got;
        try { got = addAtAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String objectsAnswer() {
        List<String> a = new List<String>{ 'x' };
        List<Object> b = a;
        List<Object> c = b.clone();
        c.add(2);
        return '' + c;
    }
    @IsTest static void objects() {
        String got;
        try { got = objectsAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String objectsConstructedAnswer() {
        List<String> a = new List<String>{ 'x' };
        List<Object> b = a;
        List<Object> c = new List<Object>(b);
        c.add(2);
        return '' + c;
    }
    @IsTest static void objectsConstructed() {
        String got;
        try { got = objectsConstructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String objectsAddAllAnswer() {
        List<String> a = new List<String>{ 'x' };
        List<Object> b = a;
        b.addAll(new List<Object>{ 2 });
        return '' + b;
    }
    @IsTest static void objectsAddAll() {
        String got;
        try { got = objectsAddAllAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsClonedAnswer() {
        List<SObject> b = new List<Account>{ new Account() };
        List<SObject> c = b.clone();
        c.add(new Contact());
        return 'size ' + c.size();
    }
    @IsTest static void recordsCloned() {
        String got;
        try { got = recordsClonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsDeepClonedAnswer() {
        List<SObject> b = new List<Account>{ new Account() };
        List<SObject> c = b.deepClone();
        c.add(new Contact());
        return 'size ' + c.size();
    }
    @IsTest static void recordsDeepCloned() {
        String got;
        try { got = recordsDeepClonedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsConstructedAnswer() {
        List<SObject> b = new List<Account>{ new Account() };
        List<SObject> c = new List<SObject>(b);
        c.add(new Contact());
        return 'size ' + c.size();
    }
    @IsTest static void recordsConstructed() {
        String got;
        try { got = recordsConstructedAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsAddAllAnswer() {
        List<SObject> b = new List<Account>{ new Account() };
        b.addAll(new List<SObject>{ new Contact() });
        return 'size ' + b.size();
    }
    @IsTest static void recordsAddAll() {
        String got;
        try { got = recordsAddAllAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
    private static String recordsAddAnswer() {
        List<SObject> b = new List<Account>{ new Account() };
        b.add(new Contact());
        return 'size ' + b.size();
    }
    @IsTest static void recordsAdd() {
        String got;
        try { got = recordsAddAnswer(); } catch (Exception e) { got = 'threw ' + e.getTypeName() + ': ' + e.getMessage(); }
        System.assert(false, 'got ' + got);
    }
}
